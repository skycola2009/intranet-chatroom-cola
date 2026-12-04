package model

// Message 消息模型（私聊与群聊统一）。
type Message struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`        // private / group
	SenderID    int64  `json:"senderId"`
	TargetID    int64  `json:"targetId"`    // 私聊:对方id；群聊:群id
	Content     string `json:"content"`
	ContentType string `json:"contentType"` // text / image / file
	Recalled    bool   `json:"recalled"`
	CreatedAt   int64  `json:"createdAt"`
}
