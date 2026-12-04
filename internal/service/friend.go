package service

import (
	"errors"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// FriendService 好友业务逻辑。
type FriendService struct {
	friends *repo.FriendRepo
	users   *repo.UserRepo
}

func NewFriendService(friends *repo.FriendRepo, users *repo.UserRepo) *FriendService {
	return &FriendService{friends: friends, users: users}
}

// SendRequest 发送好友申请。
func (s *FriendService) SendRequest(from, to int64, message string) error {
	if from == to {
		return errors.New("不能添加自己为好友")
	}
	if _, err := s.users.GetByID(to); err != nil {
		return errors.New("对方用户不存在")
	}
	ok, err := s.friends.AreFriends(from, to)
	if err != nil {
		return err
	}
	if ok {
		return errors.New("你们已经是好友")
	}
	if _, err := s.friends.CreateRequest(from, to, message); err != nil {
		return err
	}
	return nil
}

// AcceptRequest 同意好友申请，返回申请者 ID（用于实时通知）。
func (s *FriendService) AcceptRequest(requestID, to int64) (int64, error) {
	req, err := s.friends.GetRequest(requestID)
	if err == repo.ErrNotFound {
		return 0, errors.New("申请不存在")
	}
	if err != nil {
		return 0, err
	}
	if req.ToUserID != to {
		return 0, errors.New("无权处理该申请")
	}
	if req.Status != "pending" {
		return 0, errors.New("申请已处理")
	}
	if err := s.friends.UpdateRequestStatus(requestID, "accepted"); err != nil {
		return 0, err
	}
	if err := s.friends.AddFriend(req.FromUserID, req.ToUserID); err != nil {
		return 0, err
	}
	return req.FromUserID, nil
}

// RejectRequest 拒绝好友申请，返回申请者 ID（用于实时通知）。
func (s *FriendService) RejectRequest(requestID, to int64) (int64, error) {
	req, err := s.friends.GetRequest(requestID)
	if err == repo.ErrNotFound {
		return 0, errors.New("申请不存在")
	}
	if err != nil {
		return 0, err
	}
	if req.ToUserID != to {
		return 0, errors.New("无权处理该申请")
	}
	if req.Status != "pending" {
		return 0, errors.New("申请已处理")
	}
	if err := s.friends.UpdateRequestStatus(requestID, "rejected"); err != nil {
		return 0, err
	}
	return req.FromUserID, nil
}

// DeleteFriend 删除好友。
func (s *FriendService) DeleteFriend(a, b int64) error {
	ok, err := s.friends.AreFriends(a, b)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("你们不是好友")
	}
	return s.friends.DeleteFriend(a, b)
}

// ListFriends 返回好友列表。
func (s *FriendService) ListFriends(userID int64) ([]model.User, error) {
	ids, err := s.friends.ListFriendIDs(userID)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return []model.User{}, nil
	}
	return s.users.GetByIDs(ids)
}

// ListPendingRequests 返回发给某用户的待处理申请。
func (s *FriendService) ListPendingRequests(userID int64) ([]model.FriendRequest, error) {
	return s.friends.ListPendingRequests(userID)
}
