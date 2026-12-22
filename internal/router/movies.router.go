package router

import (
	"github.com/aldi-ardyansah/koda-b10-backend/internal/controller"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitMovieRouters(router *gin.Engine, db *pgxpool.Pool) {
	repository := repository.NewMoviesRepository(db)
	service := service.NewMoviesService(repository)
	controller := controller.NewMoviesController(service)

	movies := router.Group("/movies")
	movies.GET("", controller.GetAll)
	movies.GET("/:id", controller.GetByID)
	movies.POST("", controller.Create)
	movies.PATCH("/:id", controller.UpdateByID)
}
