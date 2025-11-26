package api

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(validTokens map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if len(token) < 8 || token[:7] != "Bearer " {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token format"})
			return
		}
		tok := token[7:]
		if _, ok := validTokens[tok]; !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Next()
	}
}

// Rate limit middleware placeholder
type RateLimiter struct{}
func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() } // TODO: implement
}

// Audit log middleware placeholder
func AuditLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() } // TODO: log requests
}
