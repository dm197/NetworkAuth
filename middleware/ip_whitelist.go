package middleware

import (
	"net/http"
	"strings"

	"NetworkAuth/services"

	"github.com/gin-gonic/gin"
)

// IPWhitelistMiddleware 管理后台 IP 白名单中间件
// 读取 settings 表中名为 admin_ip_whitelist 的配置项：
//   - 配置为空：放行所有 IP（默认行为不变）
//   - 配置有值（逗号分隔的 IP 列表）：仅允许列表中的 IP 访问 /api/admin/* 路由
//
// 登录、验证码、CSRF、刷新令牌等未鉴权入口始终放行，否则管理员无法登录。
func IPWhitelistMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只拦截 admin 路由
		if !strings.HasPrefix(c.Request.URL.Path, "/api/admin") {
			c.Next()
			return
		}
		// 放行登录和验证码相关路由（否则无法登录）
		path := c.Request.URL.Path
		if strings.Contains(path, "/login") || strings.Contains(path, "/captcha") || strings.Contains(path, "/csrf") || strings.Contains(path, "/refresh-token") {
			c.Next()
			return
		}
		settingsService := services.GetSettingsService()
		whitelist := settingsService.GetString("admin_ip_whitelist", "")
		if whitelist == "" {
			c.Next()
			return
		}
		clientIP := c.ClientIP()
		allowedIPs := strings.Split(whitelist, ",")
		for _, ip := range allowedIPs {
			if strings.TrimSpace(ip) == clientIP {
				c.Next()
				return
			}
		}
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "IP不在白名单中"})
		c.Abort()
	}
}
