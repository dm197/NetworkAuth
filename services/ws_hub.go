package services

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================================
// WebSocket Hub：管理后台在线会话管理页面的实时推送连接
// ============================================================================
//
// 后台「在线会话管理」页面通过 WebSocket 长连接接收会话变更通知，
// 替代原先的轮询方式。Hub 负责集中管理所有客户端连接，并在会话变更
// （登录/登出/清理/踢下线/拉黑）时向所有已连接的管理端广播通知。
//
// 设计要点：
//   - 全局单例 GetWSHub()，懒加载并启动后台 run goroutine
//   - Register/Unregister/Broadcast 均通过 channel 投递，由 run 集中处理
//   - sync.RWMutex 保护 clients map：读多写少场景下广播用 RLock，但
//     广播中「队列满则剔除客户端」需要写 map，故该分支升级为 Lock 以保证并发安全
//   - 30s 心跳：周期性向所有连接发 Ping，写失败即剔除，避免连接假死

// WSClient 包装一个后台 WebSocket 连接及其所属管理员身份。
type WSClient struct {
	Conn     *websocket.Conn
	AdminUUID string
	Send     chan []byte
}

// WSHub 集中管理所有 WebSocket 客户端连接，并提供广播能力。
type WSHub struct {
	clients    map[*WSClient]bool
	register   chan *WSClient
	unregister chan *WSClient
	broadcast  chan []byte
	mu         sync.RWMutex
}

var wsHub *WSHub
var wsHubOnce sync.Once

// GetWSHub 获取全局 WebSocket Hub 单例（首次调用时初始化并启动后台 goroutine）。
func GetWSHub() *WSHub {
	wsHubOnce.Do(func() {
		wsHub = &WSHub{
			clients:    make(map[*WSClient]bool),
			register:   make(chan *WSClient),
			unregister: make(chan *WSClient),
			broadcast:  make(chan []byte, 256),
		}
		go wsHub.run()
	})
	return wsHub
}

// run Hub 的事件循环：处理注册/注销/广播/心跳，所有对 clients map 的变更在此串行化。
func (h *WSHub) run() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.Send)
			}
			h.mu.Unlock()
		case message := <-h.broadcast:
			// 广播时可能因客户端 Send 队列满而剔除客户端，需写 map，
			// 故此处使用 Lock（而非 RLock）以保证并发安全。
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.Send <- message:
				default:
					// 客户端发送队列已满，视为慢消费者，剔除连接避免阻塞广播
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		case <-ticker.C:
			// 心跳检测：向所有连接发 Ping，写失败即剔除
			h.mu.Lock()
			for client := range h.clients {
				if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					close(client.Send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

// Broadcast 向所有已连接客户端广播一条消息（非阻塞，队列满时丢弃）。
func (h *WSHub) Broadcast(message []byte) {
	select {
	case h.broadcast <- message:
	default:
	}
}

// Register 注册一个客户端连接到 Hub。
func (h *WSHub) Register(client *WSClient) {
	h.register <- client
}

// Unregister 从 Hub 注销一个客户端连接。
func (h *WSHub) Unregister(client *WSClient) {
	h.unregister <- client
}
