package admin

import (
	"net/http"
	"strings"
	"time"

	"NetworkAuth/services"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ============================================================================
// WebSocket Handler：后台在线会话管理页面实时推送
// ============================================================================
//
// 浏览器端 WebSocket 无法在握手阶段设置自定义 Authorization 头，故此接口
// 不复用 AdminAuthRequired 中间件，改为从 query 参数 token 鉴权：
//   ws://host/api/admin/ws/online?token=<accessToken>
// 鉴权复用 parseJWTToken + loadAndValidateAdmin，与普通接口令牌校验逻辑一致。
//
// 每个 client 启动 read/write 两个 goroutine：
//   - writePump：从 Send channel 读取消息并写回客户端，附带 30s ping 心跳
//   - readPump ：读取客户端消息保持连接活跃，连接关闭时注销客户端

var wsUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// 允许所有来源：鉴权由 query token 完成，无需依赖 Origin 校验
		return true
	},
}

// WSOnlineHandler 处理后台在线会话管理页面的 WebSocket 连接。
// 鉴权流程：优先读取上下文中 admin_uuid（若已由中间件鉴权），否则从 query 参数
// token 解析 JWT 并校验账号有效性。校验通过后升级为 WebSocket 并注册到 Hub。
func WSOnlineHandler(c *gin.Context) {
	adminUUID := c.GetString("admin_uuid")
	if adminUUID == "" {
		// WebSocket 浏览器端无法设置 Authorization 头，回退到 query 参数 token 鉴权
		token := strings.TrimSpace(c.Query("token"))
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未授权"})
			return
		}
		claims, err := parseJWTToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "令牌无效"})
			return
		}
		// access token 校验：非空类型必须为 access
		if claims.TokenType != "" && claims.TokenType != TokenTypeAccess {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "令牌类型错误"})
			return
		}
		adminUser, ok := loadAndValidateAdmin(claims, c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "会话已失效"})
			return
		}
		adminUUID = adminUser.UUID
	}

	conn, err := wsUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		// 升级失败时 gin 已由 Upgrade 写入响应，无需再次处理
		return
	}

	client := &services.WSClient{
		Conn:      conn,
		AdminUUID: adminUUID,
		Send:      make(chan []byte, 256),
	}

	hub := services.GetWSHub()
	hub.Register(client)

	go writePump(client)
	go readPump(client)
}

// writePump 负责向客户端推送消息：从 Send channel 读取消息写回 WebSocket，
// 并以 30s 周期发送 Ping 维持连接。Send channel 关闭时发送 Close 帧并退出。
func writePump(client *services.WSClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		client.Conn.Close()
	}()
	for {
		select {
		case message, ok := <-client.Send:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// Hub 注销时关闭了 Send，通知客户端连接已关闭
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump 负责读取客户端消息以保持连接活跃，并设置 pong 处理器刷新读超时。
// 客户端断开或读取出错时注销客户端并关闭连接。
func readPump(client *services.WSClient) {
	defer func() {
		services.GetWSHub().Unregister(client)
		client.Conn.Close()
	}()
	client.Conn.SetReadLimit(512)
	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})
	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			break
		}
	}
}
