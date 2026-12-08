package service

import (
	"os"
	"testing"

	"claude2api/internal/config"
	"claude2api/internal/repository"
)

func TestPickAPIAccountRespectsKeyScope(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.example.yaml", []byte("admin_password: local-test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config.Load()
	if err := repository.InitDB(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		apiIndexLock.Lock()
		apiIndexes = map[int64]int{}
		apiClients = map[string]*accountClient{}
		apiIndexLock.Unlock()
		if err := repository.CloseDB(); err != nil {
			t.Error(err)
		}
	})

	models := []repository.AccountModel{
		{ID: "claude-sonnet-4-6", Name: "Sonnet", Thinking: true},
		{ID: "claude-opus-4-6", Name: "Opus", Thinking: true},
	}
	for _, a := range []*repository.Account{
		{Email: "free1@example.com", Status: "active", SubscriptionPlan: "claude_free", Cookies: map[string]string{"sessionKey": "k1"}, Models: models},
		{Email: "pro1@example.com", Status: "active", SubscriptionPlan: "claude_pro", Cookies: map[string]string{"sessionKey": "k2"}, Models: models},
		{Email: "pro2@example.com", Status: "active", SubscriptionPlan: "claude_pro", Cookies: map[string]string{"sessionKey": "k3"}, Models: models},
	} {
		if err := repository.UpsertAccount(a); err != nil {
			t.Fatal(err)
		}
	}

	// 预先放一个非作用域内活跃账号的 client，验证不会被误清理。
	apiIndexLock.Lock()
	apiClients["free1@example.com"] = &accountClient{sessionKey: "k1"}
	apiIndexLock.Unlock()

	planKey := &repository.APIKey{ID: 10, ScopeType: repository.ScopePlans, ScopePlans: []string{"claude_pro"}}
	first := pickAPIAccount("claude-sonnet-4-6", planKey)
	second := pickAPIAccount("claude-sonnet-4-6", planKey)
	third := pickAPIAccount("claude-sonnet-4-6", planKey)
	if first == nil || second == nil || third == nil {
		t.Fatal("订阅范围轮询应能选到 Pro 账号")
	}
	if first.Email != "pro1@example.com" || second.Email != "pro2@example.com" || third.Email != "pro1@example.com" {
		t.Fatalf("订阅范围轮询顺序异常: %s, %s, %s", first.Email, second.Email, third.Email)
	}

	apiIndexLock.Lock()
	_, kept := apiClients["free1@example.com"]
	apiIndexLock.Unlock()
	if !kept {
		t.Fatal("作用域过滤不应误清理其他活跃账号的缓存客户端")
	}

	acctKey := &repository.APIKey{ID: 20, ScopeType: repository.ScopeAccounts, ScopeAccounts: []string{"free1@example.com", "pro2@example.com"}}
	a1 := pickAPIAccount("claude-sonnet-4-6", acctKey)
	a2 := pickAPIAccount("claude-sonnet-4-6", acctKey)
	if a1 == nil || a2 == nil || a1.Email != "free1@example.com" || a2.Email != "pro2@example.com" {
		t.Fatalf("指定账号轮询异常: %+v, %+v", a1, a2)
	}

	// Free 账号不支持 Opus，仅绑定 free1 的密钥请求 Opus 应返回 nil。
	freeOnlyKey := &repository.APIKey{ID: 30, ScopeType: repository.ScopeAccounts, ScopeAccounts: []string{"free1@example.com"}}
	if got := pickAPIAccount("claude-opus-4-6", freeOnlyKey); got != nil {
		t.Fatalf("不应选中不支持该模型或不在作用域内的账号: %+v", got)
	}
}
