package repo

import (
	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
)

// MessageRepo 消息数据访问。
type MessageRepo struct {
	db *db.DB
}

func NewMessageRepo(database *db.DB) *MessageRepo {
	return &MessageRepo{db: database}
}

const messageCols = "id, type, sender_id, target_id, content, content_type, recalled, created_at"

// Insert 插入消息并回填 ID。
func (r *MessageRepo) Insert(m *model.Message) error {
	res, err := r.db.Conn().Exec(
		"INSERT INTO messages(type, sender_id, target_id, content, content_type, recalled, created_at) VALUES(?,?,?,?,?,0,?)",
		m.Type, m.SenderID, m.TargetID, m.Content, m.ContentType, m.CreatedAt,
	)
	if err != nil {
		return err
	}
	m.ID, err = res.LastInsertId()
	return err
}

// ListPrivate 分页查询两人之间的私聊记录（返回正序）。
func (r *MessageRepo) ListPrivate(a, b int64, before int64, limit int) ([]model.Message, error) {
	query := "SELECT " + messageCols + " FROM messages WHERE type='private' AND ((sender_id=? AND target_id=?) OR (sender_id=? AND target_id=?))"
	args := []any{a, b, b, a}
	if before > 0 {
		query += " AND id < ?"
		args = append(args, before)
	}
	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)
	return r.queryMessages(query, args...)
}

// ListGroup 分页查询群聊记录（返回正序）。
func (r *MessageRepo) ListGroup(groupID int64, before int64, limit int) ([]model.Message, error) {
	query := "SELECT " + messageCols + " FROM messages WHERE type='group' AND target_id=?"
	args := []any{groupID}
	if before > 0 {
		query += " AND id < ?"
		args = append(args, before)
	}
	query += " ORDER BY id DESC LIMIT ?"
	args = append(args, limit)
	return r.queryMessages(query, args...)
}

func (r *MessageRepo) queryMessages(query string, args ...any) ([]model.Message, error) {
	rows, err := r.db.Conn().Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := []model.Message{}
	for rows.Next() {
		var m model.Message
		var recalled int
		if err := rows.Scan(&m.ID, &m.Type, &m.SenderID, &m.TargetID, &m.Content, &m.ContentType, &recalled, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.Recalled = recalled == 1
		msgs = append(msgs, m)
	}
	// 反转为正序
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, rows.Err()
}
