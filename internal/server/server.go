package server

import (
	"context"
	"fmt"
	"golang.org/x/exp/slog"
	"net"
	"net/http"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/api"
	"github.com/skycola2009/intranet-chatroom-cola/internal/config"
	"github.com/skycola2009/intranet-chatroom-cola/internal/db"
	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

// Server 封装 HTTP 服务器及其依赖。
type Server struct {
	cfg      *config.Config
	log      *slog.Logger
	db       *db.DB
	handlers *api.Handlers
	http     *http.Server
}

// New 构造 Server，注册路由与中间件。
func New(cfg *config.Config, log *slog.Logger, database *db.DB, handlers *api.Handlers) *Server {
	s := &Server{cfg: cfg, log: log, db: database, handlers: handlers}

	mux := httpx.NewMux()
	s.routes(mux)

	handler := s.recoverMiddleware(s.logMiddleware(mux))

	s.http = &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s
}

// Run 启动服务器并等待优雅关闭。
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return fmt.Errorf("监听 %s 失败: %w", s.http.Addr, err)
	}

	ip := localIP()
	s.log.Info("内网聊天室已启动",
		"局域网地址", fmt.Sprintf("http://%s:%d", ip, s.cfg.Port),
		"本机地址", fmt.Sprintf("http://localhost:%d", s.cfg.Port),
	)

	errCh := make(chan error, 1)
	go func() {
		if err := s.http.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		s.log.Info("收到退出信号，正在优雅关闭...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.http.Shutdown(shutdownCtx)
	}
}

// localIP 返回本机在局域网中的首选 IPv4 地址，供启动提示使用。
func localIP() string {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "127.0.0.1"
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return "127.0.0.1"
}
