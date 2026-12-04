package api

import (
	"net/http"
	"strconv"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

// onlineUsers 返回当前在线用户 ID 列表。
func (h *Handlers) onlineUsers(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, map[string]any{"onlineUserIds": h.hub.OnlineUserIDs()})
}

// privateHistory 返回当前用户与某人的私聊历史（分页）。
func (h *Handlers) privateHistory(w http.ResponseWriter, r *http.Request) {
	peerID, err := strconv.ParseInt(r.URL.Query().Get("peer"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "参数 peer 错误")
		return
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	msgs, err := h.messageService.GetPrivateHistory(userIDFrom(r), peerID, before, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, msgs)
}

// groupHistory 返回群聊历史消息（分页）。
func (h *Handlers) groupHistory(w http.ResponseWriter, r *http.Request) {
	groupID, err := strconv.ParseInt(r.URL.Query().Get("group"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "参数 group 错误")
		return
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	msgs, err := h.messageService.GetGroupHistory(groupID, before, limit)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, msgs)
}
