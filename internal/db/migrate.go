package db

import (
	"fmt"
	"strings"
)

// migrations 按顺序执行的建表/迁移语句。首次启动时应用全部（幂等）。
var migrations = []string{
	// 用户表
	`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		nickname TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		avatar TEXT NOT NULL DEFAULT '',
		signature TEXT NOT NULL DEFAULT '',
		role TEXT NOT NULL DEFAULT 'user',
		status TEXT NOT NULL DEFAULT 'normal',
		is_system INTEGER NOT NULL DEFAULT 0,
		last_login_ip TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	)`,
	// 兼容旧库：补充新增列（新库已存在会报 duplicate column，Migrate 中忽略）
	`ALTER TABLE users ADD COLUMN is_system INTEGER NOT NULL DEFAULT 0`,
	`ALTER TABLE users ADD COLUMN last_login_ip TEXT NOT NULL DEFAULT ''`,
	// 好友关系（双向，唯一约束防重）
	`CREATE TABLE IF NOT EXISTS friends (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		friend_id INTEGER NOT NULL,
		created_at INTEGER NOT NULL,
		UNIQUE(user_id, friend_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_friends_user ON friends(user_id)`,
	// 好友申请
	`CREATE TABLE IF NOT EXISTS friend_requests (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_user_id INTEGER NOT NULL,
		to_user_id INTEGER NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		message TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL,
		handled_at INTEGER NOT NULL DEFAULT 0
	)`,
	`CREATE INDEX IF NOT EXISTS idx_friend_requests_to ON friend_requests(to_user_id, status)`,
	// 群组
	`CREATE TABLE IF NOT EXISTS groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		avatar TEXT NOT NULL DEFAULT '',
		description TEXT NOT NULL DEFAULT '',
		owner_id INTEGER NOT NULL,
		announcement TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	)`,
	// 群成员
	`CREATE TABLE IF NOT EXISTS group_members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		group_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		role TEXT NOT NULL DEFAULT 'member',
		muted_until INTEGER NOT NULL DEFAULT 0,
		joined_at INTEGER NOT NULL,
		UNIQUE(group_id, user_id)
	)`,
	`CREATE INDEX IF NOT EXISTS idx_group_members_user ON group_members(user_id)`,
	// 消息（私聊 + 群聊统一，type 区分；target_id 私聊=对方id 群聊=群id）
	`CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		type TEXT NOT NULL,
		sender_id INTEGER NOT NULL,
		target_id INTEGER NOT NULL,
		content TEXT NOT NULL,
		content_type TEXT NOT NULL DEFAULT 'text',
		recalled INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_messages_target ON messages(type, target_id, id)`,
	`CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages(sender_id, id)`,
	// 通知
	`CREATE TABLE IF NOT EXISTS notifications (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		type TEXT NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL DEFAULT '',
		ref_id INTEGER NOT NULL DEFAULT 0,
		is_read INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_notifications_user ON notifications(user_id, is_read, id)`,
	// 管理员操作日志
	`CREATE TABLE IF NOT EXISTS admin_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		admin_id INTEGER NOT NULL,
		action TEXT NOT NULL,
		target_type TEXT NOT NULL,
		target_id INTEGER NOT NULL DEFAULT 0,
		detail TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_admin_logs_time ON admin_logs(created_at)`,
	// 系统配置 KV
	`CREATE TABLE IF NOT EXISTS system_config (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at INTEGER NOT NULL
	)`,
}

// Migrate 执行数据库迁移。
func (d *DB) Migrate() error {
	for i, m := range migrations {
		if _, err := d.sql.Exec(m); err != nil {
			// 忽略"列已存在"（旧库补列时重复执行）
			if strings.Contains(err.Error(), "duplicate column name") {
				continue
			}
			return fmt.Errorf("迁移第 %d 条失败: %w", i+1, err)
		}
	}
	return nil
}
