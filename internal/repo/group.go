package repo

import (
	"database/sql"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// GroupRepo 群组数据访问。
type GroupRepo struct {
	db *db.DB
}

func NewGroupRepo(database *db.DB) *GroupRepo {
	return &GroupRepo{db: database}
}

// Create 创建群组并回填 ID。
func (r *GroupRepo) Create(g *model.Group) error {
	res, err := r.db.Conn().Exec(
		"INSERT INTO groups(name, avatar, description, owner_id, announcement, created_at) VALUES(?,?,?,?,?,?)",
		g.Name, g.Avatar, g.Description, g.OwnerID, g.Announcement, g.CreatedAt,
	)
	if err != nil {
		return err
	}
	g.ID, err = res.LastInsertId()
	return err
}

// GetByID 按 ID 查询群组。
func (r *GroupRepo) GetByID(id int64) (*model.Group, error) {
	g := &model.Group{}
	err := r.db.Conn().QueryRow(
		"SELECT id, name, avatar, description, owner_id, announcement, created_at FROM groups WHERE id=?",
		id,
	).Scan(&g.ID, &g.Name, &g.Avatar, &g.Description, &g.OwnerID, &g.Announcement, &g.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

// Delete 解散群（同时删除群成员）。
func (r *GroupRepo) Delete(id int64) error {
	if _, err := r.db.Conn().Exec("DELETE FROM group_members WHERE group_id=?", id); err != nil {
		return err
	}
	_, err := r.db.Conn().Exec("DELETE FROM groups WHERE id=?", id)
	return err
}

// UpdateAnnouncement 更新群公告。
func (r *GroupRepo) UpdateAnnouncement(id int64, text string) error {
	_, err := r.db.Conn().Exec("UPDATE groups SET announcement=? WHERE id=?", text, id)
	return err
}

// AddMember 添加群成员。
func (r *GroupRepo) AddMember(groupID, userID int64, role string) error {
	_, err := r.db.Conn().Exec(
		"INSERT INTO group_members(group_id, user_id, role, muted_until, joined_at) VALUES(?,?,?,0,?) ON CONFLICT(group_id, user_id) DO NOTHING",
		groupID, userID, role, time.Now().Unix(),
	)
	return err
}

// RemoveMember 移除群成员。
func (r *GroupRepo) RemoveMember(groupID, userID int64) error {
	_, err := r.db.Conn().Exec("DELETE FROM group_members WHERE group_id=? AND user_id=?", groupID, userID)
	return err
}

// GetMember 查询某群的某成员。
func (r *GroupRepo) GetMember(groupID, userID int64) (*model.GroupMember, error) {
	m := &model.GroupMember{}
	err := r.db.Conn().QueryRow(
		"SELECT id, group_id, user_id, role, muted_until, joined_at FROM group_members WHERE group_id=? AND user_id=?",
		groupID, userID,
	).Scan(&m.ID, &m.GroupID, &m.UserID, &m.Role, &m.MutedUntil, &m.JoinedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// ListMemberIDs 返回群成员 ID 列表。
func (r *GroupRepo) ListMemberIDs(groupID int64) ([]int64, error) {
	rows, err := r.db.Conn().Query("SELECT user_id FROM group_members WHERE group_id=?", groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ListMembers 返回群成员（含用户信息，群主/管理员在前）。
func (r *GroupRepo) ListMembers(groupID int64) ([]model.GroupMember, error) {
	rows, err := r.db.Conn().Query(
		`SELECT gm.id, gm.group_id, gm.user_id, gm.role, gm.muted_until, gm.joined_at,
		        u.id, u.username, u.nickname, u.avatar, u.signature, u.role, u.status, u.is_system, u.last_login_ip, u.created_at, u.updated_at
		 FROM group_members gm JOIN users u ON u.id = gm.user_id
		 WHERE gm.group_id=? ORDER BY (gm.role='owner') DESC, (gm.role='admin') DESC, gm.joined_at ASC`,
		groupID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []model.GroupMember{}
	for rows.Next() {
		var m model.GroupMember
		var u model.User
		if err := rows.Scan(
			&m.ID, &m.GroupID, &m.UserID, &m.Role, &m.MutedUntil, &m.JoinedAt,
			&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.IsSystem, &u.LastLoginIP, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		m.User = &u
		members = append(members, m)
	}
	return members, rows.Err()
}

// UpdateMemberRole 更新成员角色。
func (r *GroupRepo) UpdateMemberRole(groupID, userID int64, role string) error {
	_, err := r.db.Conn().Exec("UPDATE group_members SET role=? WHERE group_id=? AND user_id=?", role, groupID, userID)
	return err
}

// SetMutedUntil 设置成员禁言截止时间。
func (r *GroupRepo) SetMutedUntil(groupID, userID, until int64) error {
	_, err := r.db.Conn().Exec("UPDATE group_members SET muted_until=? WHERE group_id=? AND user_id=?", until, groupID, userID)
	return err
}

// ListGroupsByUser 返回某用户加入的所有群。
func (r *GroupRepo) ListGroupsByUser(userID int64) ([]model.Group, error) {
	rows, err := r.db.Conn().Query(
		`SELECT g.id, g.name, g.avatar, g.description, g.owner_id, g.announcement, g.created_at
		 FROM groups g JOIN group_members gm ON gm.group_id = g.id
		 WHERE gm.user_id=? ORDER BY g.id ASC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []model.Group{}
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Avatar, &g.Description, &g.OwnerID, &g.Announcement, &g.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}

// SearchGroups 按群名模糊搜索（供加群使用）。
func (r *GroupRepo) SearchGroups(keyword string, limit int) ([]model.Group, error) {
	kw := "%" + keyword + "%"
	rows, err := r.db.Conn().Query(
		"SELECT id, name, avatar, description, owner_id, announcement, created_at FROM groups WHERE name LIKE ? LIMIT ?",
		kw, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := []model.Group{}
	for rows.Next() {
		var g model.Group
		if err := rows.Scan(&g.ID, &g.Name, &g.Avatar, &g.Description, &g.OwnerID, &g.Announcement, &g.CreatedAt); err != nil {
			return nil, err
		}
		groups = append(groups, g)
	}
	return groups, rows.Err()
}
