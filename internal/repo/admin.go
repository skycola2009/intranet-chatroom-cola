package repo

import (
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// —— 用户管理端方法 ——

// List 分页查询用户（支持关键字搜索），返回列表与总数。
func (r *UserRepo) List(offset, limit int, keyword string) ([]model.User, int, error) {
	where := ""
	args := []any{}
	if keyword != "" {
		where = " WHERE username LIKE ? OR nickname LIKE ?"
		kw := "%" + keyword + "%"
		args = append(args, kw, kw)
	}
	var total int
	if err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM users"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := "SELECT " + publicUserCols + " FROM users" + where + " ORDER BY id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.Conn().Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.IsSystem, &u.LastLoginIP, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}

// Count 用户总数。
func (r *UserRepo) Count() (int, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

// CountByRole 某角色用户数。
func (r *UserRepo) CountByRole(role string) (int, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM users WHERE role=?", role).Scan(&n)
	return n, err
}

// SetStatus 设置用户状态（normal/banned）。
func (r *UserRepo) SetStatus(id int64, status string) error {
	_, err := r.db.Conn().Exec("UPDATE users SET status=?, updated_at=? WHERE id=?", status, time.Now().Unix(), id)
	return err
}

// UpdatePassword 重置密码。
func (r *UserRepo) UpdatePassword(id int64, hash string) error {
	_, err := r.db.Conn().Exec("UPDATE users SET password_hash=?, updated_at=? WHERE id=?", hash, time.Now().Unix(), id)
	return err
}

// UpdateRole 修改用户角色。
func (r *UserRepo) UpdateRole(id int64, role string) error {
	_, err := r.db.Conn().Exec("UPDATE users SET role=?, updated_at=? WHERE id=?", role, time.Now().Unix(), id)
	return err
}

// —— 群组管理端方法 ——

// ListAll 分页查询全部群组。
func (r *GroupRepo) ListAll(offset, limit int) ([]model.Group, int, error) {
	var total int
	if err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM groups").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Conn().Query(
		"SELECT id, name, avatar, description, owner_id, announcement, created_at FROM groups ORDER BY id ASC LIMIT ? OFFSET ?",
		limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	groups := []model.Group{}
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Avatar, &g.Description, &g.OwnerID, &g.Announcement, &g.CreatedAt); err != nil {
			return nil, 0, err
		}
		groups = append(groups, g)
	}
	return groups, total, rows.Err()
}

// Count 群组总数。
func (r *GroupRepo) Count() (int, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM groups").Scan(&n)
	return n, err
}

// —— 消息管理端方法 ——

// ListAll 分页查询消息（支持内容搜索）。
func (r *MessageRepo) ListAll(offset, limit int, keyword string) ([]model.Message, int, error) {
	where := ""
	args := []any{}
	if keyword != "" {
		where = " WHERE content LIKE ?"
		args = append(args, "%"+keyword+"%")
	}
	var total int
	if err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM messages"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	query := "SELECT " + messageCols + " FROM messages" + where + " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	rows, err := r.db.Conn().Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	msgs := []model.Message{}
	for rows.Next() {
		var m model.Message
		var recalled int
		if err := rows.Scan(&m.ID, &m.Type, &m.SenderID, &m.TargetID, &m.Content, &m.ContentType, &recalled, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		m.Recalled = recalled == 1
		msgs = append(msgs, m)
	}
	return msgs, total, rows.Err()
}

// Count 消息总数。
func (r *MessageRepo) Count() (int, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM messages").Scan(&n)
	return n, err
}

// Delete 删除消息。
func (r *MessageRepo) Delete(id int64) error {
	_, err := r.db.Conn().Exec("DELETE FROM messages WHERE id=?", id)
	return err
}

// CountByDay 最近 N 天的消息按日统计。
func (r *MessageRepo) CountByDay(days int) ([]model.DailyStat, error) {
	since := time.Now().Unix() - int64(days)*86400
	rows, err := r.db.Conn().Query(
		"SELECT date(created_at, 'unixepoch', 'localtime') AS d, COUNT(*) FROM messages WHERE created_at >= ? GROUP BY d ORDER BY d ASC",
		since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []model.DailyStat{}
	for rows.Next() {
		var s model.DailyStat
		if err := rows.Scan(&s.Date, &s.Count); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// —— 管理员日志 ——

type AdminLogRepo struct {
	db *db.DB
}

func NewAdminLogRepo(database *db.DB) *AdminLogRepo {
	return &AdminLogRepo{db: database}
}

func (r *AdminLogRepo) Create(l *model.AdminLog) error {
	res, err := r.db.Conn().Exec(
		"INSERT INTO admin_logs(admin_id, action, target_type, target_id, detail, created_at) VALUES(?,?,?,?,?,?)",
		l.AdminID, l.Action, l.TargetType, l.TargetID, l.Detail, l.CreatedAt,
	)
	if err != nil {
		return err
	}
	l.ID, err = res.LastInsertId()
	return err
}

func (r *AdminLogRepo) List(limit int) ([]model.AdminLog, error) {
	rows, err := r.db.Conn().Query(
		"SELECT id, admin_id, action, target_type, target_id, detail, created_at FROM admin_logs ORDER BY id DESC LIMIT ?",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := []model.AdminLog{}
	for rows.Next() {
		var l model.AdminLog
		if err := rows.Scan(&l.ID, &l.AdminID, &l.Action, &l.TargetType, &l.TargetID, &l.Detail, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
