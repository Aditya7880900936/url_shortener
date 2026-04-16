package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var clients = make(map[string]int)
var mu sync.Mutex

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		clients[ip]++
		count := clients[ip]
		mu.Unlock()

		if count > 20 {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}

		go func() {
			time.Sleep(time.Minute)
			mu.Lock()
			clients[ip]--
			mu.Unlock()
		}()

		c.Next()
	}
}