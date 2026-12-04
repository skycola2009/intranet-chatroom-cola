package api

import (
	"encoding/json"
	"net/http"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/internal/ws"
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
	from := userIDFrom(r)
	if err := h.friendService.SendRequest(from, req.To, req.Message); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	// 实时通知被申请方：申请列表刷新 + 系统通知
	h.hub.SendToUser(req.To, ws.EncodeEvent(ws.TypeFriendRequest, map[string]any{"fromUserId": from}))
	senderName := "有人"
	if sender, err := h.userRepo.GetByID(from); err == nil {
		if sender.Nickname != "" {
			senderName = sender.Nickname
		} else {
			senderName = sender.Username
		}
	}
	if n, err := h.notificationService.Create(req.To, "friend_request", "新的好友申请", senderName+" 请求加你为好友", from); err == nil {
		h.hub.SendToUser(req.To, ws.EncodeNotify(n))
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
	me := userIDFrom(r)
	requesterID, err := h.friendService.AcceptRequest(req.RequestID, me)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	// 双方好友/申请列表实时刷新
	h.hub.SendToUser(me, ws.EncodeEvent(ws.TypeFriendUpdate, map[string]any{"peerId": requesterID}))
	h.hub.SendToUser(requesterID, ws.EncodeEvent(ws.TypeFriendUpdate, map[string]any{"peerId": me}))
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
	me := userIDFrom(r)
	requesterID, err := h.friendService.RejectRequest(req.RequestID, me)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.hub.SendToUser(me, ws.EncodeEvent(ws.TypeFriendUpdate, nil))
	h.hub.SendToUser(requesterID, ws.EncodeEvent(ws.TypeFriendUpdate, nil))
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
	me := userIDFrom(r)
	if err := h.friendService.DeleteFriend(me, req.FriendID); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	h.hub.SendToUser(me, ws.EncodeEvent(ws.TypeFriendUpdate, nil))
	h.hub.SendToUser(req.FriendID, ws.EncodeEvent(ws.TypeFriendUpdate, nil))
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
