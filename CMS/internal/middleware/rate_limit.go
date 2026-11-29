package middleware

import (
	"net/http"
	"sync"
	"time"

	"CMS/config"
	"CMS/internal/dto"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count       int
	windowStart time.Time
}

// RateLimiter membatasi jumlah request per IP dalam rentang waktu tertentu (pencegahan brute-force)
type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateLimitEntry
}

// NewRateLimiter membuat instance RateLimiter baru
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		entries: make(map[string]*rateLimitEntry),
	}
}

// Limit mengembalikan middleware Gin yang membatasi request pada endpoint sensitif (login, register, dll.)
func (rl *RateLimiter) Limit() gin.HandlerFunc {
	return func(c *gin.Context) {
		maxReq := config.AppConfig.RateLimitMax
		window := config.AppConfig.RateLimitWindow
		if maxReq <= 0 {
			maxReq = 10
		}
		if window <= 0 {
			window = time.Minute
		}

		key := c.ClientIP() + ":" + c.FullPath()
		now := time.Now()

		rl.mu.Lock()
		entry, exists := rl.entries[key]
		if !exists || now.Sub(entry.windowStart) >= window {
			rl.entries[key] = &rateLimitEntry{
				count:       1,
				windowStart: now,
			}
			rl.mu.Unlock()
			c.Next()
			return
		}

		if entry.count >= maxReq {
			rl.mu.Unlock()
			dto.Error(c, http.StatusTooManyRequests, "Terlalu banyak percobaan. Silakan coba lagi beberapa saat.", nil)
			c.Abort()
			return
		}

		entry.count++
		rl.mu.Unlock()
		c.Next()
	}
}

