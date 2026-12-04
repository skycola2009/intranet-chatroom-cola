package model

// FriendRequest 好友申请。
type FriendRequest struct {
	ID         int64  `json:"id"`
	FromUserID int64  `json:"fromUserId"`
	ToUserID   int64  `json:"toUserId"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	CreatedAt  int64  `json:"createdAt"`
	FromUser   *User  `json:"fromUser,omitempty"`
}
