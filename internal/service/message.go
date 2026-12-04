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
	messages      *repo.MessageRepo
	users         *repo.UserRepo
	groups        *repo.GroupRepo
	notifications *NotificationService
}

func NewMessageService(messages *repo.MessageRepo, users *repo.UserRepo, groups *repo.GroupRepo, notifications *NotificationService) *MessageService {
	return &MessageService{messages: messages, users: users, groups: groups, notifications: notifications}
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

// SendGroup 发送群聊消息（校验成员与禁言，持久化，生成 @ 通知）。
func (s *MessageService) SendGroup(senderID, groupID int64, content, contentType string, mentions []int64) (*model.Message, []int64, []*model.Notification, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, nil, nil, errors.New("消息内容不能为空")
	}
	member, err := s.groups.GetMember(groupID, senderID)
	if err != nil {
		return nil, nil, nil, errors.New("你不是该群成员")
	}
	if member.MutedUntil > time.Now().Unix() {
		return nil, nil, nil, errors.New("你已被禁言，无法发言")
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
		return nil, nil, nil, err
	}
	memberIDs, err := s.groups.ListMemberIDs(groupID)
	if err != nil {
		return nil, nil, nil, err
	}

	// 生成 @ 通知
	sender, _ := s.users.GetByID(senderID)
	senderName := ""
	if sender != nil {
		senderName = sender.Nickname
		if senderName == "" {
			senderName = sender.Username
		}
	}

	notifs := []*model.Notification{}
	for _, uid := range mentions {
		if uid == senderID {
			continue
		}
		if _, err := s.groups.GetMember(groupID, uid); err != nil {
			continue // 不是群成员则跳过
		}
		n, err := s.notifications.Create(uid, "mention", "有人@了你", senderName+" 在群里@了你", groupID)
		if err == nil {
			notifs = append(notifs, n)
		}
	}

	return msg, memberIDs, notifs, nil
}

// RecallMessage 撤回消息（限时 2 分钟，仅发送者），返回消息与需通知的成员。
func (s *MessageService) RecallMessage(userID, messageID int64) (*model.Message, []int64, error) {
	msg, err := s.messages.GetByID(messageID)
	if err != nil {
		return nil, nil, errors.New("消息不存在")
	}
	if msg.SenderID != userID {
		return nil, nil, errors.New("只能撤回自己的消息")
	}
	if msg.Recalled {
		return nil, nil, errors.New("消息已撤回")
	}
	if time.Now().Unix()-msg.CreatedAt > 120 {
		return nil, nil, errors.New("超过 2 分钟，无法撤回")
	}
	if err := s.messages.MarkRecalled(messageID); err != nil {
		return nil, nil, err
	}
	msg.Recalled = true

	var recipients []int64
	if msg.Type == "private" {
		recipients = []int64{msg.SenderID, msg.TargetID}
	} else {
		recipients, err = s.groups.ListMemberIDs(msg.TargetID)
		if err != nil {
			return nil, nil, err
		}
	}
	return msg, recipients, nil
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
