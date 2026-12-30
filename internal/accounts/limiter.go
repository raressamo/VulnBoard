package accounts

import (
	"sync"
	"time"
)

const loginWindow = 10 * time.Minute
const maxAttemptsPerIP = 50
const maxAttemptsPerAccount = 5

type attemptWindow struct {
	count  int
	endsAt time.Time
}

type loginLimiter struct {
	mu      sync.Mutex
	windows map[string]attemptWindow
	now     func() time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{windows: map[string]attemptWindow{}, now: time.Now}
}

func (l *loginLimiter) attempt(ip, email string) (retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.removeExpired()

	if wait := l.count(ip, maxAttemptsPerIP); wait > 0 {
		return wait
	}
	return l.count(ip+" "+email, maxAttemptsPerAccount)
}

func (l *loginLimiter) reset(ip, email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.windows, ip+" "+email)
}

func (l *loginLimiter) count(key string, limit int) time.Duration {
	window, found := l.windows[key]
	if !found {
		window.endsAt = l.now().Add(loginWindow)
	}
	if window.count >= limit {
		return window.endsAt.Sub(l.now())
	}
	window.count++
	l.windows[key] = window
	return 0
}

func (l *loginLimiter) removeExpired() {
	for key, window := range l.windows {
		if !l.now().Before(window.endsAt) {
			delete(l.windows, key)
		}
	}
}
