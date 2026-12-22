package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware is a simple exercise middleware. It is not production authentication.
func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if strings.TrimSpace(ctx.GetHeader("Authorization")) != "hello" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "unauthorized: use Authorization: hello",
				"error":   true,
			})
			return
		}
		ctx.Next()
	}
}
