package web

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler 返回服务前端静态资源的 handler，含 SPA 回退。
func Handler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		// go:embed 在编译期保证 dist 存在，此处不会发生。
		panic(err)
	}
	indexHTML, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}

		// 命中真实静态文件则直接服务（排除 index.html，避免 FileServer 把它重定向到 /）
		if p != "index.html" {
			if _, statErr := fs.Stat(sub, p); statErr == nil {
				if strings.HasPrefix(p, "assets/") {
					// Vite 构建产物文件名带哈希，可长期强缓存
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					// favicon 等：不缓存，避免浏览器把一次性的 301/旧响应永久缓存
					w.Header().Set("Cache-Control", "no-cache")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		// SPA 回退：直接写出 index.html 内容，保留原始 URL（/admin 等深链接不再被重定向）
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(indexHTML)
	})
}
