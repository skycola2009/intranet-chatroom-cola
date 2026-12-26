package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

func (h *Handlers) createGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	g, err := h.groupService.CreateGroup(userIDFrom(r), req.Name, req.Description)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, g)
}

func (h *Handlers) joinGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GroupID int64 `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.JoinGroup(req.GroupID, userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) leaveGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GroupID int64 `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.LeaveGroup(req.GroupID, userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) disbandGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GroupID int64 `json:"groupId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.DisbandGroup(req.GroupID, userIDFrom(r)); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) listMyGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.groupService.ListMyGroups(userIDFrom(r))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, groups)
}

func (h *Handlers) searchGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := h.groupService.SearchGroups(r.URL.Query().Get("q"))
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, groups)
}

func (h *Handlers) listGroupMembers(w http.ResponseWriter, r *http.Request) {
	groupID, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	members, err := h.groupService.ListMembers(groupID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, members)
}

func (h *Handlers) setGroupAdmin(w http.ResponseWriter, r *http.Request) {
	groupID, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		UserID int64 `json:"userId"`
		Set    bool  `json:"set"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.SetAdmin(groupID, userIDFrom(r), req.UserID, req.Set); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) kickGroupMember(w http.ResponseWriter, r *http.Request) {
	groupID, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		UserID int64 `json:"userId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.Kick(groupID, userIDFrom(r), req.UserID); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) muteGroupMember(w http.ResponseWriter, r *http.Request) {
	groupID, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		UserID   int64 `json:"userId"`
		Duration int64 `json:"duration"` // 秒，<=0 表示永久
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.Mute(groupID, userIDFrom(r), req.UserID, req.Duration); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handlers) setGroupAnnouncement(w http.ResponseWriter, r *http.Request) {
	groupID, _ := strconv.ParseInt(httpx.PathValue(r, "id"), 10, 64)
	var req struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.groupService.SetAnnouncement(groupID, userIDFrom(r), req.Text); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}
