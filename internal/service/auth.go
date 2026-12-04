package service

import (
	"errors"
	"strings"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/auth"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

// AuthService 用户认证业务逻辑。
type AuthService struct {
	users  *repo.UserRepo
	secret []byte
}

func NewAuthService(users *repo.UserRepo, secret []byte) *AuthService {
	return &AuthService{users: users, secret: secret}
}

// Register 注册新用户并返回用户信息与 token。
func (s *AuthService) Register(username, nickname, password string) (*model.User, string, error) {
	username = strings.TrimSpace(username)
	nickname = strings.TrimSpace(nickname)
	if username == "" || len(username) > 32 {
		return nil, "", errors.New("用户名需为 1~32 个字符")
	}
	if len(password) < 6 || len(password) > 64 {
		return nil, "", errors.New("密码长度需为 6~64 位")
	}
	if nickname == "" {
		nickname = username
	}

	exists, err := s.users.ExistsByUsername(username)
	if err != nil {
		return nil, "", err
	}
	if exists {
		return nil, "", errors.New("用户名已存在")
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, "", err
	}

	now := time.Now().Unix()
	u := &model.User{
		Username:     username,
		Nickname:     nickname,
		PasswordHash: hash,
		Role:         "user",
		Status:       "normal",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.users.Create(u); err != nil {
		return nil, "", err
	}

	token, err := auth.GenerateToken(u.ID, u.Role, s.secret, auth.TokenTTL)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

// Login 校验账号密码并签发 token。
func (s *AuthService) Login(username, password string) (*model.User, string, error) {
	u, err := s.users.GetByUsername(strings.TrimSpace(username))
	if err == repo.ErrNotFound {
		return nil, "", errors.New("用户名或密码错误")
	}
	if err != nil {
		return nil, "", err
	}
	if u.Status == "banned" {
		return nil, "", errors.New("账号已被禁用，请联系管理员")
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return nil, "", errors.New("用户名或密码错误")
	}

	token, err := auth.GenerateToken(u.ID, u.Role, s.secret, auth.TokenTTL)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

// ChangePassword 修改自己的密码（需校验原密码）。
func (s *AuthService) ChangePassword(userID int64, oldPassword, newPassword string) error {
	if len(newPassword) < 6 || len(newPassword) > 64 {
		return errors.New("新密码长度需为 6~64 位")
	}
	u, err := s.users.GetByID(userID)
	if err != nil {
		return errors.New("用户不存在")
	}
	if !auth.CheckPassword(u.PasswordHash, oldPassword) {
		return errors.New("原密码错误")
	}
	hash, err := auth.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return s.users.UpdatePassword(userID, hash)
}
