package repo

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
)

// SysConfigRepo 系统配置访问。
type SysConfigRepo struct {
	db *db.DB
}

func NewSysConfigRepo(database *db.DB) *SysConfigRepo {
	return &SysConfigRepo{db: database}
}

// GetOrCreateJWTSecret 返回 JWT 密钥，首次运行时生成随机密钥并持久化。
func (r *SysConfigRepo) GetOrCreateJWTSecret() ([]byte, error) {
	const key = "jwt_secret"

	var val string
	err := r.db.Conn().QueryRow("SELECT value FROM system_config WHERE key = ?", key).Scan(&val)
	if err == nil {
		return []byte(val), nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	val = base64.StdEncoding.EncodeToString(buf)

	now := time.Now().Unix()
	if _, err := r.db.Conn().Exec(
		"INSERT INTO system_config(key, value, updated_at) VALUES(?, ?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at",
		key, val, now,
	); err != nil {
		return nil, err
	}
	return []byte(val), nil
}
