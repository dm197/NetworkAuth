package server

import (
	"NetworkAuth/middleware"
	"NetworkAuth/utils"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// RegisterRoutes 聚合注册所有路由
func RegisterRoutes(r *gin.Engine) {
	// 0. 健康检查端点（不经过中间件，直接返回 200）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 1. 所有接口路由基于 /api
	apiGroup := r.Group("/api")
	RegisterInstallRoutes(apiGroup)
	RegisterDefaultRoutes(apiGroup)
	// 注册 admin 路由前启用 IP 白名单中间件（配置为空时默认放行所有 IP）
	apiGroup.Use(middleware.IPWhitelistMiddleware())
	RegisterAdminRoutes(apiGroup)
	RegisterAgentRoutes(apiGroup)

	// 2. 注册前端静态资源及兜底路由（可选，需配置 server.dist）
	registerFrontendRoutes(r)
}

// registerFrontendRoutes 注册前端静态资源及兜底路由
func registerFrontendRoutes(r *gin.Engine) {
	distConfig := viper.GetString("server.dist")
	var fileServer http.Handler

	// 判断是否配置了外部 dist (支持 http 反向代理或本地目录)
	if distConfig != "" {
		if strings.HasPrefix(distConfig, "http://") || strings.HasPrefix(distConfig, "https://") {
			// 反向代理到前端开发服务器
			r.Use(func(c *gin.Context) {
				if !strings.HasPrefix(c.Request.URL.Path, "/api") {
					proxy := httputil.NewSingleHostReverseProxy(&url.URL{
						Scheme: strings.Split(distConfig, "://")[0],
						Host:   strings.TrimPrefix(distConfig, strings.Split(distConfig, "://")[0]+"://"),
					})
					proxy.ServeHTTP(c.Writer, c.Request)
					c.Abort()
				}
			})
			return // 反向代理接管了所有非 API 路由，直接返回
		} else {
			// 使用本地外部目录
			if !filepath.IsAbs(distConfig) {
				distConfig = filepath.Join(utils.GetRootDir(), distConfig)
			}
			fileServer = http.FileServer(http.Dir(distConfig))

			// 拦截并处理静态资源请求
			r.Use(func(c *gin.Context) {
				path := c.Request.URL.Path
				if strings.HasPrefix(path, "/api") {
					c.Next()
					return
				}

				cleanPath := strings.TrimPrefix(path, "/")
				if cleanPath == "" {
					cleanPath = "index.html"
				}

				fullPath := distConfig + "/" + cleanPath
				if stat, err := os.Stat(fullPath); err == nil && !stat.IsDir() {
					if strings.HasPrefix(path, "/static/") || strings.HasPrefix(path, "/assets/") {
						c.Header("Cache-Control", "public, max-age=31536000")
					}
					fileServer.ServeHTTP(c.Writer, c.Request)
					c.Abort()
					return
				}
				c.Next()
			})

			// SPA 前端路由兜底
			r.NoRoute(func(c *gin.Context) {
				if strings.HasPrefix(c.Request.URL.Path, "/api") {
					c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "API Not Found"})
					return
				}
				c.Header("Content-Type", "text/html; charset=utf-8")
				c.File(distConfig + "/index.html")
			})
			return
		}
	}

	// 未配置 server.dist 时，纯 API 模式
	// 所有非 /api 请求返回 404 JSON
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"code": 404,
			"msg":  "Not Found",
		})
	})
}
