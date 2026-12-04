package repo

import (
	"database/sql"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// FriendRepo 好友数据访问。
type FriendRepo struct {
	db *db.DB
}

func NewFriendRepo(database *db.DB) *FriendRepo {
	return &FriendRepo{db: database}
}

// AddFriend 建立双向好友关系。
func (r *FriendRepo) AddFriend(a, b int64) error {
	now := time.Now().Unix()
	_, err := r.db.Conn().Exec(
		"INSERT INTO friends(user_id, friend_id, created_at) VALUES(?,?,?),(?,?,?) ON CONFLICT(user_id, friend_id) DO NOTHING",
		a, b, now, b, a, now,
	)
	return err
}

// DeleteFriend 删除双向好友关系。
func (r *FriendRepo) DeleteFriend(a, b int64) error {
	_, err := r.db.Conn().Exec(
		"DELETE FROM friends WHERE (user_id=? AND friend_id=?) OR (user_id=? AND friend_id=?)",
		a, b, b, a,
	)
	return err
}

// AreFriends 判断两人是否已是好友。
func (r *FriendRepo) AreFriends(a, b int64) (bool, error) {
	var n int
	err := r.db.Conn().QueryRow("SELECT COUNT(*) FROM friends WHERE user_id=? AND friend_id=?", a, b).Scan(&n)
	return n > 0, err
}

// ListFriendIDs 返回某用户的全部好友 ID。
func (r *FriendRepo) ListFriendIDs(userID int64) ([]int64, error) {
	rows, err := r.db.Conn().Query("SELECT friend_id FROM friends WHERE user_id=? ORDER BY created_at DESC", userID)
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

// CreateRequest 创建好友申请。
func (r *FriendRepo) CreateRequest(from, to int64, message string) (int64, error) {
	res, err := r.db.Conn().Exec(
		"INSERT INTO friend_requests(from_user_id, to_user_id, status, message, created_at) VALUES(?,?,?,?,?)",
		from, to, "pending", message, time.Now().Unix(),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ListPendingRequests 返回发给某用户的待处理申请（含发送者信息）。
func (r *FriendRepo) ListPendingRequests(to int64) ([]model.FriendRequest, error) {
	rows, err := r.db.Conn().Query(
		`SELECT fr.id, fr.from_user_id, fr.to_user_id, fr.status, fr.message, fr.created_at,
		        u.id, u.username, u.nickname, u.avatar, u.signature, u.role, u.status, u.is_system, u.last_login_ip, u.created_at, u.updated_at
		 FROM friend_requests fr JOIN users u ON u.id = fr.from_user_id
		 WHERE fr.to_user_id=? AND fr.status='pending' ORDER BY fr.id DESC`, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reqs := []model.FriendRequest{}
	for rows.Next() {
		var req model.FriendRequest
		var u model.User
		if err := rows.Scan(
			&req.ID, &req.FromUserID, &req.ToUserID, &req.Status, &req.Message, &req.CreatedAt,
			&u.ID, &u.Username, &u.Nickname, &u.Avatar, &u.Signature, &u.Role, &u.Status, &u.IsSystem, &u.LastLoginIP, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		req.FromUser = &u
		reqs = append(reqs, req)
	}
	return reqs, rows.Err()
}

// GetRequest 获取申请详情。
func (r *FriendRepo) GetRequest(id int64) (*model.FriendRequest, error) {
	req := &model.FriendRequest{}
	err := r.db.Conn().QueryRow(
		"SELECT id, from_user_id, to_user_id, status, message, created_at FROM friend_requests WHERE id=?",
		id,
	).Scan(&req.ID, &req.FromUserID, &req.ToUserID, &req.Status, &req.Message, &req.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return req, nil
}

// UpdateRequestStatus 更新申请状态。
func (r *FriendRepo) UpdateRequestStatus(id int64, status string) error {
	_, err := r.db.Conn().Exec("UPDATE friend_requests SET status=?, handled_at=? WHERE id=?", status, time.Now().Unix(), id)
	return err
}
