package model

// Group 群组模型。
type Group struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Avatar       string `json:"avatar"`
	Description  string `json:"description"`
	OwnerID      int64  `json:"ownerId"`
	Announcement string `json:"announcement"`
	CreatedAt    int64  `json:"createdAt"`
}

// GroupMember 群成员模型（含展示用 User）。
type GroupMember struct {
	ID         int64  `json:"id"`
	GroupID    int64  `json:"groupId"`
	UserID     int64  `json:"userId"`
	Role       string `json:"role"` // owner / admin / member
	MutedUntil int64  `json:"mutedUntil"`
	JoinedAt   int64  `json:"joinedAt"`
	User       *User  `json:"user,omitempty"`
}
