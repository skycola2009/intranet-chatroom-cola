package server

import (
	"bufio"
	"net"
	"net/http"
	"runtime/debug"
	"time"
)

// logMiddleware 记录每个请求的方法、路径、状态码与耗时。
func (s *Server) logMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		s.log.Debug("请求",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"耗时", time.Since(start).String(),
			"remote", r.RemoteAddr,
		)
	})
}

// recoverMiddleware 捕获 panic，返回 500 并记录堆栈，避免进程崩溃。
func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("请求发生 panic", "err", rec, "stack", string(debug.Stack()))
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// statusWriter 包装 ResponseWriter 以记录状态码，
// 并保留 Hijack / Flush 能力（WebSocket 升级需要）。
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hj.Hijack()
}
