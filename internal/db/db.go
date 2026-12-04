package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB 封装数据库连接。
type DB struct {
	sql *sql.DB
}

// Open 打开 SQLite 数据库并应用性能调优（WAL、busy_timeout、外键）。
func Open(path string) (*DB, error) {
	dsn := fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)",
		path,
	)

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 单机 + 小规模并发：限制为单连接串行访问，
	// 从根源避免 SQLITE_BUSY，且性能对 <=20 人场景绰绰有余。
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	return &DB{sql: sqlDB}, nil
}

// Close 关闭数据库连接。
func (d *DB) Close() error {
	return d.sql.Close()
}

// Conn 返回底层 *sql.DB，供 Repository 层使用。
func (d *DB) Conn() *sql.DB {
	return d.sql
}
