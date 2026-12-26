package httpx

import (
	"context"
	"net/http"
	"strings"
)

type ctxKey string

const pathValuesKey ctxKey = "pathValues"

type route struct {
	method  string   // "" 表示任意方法
	parts   []string // 路径段；"{name}" 为通配符
	handler http.Handler
}

type prefixRoute struct {
	method  string
	pattern string
	handler http.Handler
}

// Mux 极简路由器：兼容 Go1.22 的 "METHOD /path/{id}" 语法，供 Go1.20 使用。
type Mux struct {
	exact  []route
	prefix []prefixRoute
}

// NewMux 构造路由器。
func NewMux() *Mux { return &Mux{} }

// HandleFunc 注册一个处理器函数。
func (m *Mux) HandleFunc(pattern string, h http.HandlerFunc) {
	m.Handle(pattern, h)
}

// Handle 注册路由。支持 "GET /path/{id}"（精确段匹配）与 "/uploads/"（前缀匹配）。
func (m *Mux) Handle(pattern string, h http.Handler) {
	method, path := splitPattern(pattern)
	if strings.HasSuffix(path, "/") {
		m.prefix = append(m.prefix, prefixRoute{method: method, pattern: path, handler: h})
		return
	}
	m.exact = append(m.exact, route{method: method, parts: splitPath(path), handler: h})
}

// splitPattern 拆出 "GET /path" 中的方法与路径；无方法时 method 为空串。
func splitPattern(pattern string) (method, path string) {
	p := strings.TrimSpace(pattern)
	if i := strings.IndexByte(p, ' '); i >= 0 {
		return p[:i], strings.TrimSpace(p[i+1:])
	}
	return "", p
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func methodMatch(pattern, got string) bool {
	if pattern == "" || pattern == got {
		return true
	}
	return pattern == http.MethodGet && got == http.MethodHead
}

// ServeHTTP 先精确匹配，再按最长前缀匹配。
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	segs := splitPath(r.URL.Path)
	for _, rt := range m.exact {
		if !methodMatch(rt.method, r.Method) {
			continue
		}
		if len(rt.parts) != len(segs) {
			continue
		}
		values := map[string]string{}
		matched := true
		for i, p := range rt.parts {
			if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
				values[p[1:len(p)-1]] = segs[i]
			} else if p != segs[i] {
				matched = false
				break
			}
		}
		if !matched {
			continue
		}
		ctx := context.WithValue(r.Context(), pathValuesKey, values)
		rt.handler.ServeHTTP(w, r.WithContext(ctx))
		return
	}

	best := -1
	for i, pr := range m.prefix {
		if !methodMatch(pr.method, r.Method) {
			continue
		}
		if strings.HasPrefix(r.URL.Path, pr.pattern) {
			if best == -1 || len(pr.pattern) > len(m.prefix[best].pattern) {
				best = i
			}
		}
	}
	if best >= 0 {
		m.prefix[best].handler.ServeHTTP(w, r)
		return
	}
	http.NotFound(w, r)
}

// PathValue 返回路由通配符 {name} 捕获的值。
func PathValue(r *http.Request, name string) string {
	if v, ok := r.Context().Value(pathValuesKey).(map[string]string); ok {
		return v[name]
	}
	return ""
}
