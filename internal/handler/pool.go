package handler

import (
	"log/slog"
	"net/http"

	"claude2api/internal/middleware"
	"claude2api/internal/repository"
	"claude2api/internal/service"

	"github.com/gin-gonic/gin"
)

func PoolList(c *gin.Context) {
	current, _ := c.Cookie("pool_acct")
	apiKey := middleware.CurrentAPIKey(c)
	items := []gin.H{}
	for _, account := range repository.LoadAccounts() {
		if !service.AccountUsable(&account) || !apiKey.AllowsAccount(&account) {
			continue
		}
		status := account.Status
		if status == "" {
			status = "unknown"
		}
		items = append(items, gin.H{"email": account.Email, "status": status, "subscription_plan": account.SubscriptionPlan, "usage": account.Usage, "usage_updated_at": account.UsageUpdatedAt})
	}
	c.JSON(http.StatusOK, gin.H{"accounts": items, "current": current})
}

func PoolSelect(c *gin.Context) {
	email := c.Query("email")
	apiKey := middleware.CurrentAPIKey(c)
	if acct := service.AccountByEmail(email); acct != nil && apiKey.AllowsAccount(acct) {
		c.SetCookie("pool_acct", email, 31536000, "/", "", false, false)
		c.SetCookie("mirror", "claude", 31536000, "/", "", false, false)
		slog.Info("[号池] 切换当前账号", "email", email)
	} else {
		c.SetCookie("pool_acct", "", -1, "/", "", false, false)
		slog.Info("[号池] 切换为自动轮询")
	}
	c.Redirect(http.StatusFound, "/new")
}
