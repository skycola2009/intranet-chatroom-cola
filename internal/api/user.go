package api

import (
	"net/http"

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
