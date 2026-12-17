package views

import "github.com/gin-gonic/gin"

func Response(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{
		"message": message,
	})
}
