package service

import (
	"errors"
	"strings"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// permanentMute 表示"永久禁言"的截止时间（约等于 int64 最大值）。
const permanentMute int64 = 1<<63 - 1

// GroupService 群组业务逻辑。
type GroupService struct {
	groups *repo.GroupRepo
}

func NewGroupService(groups *repo.GroupRepo) *GroupService {
	return &GroupService{groups: groups}
}

// CreateGroup 创建群，创建者自动成为群主。
func (s *GroupService) CreateGroup(ownerID int64, name, description string) (*model.Group, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 64 {
		return nil, errors.New("群名称需为 1~64 个字符")
	}
	g := &model.Group{
		Name:        name,
		Description: description,
		OwnerID:     ownerID,
		CreatedAt:   time.Now().Unix(),
	}
	if err := s.groups.Create(g); err != nil {
		return nil, err
	}
	if err := s.groups.AddMember(g.ID, ownerID, "owner"); err != nil {
		return nil, err
	}
	return g, nil
}

// JoinGroup 加入群（开放加入）。
func (s *GroupService) JoinGroup(groupID, userID int64) error {
	if _, err := s.groups.GetByID(groupID); err != nil {
		return errors.New("群不存在")
	}
	if m, err := s.groups.GetMember(groupID, userID); err == nil && m != nil {
		return errors.New("你已在该群中")
	}
	return s.groups.AddMember(groupID, userID, "member")
}

// LeaveGroup 退群（群主不能直接退）。
func (s *GroupService) LeaveGroup(groupID, userID int64) error {
	m, err := s.groups.GetMember(groupID, userID)
	if err != nil {
		return errors.New("你不是该群成员")
	}
	if m.Role == "owner" {
		return errors.New("群主不能退群，请先解散群")
	}
	return s.groups.RemoveMember(groupID, userID)
}

// DisbandGroup 解散群（仅群主）。
func (s *GroupService) DisbandGroup(groupID, operatorID int64) error {
	g, err := s.groups.GetByID(groupID)
	if err != nil {
		return errors.New("群不存在")
	}
	if g.OwnerID != operatorID {
		return errors.New("只有群主能解散群")
	}
	return s.groups.Delete(groupID)
}

// ListMembers 返回群成员列表。
func (s *GroupService) ListMembers(groupID int64) ([]model.GroupMember, error) {
	return s.groups.ListMembers(groupID)
}

// ListMyGroups 返回某用户加入的群。
func (s *GroupService) ListMyGroups(userID int64) ([]model.Group, error) {
	return s.groups.ListGroupsByUser(userID)
}

// SearchGroups 搜索群。
func (s *GroupService) SearchGroups(keyword string) ([]model.Group, error) {
	return s.groups.SearchGroups(keyword, 20)
}

// SetAdmin 设置/取消管理员（仅群主）。
func (s *GroupService) SetAdmin(groupID, operatorID, targetID int64, set bool) error {
	op, err := s.groups.GetMember(groupID, operatorID)
	if err != nil {
		return errors.New("你不是该群成员")
	}
	if op.Role != "owner" {
		return errors.New("只有群主能设置管理员")
	}
	target, err := s.groups.GetMember(groupID, targetID)
	if err != nil {
		return errors.New("目标不在该群")
	}
	if target.Role == "owner" {
		return errors.New("不能修改群主角色")
	}
	role := "member"
	if set {
		role = "admin"
	}
	return s.groups.UpdateMemberRole(groupID, targetID, role)
}

// Kick 踢人（群主/管理员）。
func (s *GroupService) Kick(groupID, operatorID, targetID int64) error {
	op, err := s.groups.GetMember(groupID, operatorID)
	if err != nil {
		return errors.New("你不是该群成员")
	}
	target, err := s.groups.GetMember(groupID, targetID)
	if err != nil {
		return errors.New("目标不在该群")
	}
	if targetID == operatorID {
		return errors.New("不能操作自己")
	}
	if !canManage(op.Role, target.Role) {
		return errors.New("权限不足")
	}
	return s.groups.RemoveMember(groupID, targetID)
}

// Mute 禁言（群主/管理员）。duration<=0 表示永久。
func (s *GroupService) Mute(groupID, operatorID, targetID int64, duration int64) error {
	op, err := s.groups.GetMember(groupID, operatorID)
	if err != nil {
		return errors.New("你不是该群成员")
	}
	target, err := s.groups.GetMember(groupID, targetID)
	if err != nil {
		return errors.New("目标不在该群")
	}
	if targetID == operatorID {
		return errors.New("不能禁言自己")
	}
	if !canManage(op.Role, target.Role) {
		return errors.New("权限不足")
	}
	var until int64
	if duration <= 0 {
		until = permanentMute
	} else {
		until = time.Now().Unix() + duration
	}
	return s.groups.SetMutedUntil(groupID, targetID, until)
}

// SetAnnouncement 设置群公告（群主/管理员）。
func (s *GroupService) SetAnnouncement(groupID, operatorID int64, text string) error {
	op, err := s.groups.GetMember(groupID, operatorID)
	if err != nil {
		return errors.New("你不是该群成员")
	}
	if op.Role != "owner" && op.Role != "admin" {
		return errors.New("权限不足")
	}
	return s.groups.UpdateAnnouncement(groupID, text)
}

// canManage 判断操作者能否管理目标角色。
func canManage(operatorRole, targetRole string) bool {
	if operatorRole != "owner" && operatorRole != "admin" {
		return false
	}
	// 管理员只能管理普通成员，不能动群主和其他管理员
	if operatorRole == "admin" && targetRole != "member" {
		return false
	}
	return true
}
