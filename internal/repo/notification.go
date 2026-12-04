package repo

import (
	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// NotificationRepo 通知数据访问。
type NotificationRepo struct {
	db *db.DB
}

func NewNotificationRepo(database *db.DB) *NotificationRepo {
	return &NotificationRepo{db: database}
}

// Create 插入通知并回填 ID。
func (r *NotificationRepo) Create(n *model.Notification) error {
	res, err := r.db.Conn().Exec(
		"INSERT INTO notifications(user_id, type, title, content, ref_id, is_read, created_at) VALUES(?,?,?,?,?,0,?)",
		n.UserID, n.Type, n.Title, n.Content, n.RefID, n.CreatedAt,
	)
	if err != nil {
		return err
	}
	n.ID, err = res.LastInsertId()
	return err
}

// List 返回某用户的通知（倒序）。
func (r *NotificationRepo) List(userID int64, limit int) ([]model.Notification, error) {
	rows, err := r.db.Conn().Query(
		"SELECT id, user_id, type, title, content, ref_id, is_read, created_at FROM notifications WHERE user_id=? ORDER BY id DESC LIMIT ?",
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []model.Notification{}
	for rows.Next() {
		var n model.Notification
		var isRead int
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Content, &n.RefID, &isRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.IsRead = isRead == 1
		list = append(list, n)
	}
	return list, rows.Err()
}

// MarkRead 标记某条通知已读。
func (r *NotificationRepo) MarkRead(userID, id int64) error {
	_, err := r.db.Conn().Exec("UPDATE notifications SET is_read=1 WHERE id=? AND user_id=?", id, userID)
	return err
}

// MarkAllRead 全部标记已读。
func (r *NotificationRepo) MarkAllRead(userID int64) error {
	_, err := r.db.Conn().Exec("UPDATE notifications SET is_read=1 WHERE user_id=?", userID)
	return err
}

// UnreadCount 未读通知数。
func (r *NotificationRepo) UnreadCount(userID int64) (int, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM notifications WHERE user_id=? AND is_read=0", userID).Scan(&n)
	return n, err
}
