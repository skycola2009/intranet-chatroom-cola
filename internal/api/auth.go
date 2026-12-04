package api

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

func (h *Handlers) register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username      string `json:"username"`
		Nickname      string `json:"nickname"`
		Password      string `json:"password"`
		CaptchaID     string `json:"captchaId"`
		CaptchaAnswer string `json:"captchaAnswer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	// 注册必须通过人机校验
	if !verifyCaptcha(req.CaptchaID, req.CaptchaAnswer) {
		httpx.JSON(w, http.StatusBadRequest, map[string]any{"error": "验证码错误", "captchaRequired": true})
		return
	}
	u, token, err := h.authService.Register(req.Username, req.Nickname, req.Password)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"token": token, "user": u})
}

func (h *Handlers) login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username      string `json:"username"`
		Password      string `json:"password"`
		CaptchaID     string `json:"captchaId"`
		CaptchaAnswer string `json:"captchaAnswer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	username := strings.TrimSpace(req.Username)

	// 多次失败后强制人机校验
	if loginLim.needCaptcha(username) && !verifyCaptcha(req.CaptchaID, req.CaptchaAnswer) {
		httpx.JSON(w, http.StatusUnauthorized, map[string]any{
			"error":           "请先完成验证码",
			"captchaRequired": true,
		})
		return
	}

	u, token, err := h.authService.Login(username, req.Password)
	if err != nil {
		loginLim.fail(username)
		httpx.JSON(w, http.StatusUnauthorized, map[string]any{
			"error":           err.Error(),
			"captchaRequired": loginLim.needCaptcha(username),
		})
		return
	}
	loginLim.reset(username)
	// 记录内网登录 IP
	_ = h.userRepo.UpdateLastLoginIP(u.ID, clientIP(r))
	httpx.JSON(w, http.StatusOK, map[string]any{"token": token, "user": u})
}

// clientIP 取客户端内网 IP（去掉端口）。
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
