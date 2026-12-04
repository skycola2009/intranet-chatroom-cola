package api

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"os"

	"github.com/dchest/captcha"
	"github.com/skycola2009/intranet-chatroom-cola/internal/httpx"
)

// 仅测试用：设置 CHATROOM_TEST_SKIP_CAPTCHA=1 可跳过验证码（默认关闭，生产不设置）。
var testSkipCaptcha = os.Getenv("CHATROOM_TEST_SKIP_CAPTCHA") == "1"

// getCaptcha 生成一张验证码图片，返回 id 与 base64 PNG（前端直接展示）。
func (h *Handlers) getCaptcha(w http.ResponseWriter, r *http.Request) {
	id := captcha.New()
	var buf bytes.Buffer
	if err := captcha.WriteImage(&buf, id, 150, 56); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "生成验证码失败")
		return
	}
	img := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	httpx.JSON(w, http.StatusOK, map[string]any{"id": id, "image": img})
}

// verifyCaptcha 校验验证码（一次性，校验后即失效）。
func verifyCaptcha(id, answer string) bool {
	if testSkipCaptcha {
		return true
	}
	if id == "" || answer == "" {
		return false
	}
	return captcha.VerifyString(id, answer)
}
