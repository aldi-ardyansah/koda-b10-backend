package main

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

type UserResponse struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users = make(map[string]User)

var nextID = 1

func main() {
	r := gin.Default()

	// REGISTER
	r.POST("/register", func(c *gin.Context) {
		var input User

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Validation failed",
				"message": err.Error(),
			})
			return
		}

		input.Email = strings.ToLower(strings.TrimSpace(input.Email))

		if _, exists := users[input.Email]; exists {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Email already registered",
			})
			return
		}

		user := User{
			ID:       nextID,
			Name:     input.Name,
			Email:    input.Email,
			Password: input.Password,
		}

		users[input.Email] = user
		nextID++

		c.JSON(http.StatusCreated, gin.H{
			"message": "Register successful",
			"data": UserResponse{
				ID:    user.ID,
				Name:  user.Name,
				Email: user.Email,
			},
		})
	})

	// LOGIN
	r.POST("/login", func(c *gin.Context) {
		var input struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required"`
		}

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Validation failed",
				"message": err.Error(),
			})
			return
		}

		input.Email = strings.ToLower(strings.TrimSpace(input.Email))

		user, exists := users[input.Email]

		if !exists || user.Password != input.Password {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid email or password",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"data": UserResponse{
				ID:    user.ID,
				Name:  user.Name,
				Email: user.Email,
			},
		})
	})

	r.Run(":9000")
}
