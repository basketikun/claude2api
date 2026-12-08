package repository

import (
	"os"
	"slices"
	"testing"

	"claude2api/internal/config"
)

func setupTestDB(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.example.yaml", []byte("admin_password: local-test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config.Load()
	if err := InitDB(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := CloseDB(); err != nil {
			t.Error(err)
		}
	})
}

func TestAPIKeyScopeCRUDAndMatching(t *testing.T) {
	setupTestDB(t)

	// 默认作用域为 all。
	allKey, err := CreateAPIKey("全量", "sk-all-1", "", nil, nil)
	if err != nil {
		t.Fatalf("创建默认作用域密钥失败: %v", err)
	}
	if allKey.ScopeType != ScopeAll || allKey.IsScoped() {
		t.Fatalf("默认作用域异常: %+v", allKey)
	}

	// 指定账号作用域：缺少账号应报错。
	if _, err := CreateAPIKey("空账号", "sk-bad-acct", ScopeAccounts, nil, nil); err == nil {
		t.Fatal("未选择账号时应拒绝创建")
	}
	acctKey, err := CreateAPIKey("多选账号", "sk-acct-1", ScopeAccounts, []string{" a@example.com ", "b@example.com", "a@example.com"}, nil)
	if err != nil {
		t.Fatalf("创建账号作用域密钥失败: %v", err)
	}
	if !slices.Equal(acctKey.ScopeAccounts, []string{"a@example.com", "b@example.com"}) {
		t.Fatalf("账号列表未去重/裁剪: %v", acctKey.ScopeAccounts)
	}

	// 指定订阅范围作用域：缺少订阅应报错。
	if _, err := CreateAPIKey("空订阅", "sk-bad-plan", ScopePlans, nil, nil); err == nil {
		t.Fatal("未选择订阅套餐时应拒绝创建")
	}
	planKey, err := CreateAPIKey("Pro 轮询", "sk-plan-1", ScopePlans, nil, []string{"claude_pro", "claude_max_5x"})
	if err != nil {
		t.Fatalf("创建订阅作用域密钥失败: %v", err)
	}

	aFree := &Account{Email: "a@example.com", SubscriptionPlan: "claude_free"}
	bPro := &Account{Email: "b@example.com", SubscriptionPlan: "claude_pro"}
	cPro := &Account{Email: "c@example.com", SubscriptionPlan: "claude_pro"}
	dUnknown := &Account{Email: "d@example.com", SubscriptionPlan: ""}

	if !allKey.AllowsAccount(aFree) || !allKey.AllowsAccount(dUnknown) {
		t.Fatal("全量密钥应允许全部账号")
	}
	if !acctKey.AllowsAccount(aFree) || !acctKey.AllowsAccount(bPro) || acctKey.AllowsAccount(cPro) {
		t.Fatal("指定账号密钥匹配错误")
	}
	if planKey.AllowsAccount(aFree) || !planKey.AllowsAccount(bPro) || !planKey.AllowsAccount(cPro) || planKey.AllowsAccount(dUnknown) {
		t.Fatal("指定订阅密钥匹配错误")
	}

	// 查询回读与更新作用域。
	loaded := APIKeyByValue("sk-acct-1")
	if loaded == nil || loaded.ScopeType != ScopeAccounts || len(loaded.ScopeAccounts) != 2 {
		t.Fatalf("按值回读密钥失败: %+v", loaded)
	}
	updated, err := UpdateAPIKey(loaded.ID, "切换为订阅", ScopePlans, nil, []string{"claude_free"})
	if err != nil {
		t.Fatalf("更新密钥作用域失败: %v", err)
	}
	if updated.ScopeType != ScopePlans || len(updated.ScopeAccounts) != 0 || !slices.Equal(updated.ScopePlans, []string{"claude_free"}) {
		t.Fatalf("更新后作用域不正确: %+v", updated)
	}
	if !updated.AllowsAccount(aFree) || updated.AllowsAccount(bPro) {
		t.Fatal("更新后账号匹配错误")
	}
}
