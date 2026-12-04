package ws

import (
	"encoding/json"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// 消息类型常量
const (
	TypePing       = "ping"
	TypePong       = "pong"
	TypePresence   = "presence"
	TypeOnlineList = "online_list"
	TypePrivateMsg = "private_message"
	TypeGroupMsg   = "group_message"
	TypeMessage    = "message"
	TypeRecall     = "recall"
	TypeError      = "error"
)

// ClientMessage 客户端发送的消息。
type ClientMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data,omitempty"`
}

// ServerMessage 服务端发送的消息。
type ServerMessage struct {
	Type string `json:"type"`
	Data any    `json:"data,omitempty"`
}

// Dispatcher 处理客户端 WS 消息（由 service 层实现并注入，打破循环依赖）。
type Dispatcher interface {
	SendPrivate(senderID, targetID int64, content, contentType string) (*model.Message, error)
	// SendGroup 发送群聊消息，返回消息与需投递的成员 ID 列表。
	SendGroup(senderID, groupID int64, content, contentType string) (*model.Message, []int64, error)
}

// encode 序列化服务端消息。
func encode(msg ServerMessage) []byte {
	b, _ := json.Marshal(msg)
	return b
}
