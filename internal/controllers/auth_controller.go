package controllers

import (
	"net/http"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/models"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/views"
	"github.com/gin-gonic/gin"
)

var users []models.User

func Register(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil ||
		user.Name == "" ||
		user.Email == "" ||
		user.Password == "" {

		views.Response(
			c,
			http.StatusBadRequest,
			"Invalid user data",
		)
		return
	}

	for _, u := range users {
		if u.Email == user.Email {
			views.Response(
				c,
				http.StatusConflict,
				"Email already registered",
			)
			return
		}
	}

	users = append(users, user)

	views.Response(
		c,
		http.StatusCreated,
		"Register successful",
	)
}

func Login(c *gin.Context) {
	var input models.User

	if err := c.ShouldBindJSON(&input); err != nil {
		views.Response(
			c,
			http.StatusBadRequest,
			"Invalid request",
		)
		return
	}

	for _, user := range users {
		if user.Email == input.Email &&
			user.Password == input.Password {

			c.JSON(http.StatusOK, gin.H{
				"message": "Login successful",
				"user": gin.H{
					"name":  user.Name,
					"email": user.Email,
				},
			})
			return
		}
	}

	views.Response(
		c,
		http.StatusUnauthorized,
		"Invalid email or password",
	)
}
