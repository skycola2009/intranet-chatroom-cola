package api

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	tokenpkg "github.com/skycola2009/intranet-chatroom-cola/internal/auth"
	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
	"github.com/skycola2009/intranet-chatroom-cola/internal/service"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
)

type ctxKey string

const ctxUserID ctxKey = "userID"

// Deps 处理器依赖集合。
type Deps struct {
	AuthService    *service.AuthService
	UserRepo       *repo.UserRepo
	MessageService *service.MessageService
	FriendService  *service.FriendService
	Hub            *ws.Hub
	Secret         []byte
	Log            *slog.Logger
}

// Handlers 聚合所有 HTTP 处理器。
type Handlers struct {
	authService    *service.AuthService
	userRepo       *repo.UserRepo
	messageService *service.MessageService
	friendService  *service.FriendService
	hub            *ws.Hub
	secret         []byte
	log            *slog.Logger
}

func NewHandlers(d Deps) *Handlers {
	return &Handlers{
		authService:    d.AuthService,
		userRepo:       d.UserRepo,
		messageService: d.MessageService,
		friendService:  d.FriendService,
		hub:            d.Hub,
		secret:         d.Secret,
		log:            d.Log,
	}
}

// Register 注册所有 API 路由。
func (h *Handlers) Register(mux *http.ServeMux) {
	// 公开接口
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)

	// WebSocket（token 走查询参数）
	mux.HandleFunc("GET /ws", ws.Handler(h.hub, h.secret, h.messageService, h.log))

	// 需登录接口
	mux.HandleFunc("GET /api/users/me", h.RequireAuth(h.me))
	mux.HandleFunc("GET /api/users/search", h.RequireAuth(h.search))
	mux.HandleFunc("GET /api/users/online", h.RequireAuth(h.onlineUsers))
	mux.HandleFunc("GET /api/messages/private", h.RequireAuth(h.privateHistory))

	// 好友
	mux.HandleFunc("POST /api/friends/request", h.RequireAuth(h.sendFriendRequest))
	mux.HandleFunc("POST /api/friends/accept", h.RequireAuth(h.acceptFriend))
	mux.HandleFunc("POST /api/friends/reject", h.RequireAuth(h.rejectFriend))
	mux.HandleFunc("POST /api/friends/delete", h.RequireAuth(h.deleteFriend))
	mux.HandleFunc("GET /api/friends", h.RequireAuth(h.listFriends))
	mux.HandleFunc("GET /api/friends/requests", h.RequireAuth(h.listFriendRequests))
}

// RequireAuth 鉴权中间件。
func (h *Handlers) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == "" || token == authHeader {
			httpx.Error(w, http.StatusUnauthorized, "未登录")
			return
		}
		claims, err := tokenpkg.ParseToken(token, h.secret)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "登录已过期，请重新登录")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserID, claims.UserID)
		next(w, r.WithContext(ctx))
	}
}

func userIDFrom(r *http.Request) int64 {
	v, _ := r.Context().Value(ctxUserID).(int64)
	return v
}
