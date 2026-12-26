package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/internal/model"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
)

// RequireAdmin 管理员鉴权中间件。
func (h *Handlers) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return h.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		role := roleFrom(r)
		if role != "admin" && role != "super_admin" {
			httpx.Error(w, http.StatusForbidden, "需要管理员权限")
			return
		}
		next(w, r)
	})
}

func (h *Handlers) adminStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.adminService.Stats()
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	stats["onlineUsers"] = len(h.hub.OnlineUserIDs())
	httpx.JSON(w, http.StatusOK, stats)
}

func (h *Handlers) adminListUsers(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	users, total, err := h.adminService.ListUsers(r.URL.Query().Get("q"), offset, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	online := map[int64]bool{}
	for _, id := range h.hub.OnlineUserIDs() {
		online[id] = true
	}
	type userItem struct {
		model.User
		Online bool `json:"online"`
	}
	items := make([]userItem, 0, len(users))
	for _, u := range users {
		items = append(items, userItem{User: u, Online: online[u.ID]})
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

func (h *Handlers) adminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	if err := h.adminService.DeleteUser(userIDFrom(r), id); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminSetUserStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.adminService.SetUserStatus(userIDFrom(r), id, req.Status); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Status == "banned" {
		// 实时通知被封禁用户强制下线
		h.hub.SendToUser(id, ws.EncodeEvent(ws.TypeAccountBanned, nil))
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminResetPassword(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.adminService.ResetPassword(userIDFrom(r), id, req.Password); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminSetUserRole(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		Role string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.adminService.SetUserRole(userIDFrom(r), id, req.Role); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminListGroups(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	groups, total, err := h.adminService.ListGroups(offset, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": groups, "total": total})
}

func (h *Handlers) adminDisbandGroup(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	if err := h.adminService.DisbandGroup(userIDFrom(r), id); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminListMessages(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	msgs, total, err := h.adminService.ListMessages(r.URL.Query().Get("q"), offset, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"items": msgs, "total": total})
}

func (h *Handlers) adminDeleteMessage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	if err := h.adminService.DeleteMessage(userIDFrom(r), id); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) adminListLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	logs, err := h.adminService.ListLogs(limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, logs)
}
