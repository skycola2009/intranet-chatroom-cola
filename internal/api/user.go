package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
	"github.com/skycola2009/intranet-chatroom-cola/internal/repo"
)

func (h *Handlers) me(w http.ResponseWriter, r *http.Request) {
	u, err := h.userRepo.GetByID(userIDFrom(r))
	if err == repo.ErrNotFound {
		httpx.Error(w, http.StatusNotFound, "用户不存在")
		return
	}
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	u.PasswordHash = ""
	httpx.JSON(w, http.StatusOK, u)
}

func (h *Handlers) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	users, err := h.userRepo.Search(q, 20)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "服务器错误")
		return
	}
	httpx.JSON(w, http.StatusOK, users)
}

// uploadAvatar 上传/更新当前用户头像。
func (h *Handlers) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		httpx.Error(w, http.StatusBadRequest, "上传失败，文件过大")
		return
	}
	file, header, err := r.FormFile("avatar")
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "请选择图片")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
	default:
		httpx.Error(w, http.StatusBadRequest, "仅支持 jpg/png/gif/webp 图片")
		return
	}

	dir := filepath.Join(h.uploadDir, "avatars")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败")
		return
	}
	uid := userIDFrom(r)
	filename := fmt.Sprintf("%d_%d%s", uid, time.Now().UnixNano(), ext)
	dst := filepath.Join(dir, filename)
	out, err := os.Create(dst)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "保存失败")
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		httpx.Error(w, http.StatusInternalServerError, "保存失败")
		return
	}
	out.Close()

	avatarURL := "/uploads/avatars/" + filename
	if err := h.userRepo.UpdateAvatar(uid, avatarURL); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "更新资料失败")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"avatar": avatarURL})
}

// changePassword 修改当前用户（含系统管理员）自己的密码。
func (h *Handlers) changePassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := h.authService.ChangePassword(userIDFrom(r), req.OldPassword, req.NewPassword); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"ok": true})
}
