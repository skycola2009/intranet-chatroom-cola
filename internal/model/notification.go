package model

// Notification 系统通知。
type Notification struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"userId"`
	Type      string `json:"type"` // mention / friend_request / group_event / system / mute
	Title     string `json:"title"`
	Content   string `json:"content"`
	RefID     int64  `json:"refId"`
	IsRead    bool   `json:"isRead"`
	CreatedAt int64  `json:"createdAt"`
}
