package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

func (h *Handlers) listNotifications(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := h.notificationService.List(userIDFrom(r), limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

func (h *Handlers) unreadCount(w http.ResponseWriter, r *http.Request) {
	n, err := h.notificationService.UnreadCount(userIDFrom(r))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"count": n})
}

func (h *Handlers) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.notificationService.MarkRead(userIDFrom(r), req.ID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) markAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	if err := h.notificationService.MarkAllRead(userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}
