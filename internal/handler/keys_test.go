package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"claude2api/internal/config"
	"claude2api/internal/middleware"
	"claude2api/internal/repository"

	"github.com/gin-gonic/gin"
)

func TestAdminKeyScopeAndPoolFiltering(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.example.yaml", []byte("admin_password: local-test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	config.Load()
	if err := repository.InitDB(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := repository.CloseDB(); err != nil {
			t.Error(err)
		}
	})

	for _, a := range []*repository.Account{
		{Email: "free@example.com", Status: "active", SubscriptionPlan: "claude_free", Cookies: map[string]string{"sessionKey": "k1"}},
		{Email: "pro@example.com", Status: "active", SubscriptionPlan: "claude_pro", Cookies: map[string]string{"sessionKey": "k2"}},
	} {
		if err := repository.UpsertAccount(a); err != nil {
			t.Fatal(err)
		}
	}

	r := gin.New()
	r.POST("/api/keys", AdminCreateKey)
	r.POST("/api/keys/update", AdminUpdateKey)
	r.GET("/api/keys", AdminListKeys)
	pool := r.Group("/pool")
	pool.Use(middleware.PoolAuth())
	pool.GET("/api/list", PoolList)

	// 1. 创建订阅范围密钥。
	createReq := httptest.NewRequest(http.MethodPost, "/api/keys", bytes.NewBufferString(`{"name":"pro-only","key":"sk-pro-only","scope_type":"plans","scope_plans":["claude_pro"]}`))
	createReq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, createReq)
	if w.Code != http.StatusOK {
		t.Fatalf("创建密钥失败: %d %s", w.Code, w.Body.String())
	}
	var created struct {
		Key repository.APIKey `json:"key"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Key.ScopeType != repository.ScopePlans || len(created.Key.ScopePlans) != 1 || created.Key.ScopePlans[0] != "claude_pro" {
		t.Fatalf("返回作用域错误: %+v", created.Key)
	}

	// 2. 用该密钥访问号池列表，只应看到 pro@example.com。
	poolReq := httptest.NewRequest(http.MethodGet, "/pool/api/list", nil)
	poolReq.Header.Set("Authorization", "Bearer sk-pro-only")
	pw := httptest.NewRecorder()
	r.ServeHTTP(pw, poolReq)
	if pw.Code != http.StatusOK {
		t.Fatalf("号池列表访问失败: %d %s", pw.Code, pw.Body.String())
	}
	var poolResp struct {
		Accounts []struct {
			Email string `json:"email"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(pw.Body.Bytes(), &poolResp); err != nil {
		t.Fatal(err)
	}
	if len(poolResp.Accounts) != 1 || poolResp.Accounts[0].Email != "pro@example.com" {
		t.Fatalf("号池列表未按订阅作用域过滤: %+v", poolResp.Accounts)
	}

	// 3. 更新为指定账号 free@example.com。
	updateBody, _ := json.Marshal(map[string]any{
		"id":             created.Key.ID,
		"name":           "free-only",
		"scope_type":     "accounts",
		"scope_accounts": []string{"free@example.com"},
	})
	updateReq := httptest.NewRequest(http.MethodPost, "/api/keys/update", bytes.NewReader(updateBody))
	updateReq.Header.Set("Content-Type", "application/json")
	uw := httptest.NewRecorder()
	r.ServeHTTP(uw, updateReq)
	if uw.Code != http.StatusOK {
		t.Fatalf("更新密钥失败: %d %s", uw.Code, uw.Body.String())
	}

	// 4. 再次访问号池列表，只应看到 free@example.com。
	poolReq2 := httptest.NewRequest(http.MethodGet, "/pool/api/list", nil)
	poolReq2.Header.Set("Authorization", "Bearer sk-pro-only")
	pw2 := httptest.NewRecorder()
	r.ServeHTTP(pw2, poolReq2)
	var poolResp2 struct {
		Accounts []struct {
			Email string `json:"email"`
		} `json:"accounts"`
	}
	if err := json.Unmarshal(pw2.Body.Bytes(), &poolResp2); err != nil {
		t.Fatal(err)
	}
	if len(poolResp2.Accounts) != 1 || poolResp2.Accounts[0].Email != "free@example.com" {
		t.Fatalf("更新后号池列表未按指定账号过滤: %+v", poolResp2.Accounts)
	}
}
