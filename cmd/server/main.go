package main

import (
	"context"
	"golang.org/x/exp/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/api"
	"github.com/skycola2009/intranet-chatroom-cola/internal/auth"
	"github.com/skycola2009/intranet-chatroom-cola/internal/config"
	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/logger"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
	"github.com/skycola2009/intranet-chatroom-cola/internal/server"
	"github.com/skycola2009/intranet-chatroom-cola/internal/service"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
)

// Version 是发布版本号，与 GitHub Release 的 tag 保持一致。
const Version = "1.1.0"

func main() {
	cfg := config.Load()

	log, err := logger.New(cfg.LogLevel, cfg.LogDir)
	if err != nil {
		slog.Error("初始化日志失败", "err", err)
		os.Exit(1)
	}
	slog.SetDefault(log)

	// 确保数据目录存在
	if err := ensureDirs(cfg); err != nil {
		log.Error("创建数据目录失败", "err", err)
		os.Exit(1)
	}

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Error("打开数据库失败", "err", err)
		os.Exit(1)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Error("数据库迁移失败", "err", err)
		os.Exit(1)
	}
	log.Info("数据库初始化完成", "path", cfg.DBPath)

	// 组装依赖
	userRepo := repo.NewUserRepo(database)
	jwtSecret, err := repo.NewSysConfigRepo(database).GetOrCreateJWTSecret()
	if err != nil {
		log.Error("初始化 JWT 密钥失败", "err", err)
		os.Exit(1)
	}

	// 种子超级管理员
	if err := seedAdmin(userRepo, cfg.AdminPassword, log); err != nil {
		log.Error("初始化管理员失败", "err", err)
		os.Exit(1)
	}

	hub := ws.NewHub()
	authService := service.NewAuthService(userRepo, jwtSecret)
	groupRepo := repo.NewGroupRepo(database)
	notificationService := service.NewNotificationService(repo.NewNotificationRepo(database))
	messageService := service.NewMessageService(repo.NewMessageRepo(database), userRepo, groupRepo, notificationService)
	friendService := service.NewFriendService(repo.NewFriendRepo(database), userRepo)
	groupService := service.NewGroupService(groupRepo)
	adminService := service.NewAdminService(userRepo, groupRepo, repo.NewMessageRepo(database), repo.NewAdminLogRepo(database))

	handlers := api.NewHandlers(api.Deps{
		AuthService:         authService,
		UserRepo:            userRepo,
		MessageService:      messageService,
		FriendService:       friendService,
		GroupService:        groupService,
		NotificationService: notificationService,
		AdminService:        adminService,
		UploadDir:           cfg.UploadDir,
		Hub:                 hub,
		Secret:              jwtSecret,
		Log:                 log,
	})

	srv := server.New(cfg, log, database, handlers)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Info("内网聊天室启动", "version", Version)
	if err := srv.Run(ctx); err != nil {
		log.Error("服务器退出", "err", err)
		os.Exit(1)
	}
}

// ensureDirs 创建运行所需的目录。
func ensureDirs(cfg *config.Config) error {
	for _, d := range []string{cfg.DataDir, cfg.UploadDir, cfg.LogDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// seedAdmin 若不存在超级管理员则创建初始账号；并确保默认 admin 标记为系统账号。
func seedAdmin(users *repo.UserRepo, password string, log *slog.Logger) error {
	count, err := users.CountByRole("super_admin")
	if err != nil {
		return err
	}
	if count > 0 {
		// 确保默认 admin 被标记为系统账号（旧库升级）
		return users.SetSystemByUsername("admin")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	u := &model.User{
		Username:     "admin",
		Nickname:     "超级管理员",
		PasswordHash: hash,
		Role:         "super_admin",
		Status:       "normal",
		IsSystem:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := users.Create(u); err != nil {
		return err
	}
	log.Warn("已创建初始超级管理员，请尽快登录修改密码", "username", "admin", "password", password)
	return nil
}
