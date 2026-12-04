package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/web"
)

// routes 注册所有路由。
func (s *Server) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", s.handleHealth)

	// 前端静态资源（SPA），作为兜底路由，匹配未由其它路由处理的路径。
	mux.Handle("/", web.Handler())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().Unix(),
	})
}

// writeJSON 以 JSON 格式输出响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
