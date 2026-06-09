package logging

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()

		log.Printf("[%s] %s %s %d %v %s",
			method, path, clientIP, status, latency, time.Now().Format("2006-01-02 15:04:05"))
	}
}

func DetailedLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery
		method := c.Request.Method
		userAgent := c.GetHeader("User-Agent")
		referer := c.GetHeader("Referer")

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		bodySize := c.Writer.Size()

		if query != "" {
			path = path + "?" + query
		}

		log.Printf("[ACCESS] %s %s %s %d %d %v UA=%s Ref=%s",
			method, path, clientIP, status, bodySize, latency, userAgent, referer)
	}
}
