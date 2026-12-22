package router

import (
	"github.com/aldi-ardyansah/koda-b10-backend/internal/middleware"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func SetupRouter(db *pgxpool.Pool) *gin.Engine {
	router := gin.Default()
	router.Use(middleware.CORSMiddleware())
	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "koda-b10-backend is running"})
	})
	InitUsersRouter(router, db)
	InitMovieRouters(router, db)
	return router
}
