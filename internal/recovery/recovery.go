package recovery

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[PANIC] %v\n%s", err, string(debug.Stack()))

				stackLines := 5
				stack := string(debug.Stack())
				lines := splitLines(stack)
				if len(lines) > stackLines {
					lines = lines[:stackLines]
				}
				shortStack := joinLines(lines)

				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "服务器内部错误",
					"message": fmt.Sprintf("%v", err),
					"stack":   shortStack,
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			line := s[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			lines = append(lines, line)
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func joinLines(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}
