package repo

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// ErrNotFound 记录不存在。
var ErrNotFound = errors.New("not found")

// UserRepo 用户数据访问。
type UserRepo struct {
	db *db.DB
}

func NewUserRepo(database *db.DB) *UserRepo {
	return &UserRepo{db: database}
}

const userCols = "id, username, nickname, password_hash, avatar, signature, role, status, created_at, updated_at"
const publicUserCols = "id, username, nickname, avatar, signature, role, status, created_at, updated_at"

// UpdateAvatar 更新用户头像。
func (r *UserRepo) UpdateAvatar(id int64, avatar string) error {
	_, err := r.db.Conn().Exec("UPDATE users SET avatar=?, updated_at=? WHERE id=?", avatar, time.Now().Unix(), id)
	return err
}

// Create 插入用户并回填自增 ID。
func (r *UserRepo) Create(u *model.User) error {
	res, err := r.db.Conn().Exec(
		"INSERT INTO users(username, nickname, password_hash, avatar, signature, role, status, created_at, updated_at) VALUES(?,?,?,?,?,?,?,?,?)",
		u.Username, u.Nickname, u.PasswordHash, u.Avatar, u.Signature, u.Role, u.Status, u.CreatedAt, u.UpdatedAt,
	)
	if err != nil {
		return err
	}
	u.ID, err = res.LastInsertId()
	return err
}

// GetByUsername 按用户名查询（含密码哈希，用于登录校验）。
func (r *UserRepo) GetByUsername(username string) (*model.User, error) {
	u := &model.User{}
	err := r.db.Conn().QueryRow(
		"SELECT "+userCols+" FROM users WHERE username = ?", username,
	).Scan(&u.ID, &u.Username, &u.Nickname, &u.PasswordHash, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// GetByID 按 ID 查询。
func (r *UserRepo) GetByID(id int64) (*model.User, error) {
	u := &model.User{}
	err := r.db.Conn().QueryRow(
		"SELECT "+userCols+" FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Username, &u.Nickname, &u.PasswordHash, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ExistsByUsername 判断用户名是否已存在。
func (r *UserRepo) ExistsByUsername(username string) (bool, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&n)
	return n > 0, err
}

// GetByIDs 批量按 ID 查询用户（不含密码）。
func (r *UserRepo) GetByIDs(ids []int64) ([]model.User, error) {
	if len(ids) == 0 {
		return []model.User{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := r.db.Conn().Query("SELECT "+publicUserCols+" FROM users WHERE id IN ("+placeholders+")", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Search 按用户名/昵称模糊搜索（不含密码）。
func (r *UserRepo) Search(keyword string, limit int) ([]model.User, error) {
	kw := "%" + keyword + "%"
	rows, err := r.db.Conn().Query(
		"SELECT "+publicUserCols+" FROM users WHERE username LIKE ? OR nickname LIKE ? LIMIT ?",
		kw, kw, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}
