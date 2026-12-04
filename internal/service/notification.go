package service

import (
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// NotificationService 通知业务逻辑。
type NotificationService struct {
	notifications *repo.NotificationRepo
}

func NewNotificationService(notifications *repo.NotificationRepo) *NotificationService {
	return &NotificationService{notifications: notifications}
}

// Create 创建一条通知。
func (s *NotificationService) Create(userID int64, typ, title, content string, refID int64) (*model.Notification, error) {
	n := &model.Notification{
		UserID:    userID,
		Type:      typ,
		Title:     title,
		Content:   content,
		RefID:     refID,
		CreatedAt: time.Now().Unix(),
	}
	if err := s.notifications.Create(n); err != nil {
		return nil, err
	}
	return n, nil
}

// List 返回通知列表。
func (s *NotificationService) List(userID int64, limit int) ([]model.Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.notifications.List(userID, limit)
}

// MarkRead 标记已读。
func (s *NotificationService) MarkRead(userID, id int64) error {
	return s.notifications.MarkRead(userID, id)
}

// MarkAllRead 全部已读。
func (s *NotificationService) MarkAllRead(userID int64) error {
	return s.notifications.MarkAllRead(userID)
}

// UnreadCount 未读数量。
func (s *NotificationService) UnreadCount(userID int64) (int, error) {
	return s.notifications.UnreadCount(userID)
}
