package model

// AdminLog 管理员操作日志。
type AdminLog struct {
	ID         int64  `json:"id"`
	AdminID    int64  `json:"adminId"`
	Action     string `json:"action"`
	TargetType string `json:"targetType"`
	TargetID   int64  `json:"targetId"`
	Detail     string `json:"detail"`
	CreatedAt  int64  `json:"createdAt"`
}

// DailyStat 按日统计。
type DailyStat struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}
