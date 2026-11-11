package http

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/homepage408/go-rest-boilerplate/di"
)

func NewRouter(di *di.Application) *gin.Engine {
	router := gin.Default()

	v1 := router.Group("/api/v1")

	{
		// Users routes
		auth := v1.Group("/auth")
		{
			// users.POST("/register", userHandler.Register)
			auth.POST("/login")
		}
	}

	router.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("Hello %s", di.Cfg.Server.AppName)})
	})
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
