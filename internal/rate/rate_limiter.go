package rate

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimiter struct {
	buckets map[string]*Bucket
	mu      sync.RWMutex
	rate    int
	window  time.Duration
}

type Bucket struct {
	tokens    int
	maxTokens int
	lastRefill time.Time
}

func NewRateLimiter(rate int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*Bucket),
		rate:    rate,
		window:  window,
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP()

		if !rl.Allow(key) {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "请求过于频繁，请稍后再试"})
			c.Abort()
			return
		}

		c.Next()
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		bucket = &Bucket{
			tokens:     rl.rate - 1,
			maxTokens:  rl.rate,
			lastRefill: time.Now(),
		}
		rl.buckets[key] = bucket
		return true
	}

	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill)
	refillCount := int(elapsed / rl.window) * rl.rate

	if refillCount > 0 {
		bucket.tokens += refillCount
		if bucket.tokens > bucket.maxTokens {
			bucket.tokens = bucket.maxTokens
		}
		bucket.lastRefill = now
	}

	if bucket.tokens <= 0 {
		return false
	}

	bucket.tokens--
	return true
}

func (rl *RateLimiter) Reset(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.buckets, key)
}

func (rl *RateLimiter) CleanExpired() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for key, bucket := range rl.buckets {
		if now.Sub(bucket.lastRefill) > rl.window*2 {
			delete(rl.buckets, key)
		}
	}
}

func (rl *RateLimiter) GetStatus(key string) (int, bool) {
	rl.mu.RLock()
	defer rl.mu.RUnlock()

	bucket, exists := rl.buckets[key]
	if !exists {
		return rl.rate, true
	}

	return bucket.tokens, bucket.tokens > 0
}
