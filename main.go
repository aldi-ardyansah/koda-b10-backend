package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

var users []User

func main() {
	r := gin.Default()

	// REGISTER
	r.POST("/register", func(c *gin.Context) {
		var user User

		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid JSON",
			})
			return
		}

		if user.Name == "" || user.Email == "" || user.Password == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "All fields are required",
			})
			return
		}

		if len(user.Password) < 8 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Password must be at least 8 characters",
			})
			return
		}

		users = append(users, user)

		c.JSON(http.StatusCreated, gin.H{
			"message": "Register successful",
		})
	})

	// LOGIN
	r.POST("/login", func(c *gin.Context) {
		var input User

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid JSON",
			})
			return
		}

		for _, user := range users {
			if user.Email == input.Email && user.Password == input.Password {
				c.JSON(http.StatusOK, gin.H{
					"message": "Login successful",
				})
				return
			}
		}

		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid email or password",
		})
	})

	r.Run("localhost:9000")
}
