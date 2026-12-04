package service

import (
	"errors"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/auth"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// AdminService 管理员业务逻辑。
type AdminService struct {
	users    *repo.UserRepo
	groups   *repo.GroupRepo
	messages *repo.MessageRepo
	logs     *repo.AdminLogRepo
}

func NewAdminService(users *repo.UserRepo, groups *repo.GroupRepo, messages *repo.MessageRepo, logs *repo.AdminLogRepo) *AdminService {
	return &AdminService{users: users, groups: groups, messages: messages, logs: logs}
}

func (s *AdminService) ListUsers(keyword string, offset, limit int) ([]model.User, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	return s.users.List(offset, limit, keyword)
}

func (s *AdminService) SetUserStatus(adminID, targetID int64, status string) error {
	if status != "normal" && status != "banned" {
		return errors.New("状态不合法")
	}
	target, err := s.users.GetByID(targetID)
	if err != nil {
		return errors.New("用户不存在")
	}
	if target.IsSystem {
		return errors.New("系统超级管理员不可封禁")
	}
	if err := s.users.SetStatus(targetID, status); err != nil {
		return err
	}
	s.log(adminID, "set_status", "user", targetID, status)
	return nil
}

func (s *AdminService) ResetPassword(adminID, targetID int64, newPassword string) error {
	if len(newPassword) < 6 {
		return errors.New("密码至少 6 位")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(targetID, hash); err != nil {
		return err
	}
	s.log(adminID, "reset_password", "user", targetID, "")
	return nil
}

func (s *AdminService) SetUserRole(adminID, targetID int64, role string) error {
	if role != "user" && role != "admin" && role != "super_admin" {
		return errors.New("角色不合法")
	}
	target, err := s.users.GetByID(targetID)
	if err != nil {
		return errors.New("用户不存在")
	}
	if target.IsSystem {
		return errors.New("系统超级管理员不可调整角色")
	}
	if err := s.users.UpdateRole(targetID, role); err != nil {
		return err
	}
	s.log(adminID, "set_role", "user", targetID, role)
	return nil
}

// DeleteUser 删除用户（系统超级管理员不可删除）。
func (s *AdminService) DeleteUser(adminID, targetID int64) error {
	target, err := s.users.GetByID(targetID)
	if err != nil {
		return errors.New("用户不存在")
	}
	if target.IsSystem {
		return errors.New("系统超级管理员不可删除")
	}
	if targetID == adminID {
		return errors.New("不能删除自己")
	}
	if err := s.users.DeleteWithCleanup(targetID); err != nil {
		return err
	}
	s.log(adminID, "delete_user", "user", targetID, target.Username)
	return nil
}

func (s *AdminService) ListGroups(offset, limit int) ([]model.Group, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	return s.groups.ListAll(offset, limit)
}

func (s *AdminService) DisbandGroup(adminID, groupID int64) error {
	if err := s.groups.Delete(groupID); err != nil {
		return err
	}
	s.log(adminID, "disband_group", "group", groupID, "")
	return nil
}

func (s *AdminService) ListMessages(keyword string, offset, limit int) ([]model.Message, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	return s.messages.ListAll(offset, limit, keyword)
}

func (s *AdminService) DeleteMessage(adminID, messageID int64) error {
	if err := s.messages.Delete(messageID); err != nil {
		return err
	}
	s.log(adminID, "delete_message", "message", messageID, "")
	return nil
}

func (s *AdminService) ListLogs(limit int) ([]model.AdminLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return s.logs.List(limit)
}

// Stats 返回统计数据。
func (s *AdminService) Stats() (map[string]any, error) {
	users, _ := s.users.Count()
	groups, _ := s.groups.Count()
	messages, _ := s.messages.Count()
	trend, _ := s.messages.CountByDay(7)
	return map[string]any{
		"users":        users,
		"groups":       groups,
		"messages":     messages,
		"messageTrend": trend,
	}, nil
}

func (s *AdminService) log(adminID int64, action, targetType string, targetID int64, detail string) {
	_ = s.logs.Create(&model.AdminLog{
		AdminID:    adminID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
		CreatedAt:  time.Now().Unix(),
	})
}
