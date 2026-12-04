package service

import (
	"errors"
	"strings"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// MessageService 消息业务逻辑。
type MessageService struct {
	messages *repo.MessageRepo
	users    *repo.UserRepo
}

func NewMessageService(messages *repo.MessageRepo, users *repo.UserRepo) *MessageService {
	return &MessageService{messages: messages, users: users}
}

// SendPrivate 发送私聊消息（持久化并返回）。
func (s *MessageService) SendPrivate(senderID, targetID int64, content, contentType string) (*model.Message, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("消息内容不能为空")
	}
	if senderID == targetID {
		return nil, errors.New("不能给自己发消息")
	}
	if contentType == "" {
		contentType = "text"
	}
	if _, err := s.users.GetByID(targetID); err != nil {
		return nil, errors.New("对方用户不存在")
	}

	msg := &model.Message{
		Type:        "private",
		SenderID:    senderID,
		TargetID:    targetID,
		Content:     content,
		ContentType: contentType,
		CreatedAt:   time.Now().Unix(),
	}
	if err := s.messages.Insert(msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// GetPrivateHistory 获取两人之间的历史消息。
func (s *MessageService) GetPrivateHistory(a, b int64, before int64, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.messages.ListPrivate(a, b, before, limit)
}
