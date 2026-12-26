package api

import (
	"context"
	"golang.org/x/exp/slog"
	"net/http"
	"strings"

	tokenpkg "github.com/skycola2009/intranet-chatroom-cola/internal/auth"
	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
	"github.com/skycola2009/intranet-chatroom-cola/internal/service"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
)

type ctxKey string

const (
	ctxUserID ctxKey = "userID"
	ctxRole   ctxKey = "role"
)

// Deps 处理器依赖集合。
type Deps struct {
	AuthService         *service.AuthService
	UserRepo            *repo.UserRepo
	MessageService      *service.MessageService
	FriendService       *service.FriendService
	GroupService        *service.GroupService
	NotificationService *service.NotificationService
	AdminService        *service.AdminService
	UploadDir           string
	Hub                 *ws.Hub
	Secret              []byte
	Log                 *slog.Logger
}

// Handlers 聚合所有 HTTP 处理器。
type Handlers struct {
	authService         *service.AuthService
	userRepo            *repo.UserRepo
	messageService      *service.MessageService
	friendService       *service.FriendService
	groupService        *service.GroupService
	notificationService *service.NotificationService
	adminService        *service.AdminService
	uploadDir           string
	hub                 *ws.Hub
	secret              []byte
	log                 *slog.Logger
}

func NewHandlers(d Deps) *Handlers {
	return &Handlers{
		authService:         d.AuthService,
		userRepo:            d.UserRepo,
		messageService:      d.MessageService,
		friendService:       d.FriendService,
		groupService:        d.GroupService,
		notificationService: d.NotificationService,
		adminService:        d.AdminService,
		uploadDir:           d.UploadDir,
		hub:                 d.Hub,
		secret:              d.Secret,
		log:                 d.Log,
	}
}

// Register 注册所有 API 路由。
func (h *Handlers) Register(mux *httpx.Mux) {
	// 公开接口
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("GET /api/captcha", h.getCaptcha)

	// WebSocket（token 走查询参数）
	mux.HandleFunc("GET /ws", ws.Handler(h.hub, h.secret, h.messageService, func(uid int64) bool {
		u, err := h.userRepo.GetByID(uid)
		return err == nil && u.Status == "banned"
	}, h.log))

	// 需登录接口
	mux.HandleFunc("GET /api/users/me", h.RequireAuth(h.me))
	mux.HandleFunc("GET /api/users/search", h.RequireAuth(h.search))
	mux.HandleFunc("GET /api/users/online", h.RequireAuth(h.onlineUsers))
	mux.HandleFunc("POST /api/users/avatar", h.RequireAuth(h.uploadAvatar))
	mux.HandleFunc("POST /api/users/password", h.RequireAuth(h.changePassword))
	mux.HandleFunc("GET /api/messages/private", h.RequireAuth(h.privateHistory))
	mux.HandleFunc("GET /api/messages/group", h.RequireAuth(h.groupHistory))

	// 好友
	mux.HandleFunc("POST /api/friends/request", h.RequireAuth(h.sendFriendRequest))
	mux.HandleFunc("POST /api/friends/accept", h.RequireAuth(h.acceptFriend))
	mux.HandleFunc("POST /api/friends/reject", h.RequireAuth(h.rejectFriend))
	mux.HandleFunc("POST /api/friends/delete", h.RequireAuth(h.deleteFriend))
	mux.HandleFunc("GET /api/friends", h.RequireAuth(h.listFriends))
	mux.HandleFunc("GET /api/friends/requests", h.RequireAuth(h.listFriendRequests))

	// 群组
	mux.HandleFunc("POST /api/groups", h.RequireAuth(h.createGroup))
	mux.HandleFunc("POST /api/groups/join", h.RequireAuth(h.joinGroup))
	mux.HandleFunc("POST /api/groups/leave", h.RequireAuth(h.leaveGroup))
	mux.HandleFunc("POST /api/groups/disband", h.RequireAuth(h.disbandGroup))
	mux.HandleFunc("GET /api/groups", h.RequireAuth(h.listMyGroups))
	mux.HandleFunc("GET /api/groups/search", h.RequireAuth(h.searchGroups))
	mux.HandleFunc("GET /api/groups/{id}/members", h.RequireAuth(h.listGroupMembers))
	mux.HandleFunc("POST /api/groups/{id}/admin", h.RequireAuth(h.setGroupAdmin))
	mux.HandleFunc("POST /api/groups/{id}/kick", h.RequireAuth(h.kickGroupMember))
	mux.HandleFunc("POST /api/groups/{id}/mute", h.RequireAuth(h.muteGroupMember))
	mux.HandleFunc("POST /api/groups/{id}/announcement", h.RequireAuth(h.setGroupAnnouncement))

	// 通知
	mux.HandleFunc("GET /api/notifications", h.RequireAuth(h.listNotifications))
	mux.HandleFunc("GET /api/notifications/unread", h.RequireAuth(h.unreadCount))
	mux.HandleFunc("POST /api/notifications/read", h.RequireAuth(h.markNotificationRead))
	mux.HandleFunc("POST /api/notifications/read-all", h.RequireAuth(h.markAllNotificationsRead))

	// 管理员后台
	mux.HandleFunc("GET /api/admin/stats", h.RequireAdmin(h.adminStats))
	mux.HandleFunc("GET /api/admin/users", h.RequireAdmin(h.adminListUsers))
	mux.HandleFunc("DELETE /api/admin/users/{id}", h.RequireAdmin(h.adminDeleteUser))
	mux.HandleFunc("POST /api/admin/users/{id}/status", h.RequireAdmin(h.adminSetUserStatus))
	mux.HandleFunc("POST /api/admin/users/{id}/password", h.RequireAdmin(h.adminResetPassword))
	mux.HandleFunc("POST /api/admin/users/{id}/role", h.RequireAdmin(h.adminSetUserRole))
	mux.HandleFunc("GET /api/admin/groups", h.RequireAdmin(h.adminListGroups))
	mux.HandleFunc("POST /api/admin/groups/{id}/disband", h.RequireAdmin(h.adminDisbandGroup))
	mux.HandleFunc("GET /api/admin/messages", h.RequireAdmin(h.adminListMessages))
	mux.HandleFunc("DELETE /api/admin/messages/{id}", h.RequireAdmin(h.adminDeleteMessage))
	mux.HandleFunc("GET /api/admin/logs", h.RequireAdmin(h.adminListLogs))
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
		user, err := h.userRepo.GetByID(claims.UserID)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "登录已失效，请重新登录")
			return
		}
		if user.Status == "banned" {
			httpx.Error(w, http.StatusUnauthorized, "账户已被封禁")
			return
		}
		ctx := context.WithValue(r.Context(), ctxUserID, claims.UserID)
		ctx = context.WithValue(ctx, ctxRole, claims.Role)
		next(w, r.WithContext(ctx))
	}
}

func userIDFrom(r *http.Request) int64 {
	v, _ := r.Context().Value(ctxUserID).(int64)
	return v
}

func roleFrom(r *http.Request) string {
	v, _ := r.Context().Value(ctxRole).(string)
	return v
}
