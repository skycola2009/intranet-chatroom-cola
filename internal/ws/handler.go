package ws

import (
	"context"
	"encoding/json"
	"golang.org/x/exp/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	tokenpkg "github.com/skycola2009/intranet-chatroom-cola/internal/auth"
)

// readTimeout 读超时：客户端需在此时间内发送心跳（ping），否则判定离线。
const readTimeout = 90 * time.Second

// Handler 返回 WebSocket 升级处理器。
func Handler(hub *Hub, secret []byte, dispatcher Dispatcher, isBanned func(int64) bool, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 浏览器 WS 无法设置自定义头，token 通过查询参数传递
		token := r.URL.Query().Get("token")
		claims, err := tokenpkg.ParseToken(token, secret)
		if err != nil {
			log.Warn("WS 鉴权失败", "err", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if isBanned != nil && isBanned(claims.UserID) {
			log.Warn("被封禁用户尝试连接 WS", "userID", claims.UserID)
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{"*"},
		})
		if err != nil {
			log.Warn("WS 握手失败", "err", err)
			return
		}

		c := &Client{
			userID: claims.UserID,
			hub:    hub,
			conn:   conn,
			send:   make(chan []byte, 64),
			log:    log,
		}

		hub.add(c)
		log.Info("用户上线", "userID", c.userID)
		hub.Broadcast(encode(ServerMessage{Type: TypePresence, Data: map[string]any{"userId": c.userID, "online": true}}))
		c.enqueue(encode(ServerMessage{Type: TypeOnlineList, Data: hub.OnlineUserIDs()}))

		go c.writePump()
		go c.readPump(dispatcher)
	}
}

func (c *Client) writePump() {
	defer c.teardown()
	for data := range c.send {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		err := c.conn.Write(ctx, websocket.MessageText, data)
		cancel()
		if err != nil {
			return
		}
	}
}

func (c *Client) readPump(dispatcher Dispatcher) {
	defer c.teardown()
	for {
		ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
		_, data, err := c.conn.Read(ctx)
		cancel()
		if err != nil {
			return
		}
		c.handleMessage(data, dispatcher)
	}
}

func (c *Client) teardown() {
	c.once.Do(func() {
		c.hub.remove(c)
		c.hub.Broadcast(encode(ServerMessage{Type: TypePresence, Data: map[string]any{"userId": c.userID, "online": false}}))
		_ = c.conn.CloseNow()
		close(c.send)
		c.log.Info("用户下线", "userID", c.userID)
	})
}

func (c *Client) handleMessage(data []byte, dispatcher Dispatcher) {
	var msg ClientMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return
	}
	switch msg.Type {
	case TypePing:
		c.enqueue(encode(ServerMessage{Type: TypePong}))
	case TypePrivateMsg:
		c.handlePrivateMessage(msg.Data, dispatcher)
	case TypeGroupMsg:
		c.handleGroupMessage(msg.Data, dispatcher)
	case TypeRecall:
		c.handleRecall(msg.Data, dispatcher)
	}
}

func (c *Client) handlePrivateMessage(data []byte, dispatcher Dispatcher) {
	var req struct {
		To          int64  `json:"to"`
		Content     string `json:"content"`
		ContentType string `json:"contentType"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return
	}
	msg, err := dispatcher.SendPrivate(c.userID, req.To, req.Content, req.ContentType)
	if err != nil {
		c.enqueue(encode(ServerMessage{Type: TypeError, Data: map[string]string{"message": err.Error()}}))
		return
	}
	payload := encode(ServerMessage{Type: TypeMessage, Data: msg})
	c.enqueue(payload)                // 回显给发送者
	c.hub.SendToUser(req.To, payload) // 推送给接收者
}

func (c *Client) handleGroupMessage(data []byte, dispatcher Dispatcher) {
	var req struct {
		GroupID     int64   `json:"groupId"`
		Content     string  `json:"content"`
		ContentType string  `json:"contentType"`
		Mentions    []int64 `json:"mentions"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return
	}
	msg, memberIDs, notifs, err := dispatcher.SendGroup(c.userID, req.GroupID, req.Content, req.ContentType, req.Mentions)
	if err != nil {
		c.enqueue(encode(ServerMessage{Type: TypeError, Data: map[string]string{"message": err.Error()}}))
		return
	}
	payload := encode(ServerMessage{Type: TypeMessage, Data: msg})
	for _, id := range memberIDs {
		c.hub.SendToUser(id, payload)
	}
	for _, n := range notifs {
		c.hub.SendToUser(n.UserID, EncodeNotify(n))
	}
}

func (c *Client) handleRecall(data []byte, dispatcher Dispatcher) {
	var req struct {
		MessageID int64 `json:"messageId"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return
	}
	msg, recipients, err := dispatcher.RecallMessage(c.userID, req.MessageID)
	if err != nil {
		c.enqueue(encode(ServerMessage{Type: TypeError, Data: map[string]string{"message": err.Error()}}))
		return
	}
	payload := encode(ServerMessage{Type: TypeRecall, Data: map[string]any{
		"id": msg.ID, "type": msg.Type, "senderId": msg.SenderID, "targetId": msg.TargetID,
	}})
	for _, id := range recipients {
		c.hub.SendToUser(id, payload)
	}
}
