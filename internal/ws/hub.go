package ws

import (
	"golang.org/x/exp/slog"
	"sync"

	"github.com/coder/websocket"
)

// Client 表示一个已鉴权的 WebSocket 连接。
type Client struct {
	userID int64
	hub    *Hub
	conn   *websocket.Conn
	send   chan []byte
	once   sync.Once
	log    *slog.Logger
}

// enqueue 非阻塞投递一条消息。
func (c *Client) enqueue(data []byte) {
	select {
	case c.send <- data:
	default:
		// 缓冲满则丢弃，避免阻塞 hub
	}
}

// Hub 管理所有连接与在线状态。
type Hub struct {
	mu      sync.RWMutex
	clients map[int64]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients: make(map[int64]map[*Client]struct{}),
	}
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.userID] == nil {
		h.clients[c.userID] = make(map[*Client]struct{})
	}
	h.clients[c.userID][c] = struct{}{}
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.clients[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.clients, c.userID)
		}
	}
}

// SendToUser 向某用户的全部连接投递数据，返回其是否有在线连接。
func (h *Hub) SendToUser(userID int64, data []byte) bool {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.clients[userID]))
	for c := range h.clients[userID] {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		c.enqueue(data)
	}
	return len(targets) > 0
}

// Broadcast 向所有连接广播。
func (h *Hub) Broadcast(data []byte) {
	h.mu.RLock()
	var targets []*Client
	for _, set := range h.clients {
		for c := range set {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()

	for _, c := range targets {
		c.enqueue(data)
	}
}

// IsOnline 判断用户是否在线。
func (h *Hub) IsOnline(userID int64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// OnlineUserIDs 返回当前所有在线用户 ID。
func (h *Hub) OnlineUserIDs() []int64 {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]int64, 0, len(h.clients))
	for id := range h.clients {
		ids = append(ids, id)
	}
	return ids
}
