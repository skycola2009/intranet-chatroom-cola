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
	groups   *repo.GroupRepo
}

func NewMessageService(messages *repo.MessageRepo, users *repo.UserRepo, groups *repo.GroupRepo) *MessageService {
	return &MessageService{messages: messages, users: users, groups: groups}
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

// SendGroup 发送群聊消息（校验成员与禁言，持久化并返回成员列表供投递）。
func (s *MessageService) SendGroup(senderID, groupID int64, content, contentType string) (*model.Message, []int64, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, nil, errors.New("消息内容不能为空")
	}
	member, err := s.groups.GetMember(groupID, senderID)
	if err != nil {
		return nil, nil, errors.New("你不是该群成员")
	}
	if member.MutedUntil > time.Now().Unix() {
		return nil, nil, errors.New("你已被禁言，无法发言")
	}
	if contentType == "" {
		contentType = "text"
	}

	msg := &model.Message{
		Type:        "group",
		SenderID:    senderID,
		TargetID:    groupID,
		Content:     content,
		ContentType: contentType,
		CreatedAt:   time.Now().Unix(),
	}
	if err := s.messages.Insert(msg); err != nil {
		return nil, nil, err
	}
	memberIDs, err := s.groups.ListMemberIDs(groupID)
	if err != nil {
		return nil, nil, err
	}
	return msg, memberIDs, nil
}

// GetPrivateHistory 获取两人之间的历史消息。
func (s *MessageService) GetPrivateHistory(a, b int64, before int64, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.messages.ListPrivate(a, b, before, limit)
}

// GetGroupHistory 获取群聊历史消息。
func (s *MessageService) GetGroupHistory(groupID int64, before int64, limit int) ([]model.Message, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.messages.ListGroup(groupID, before, limit)
}
