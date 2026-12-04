package model

// User 用户模型。
type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	Nickname     string `json:"nickname"`
	PasswordHash string `json:"-"`
	Avatar       string `json:"avatar"`
	Signature    string `json:"signature"`
	Role         string `json:"role"`
	Status       string `json:"status"`
	IsSystem     bool   `json:"isSystem"`
	LastLoginIP  string `json:"lastLoginIp"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}
