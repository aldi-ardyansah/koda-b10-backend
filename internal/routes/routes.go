package routes

import (
	"database/sql"

	"github.com/aldi-ardyansah/koda-b10-backend/internal/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(db *sql.DB) *gin.Engine {
	r := gin.Default()

	// Authentication
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	// Movie
	r.GET("/movies", controllers.GetMovies(db))
	r.GET("/movies/:id", controllers.GetMovieByID(db))
	r.POST("/movies", controllers.CreateMovie(db))
	r.PUT("/movies/:id", controllers.UpdateMovie(db))

	return r
}
