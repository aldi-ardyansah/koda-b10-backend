package router

import (
	"github.com/aldi-ardyansah/koda-b10-backend/internal/controller"
	"github.com/aldi-ardyansah/koda-b10-backend/internal/middleware"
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

	protected := users.Group("")
	protected.Use(middleware.AuthMiddleware())
	protected.GET("", usersController.GetAll)
	protected.GET("/:id", usersController.GetByID)
	protected.POST("", usersController.Create)
	protected.PUT("/:id", usersController.Update)
	protected.DELETE("/:id", usersController.Delete)
}
