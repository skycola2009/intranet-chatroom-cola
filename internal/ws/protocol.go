package ws

import (
	"encoding/json"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// 消息类型常量
const (
	TypePing          = "ping"
	TypePong          = "pong"
	TypePresence      = "presence"
	TypeOnlineList    = "online_list"
	TypePrivateMsg    = "private_message"
	TypeGroupMsg      = "group_message"
	TypeMessage       = "message"
	TypeRecall        = "recall"
	TypeNotify        = "notify"
	TypeFriendRequest = "friend_request"
	TypeFriendUpdate  = "friend_update"
	TypeAccountBanned = "account_banned"
	TypeError         = "error"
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
	// SendGroup 发送群聊消息，返回消息、需投递的成员与 @ 通知。
	SendGroup(senderID, groupID int64, content, contentType string, mentions []int64) (*model.Message, []int64, []*model.Notification, error)
	// RecallMessage 撤回消息，返回消息与需通知的成员。
	RecallMessage(userID, messageID int64) (*model.Message, []int64, error)
}

// encode 序列化服务端消息。
func encode(msg ServerMessage) []byte {
	b, _ := json.Marshal(msg)
	return b
}

// EncodeNotify 序列化通知推送消息。
func EncodeNotify(n *model.Notification) []byte {
	return encode(ServerMessage{Type: TypeNotify, Data: n})
}

// EncodeEvent 序列化通用事件推送消息。
func EncodeEvent(typ string, data any) []byte {
	return encode(ServerMessage{Type: typ, Data: data})
}
