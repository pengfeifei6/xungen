package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/response"
)

type rateBucket struct {
	count     int
	expiresAt time.Time
}

func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	buckets := map[string]rateBucket{}

	return func(c *gin.Context) {
		now := time.Now()
		key := c.ClientIP() + ":" + c.FullPath()

		mu.Lock()
		bucket := buckets[key]
		if now.After(bucket.expiresAt) {
			bucket = rateBucket{expiresAt: now.Add(window)}
		}
		bucket.count++
		buckets[key] = bucket

		allowed := bucket.count <= limit
		mu.Unlock()

		if !allowed {
			response.Fail(c, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}

		c.Next()
	}
}
