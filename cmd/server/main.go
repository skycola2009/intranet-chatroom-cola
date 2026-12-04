package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/skycola2009/intranet-chatroom-cola/internal/api"
	"github.com/skycola2009/intranet-chatroom-cola/internal/config"
	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/logger"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
	"github.com/skycola2009/intranet-chatroom-cola/internal/server"
	"github.com/skycola2009/intranet-chatroom-cola/internal/service"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
)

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

	hub := ws.NewHub()
	authService := service.NewAuthService(userRepo, jwtSecret)
	groupRepo := repo.NewGroupRepo(database)
	notificationService := service.NewNotificationService(repo.NewNotificationRepo(database))
	messageService := service.NewMessageService(repo.NewMessageRepo(database), userRepo, groupRepo, notificationService)
	friendService := service.NewFriendService(repo.NewFriendRepo(database), userRepo)
	groupService := service.NewGroupService(groupRepo)

	handlers := api.NewHandlers(api.Deps{
		AuthService:        authService,
		UserRepo:           userRepo,
		MessageService:     messageService,
		FriendService:      friendService,
		GroupService:       groupService,
		NotificationService: notificationService,
		Hub:                hub,
		Secret:             jwtSecret,
		Log:                log,
	})

	srv := server.New(cfg, log, database, handlers)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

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
