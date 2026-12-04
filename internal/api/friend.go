package api

import (
	"encoding/json"
	"net/http"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

func (h *Handlers) sendFriendRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To      int64  `json:"to"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.friendService.SendRequest(userIDFrom(r), req.To, req.Message); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) acceptFriend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RequestID int64 `json:"requestId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.friendService.AcceptRequest(req.RequestID, userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) rejectFriend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RequestID int64 `json:"requestId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.friendService.RejectRequest(req.RequestID, userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) deleteFriend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FriendID int64 `json:"friendId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.friendService.DeleteFriend(userIDFrom(r), req.FriendID); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) listFriends(w http.ResponseWriter, r *http.Request) {
	friends, err := h.friendService.ListFriends(userIDFrom(r))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, friends)
}

func (h *Handlers) listFriendRequests(w http.ResponseWriter, r *http.Request) {
	reqs, err := h.friendService.ListPendingRequests(userIDFrom(r))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, reqs)
}
