package router

import (
	"github.com/aldi-ardyansah/koda-b10-backend/internal/controller"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/repository"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitUsersRouter(router *gin.Engine, db *pgxpool.Pool) {
	repo := repository.NewUsersRepository(db)
	usersService := service.NewUsersService(repo)
	usersController := controller.NewUsersController(usersService)

	users := router.Group("/users")
	users.POST("/register", usersController.Register)
	users.POST("/login", usersController.Login)
	users.GET("", usersController.GetAll)
	users.GET("/:id", usersController.GetByID)
	users.POST("", usersController.Create)
	users.PUT("/:id", usersController.Update)
	users.DELETE("/:id", usersController.Delete)
}
