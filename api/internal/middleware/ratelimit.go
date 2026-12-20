package middleware

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/hiljaker/paymanesaymane/api/internal/pkg/apperror"
	"github.com/hiljaker/paymanesaymane/api/internal/pkg/httpapi"
)

type rateWindow struct {
	start time.Time
	count int
}

// RateLimiter adalah fixed-window per menit di memori proses.
type RateLimiter struct {
	mu      sync.Mutex
	windows map[string]*rateWindow
	now     func() time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		windows: make(map[string]*rateWindow),
		now:     time.Now,
	}
}

func (l *RateLimiter) Allow(key string, limit int) (bool, int) {
	if limit <= 0 {
		return true, 0
	}
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	window, ok := l.windows[key]
	if !ok || now.Sub(window.start) >= time.Minute {
		if len(l.windows) > 10_000 {
			l.cleanupLocked(now)
		}
		l.windows[key] = &rateWindow{start: now}
		window = l.windows[key]
	}
	if window.count >= limit {
		remaining := time.Minute - now.Sub(window.start)
		retryAfter := int(math.Ceil(remaining.Seconds()))
		if retryAfter < 1 {
			retryAfter = 1
		}
		return false, retryAfter
	}
	window.count++
	return true, 0
}

func (l *RateLimiter) cleanupLocked(now time.Time) {
	for key, window := range l.windows {
		if now.Sub(window.start) >= time.Minute {
			delete(l.windows, key)
		}
	}
}

func RateLimit(limiter *RateLimiter, limit int, keyFn func(*gin.Context) string) gin.HandlerFunc {
	if limit <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		allowed, retryAfter := limiter.Allow(keyFn(c), limit)
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			httpapi.Error(c, apperror.TooManyRequests())
			return
		}
		c.Next()
	}
}

func ClientIPKey(c *gin.Context) string {
	return c.ClientIP()
}
