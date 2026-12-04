package server

import (
	"net/http"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/web"
)

// routes 注册所有路由。
func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", s.handleHealth)

	// API 路由
	s.handlers.Register(mux)

	// 上传文件（头像等）
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(s.cfg.UploadDir))))

	// 前端静态资源（SPA），作为兜底路由，匹配未由其它路由处理的路径。
	mux.Handle("/", web.Handler())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().Unix(),
	})
}
