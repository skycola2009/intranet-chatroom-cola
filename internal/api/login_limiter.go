package api

import (
	"sync"
	"time"
)

type loginAttempt struct {
	fails    int
	lastTime time.Time
}

type loginLimiter struct {
	mu       sync.Mutex
	attempts map[string]*loginAttempt
}

var loginLim = &loginLimiter{attempts: make(map[string]*loginAttempt)}

const (
	captchaAfterFails  = 3
	loginAttemptWindow = 10 * time.Minute
)

// needCaptcha 是否该用户名在窗口内失败次数已达阈值，需要验证码。
func (l *loginLimiter) needCaptcha(username string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.attempts[username]
	if !ok {
		return false
	}
	if time.Since(a.lastTime) > loginAttemptWindow {
		delete(l.attempts, username)
		return false
	}
	return a.fails >= captchaAfterFails
}

// fail 记录一次登录失败。
func (l *loginLimiter) fail(username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.attempts[username]
	if !ok {
		a = &loginAttempt{}
		l.attempts[username] = a
	}
	a.fails++
	a.lastTime = time.Now()
}

// reset 登录成功后清零。
func (l *loginLimiter) reset(username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, username)
}
