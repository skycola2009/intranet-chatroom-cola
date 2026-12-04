package config

import (
	"flag"
	"os"
	"path/filepath"
	"strconv"
)

// Config 保存应用运行配置。
type Config struct {
	Host          string // 监听地址
	Port          int    // 监听端口
	DataDir       string // 数据根目录（数据库、上传、日志）
	LogLevel      string // 日志级别: debug / info / warn / error
	AdminPassword string // 初始管理员密码
	DBPath        string // SQLite 数据库文件路径
	UploadDir     string // 上传文件目录
	LogDir        string // 日志目录
}

// Load 从命令行参数和环境变量加载配置，未提供时使用默认值。
func Load() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.Host, "host", envStr("HOST", "0.0.0.0"), "监听地址")
	flag.IntVar(&cfg.Port, "port", envInt("PORT", 8080), "监听端口")
	flag.StringVar(&cfg.DataDir, "data", envStr("DATA_DIR", defaultDataDir()), "数据目录")
	flag.StringVar(&cfg.LogLevel, "log-level", envStr("LOG_LEVEL", "info"), "日志级别(debug/info/warn/error)")
	flag.StringVar(&cfg.AdminPassword, "admin-password", envStr("ADMIN_PASSWORD", "admin123"), "初始管理员密码")
	flag.Parse()

	cfg.DBPath = filepath.Join(cfg.DataDir, "chatroom.db")
	cfg.UploadDir = filepath.Join(cfg.DataDir, "uploads")
	cfg.LogDir = filepath.Join(cfg.DataDir, "logs")
	return cfg
}

// defaultDataDir 默认数据目录位于可执行文件旁的 data 目录，保证便携。
func defaultDataDir() string {
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "data")
	}
	return "data"
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
