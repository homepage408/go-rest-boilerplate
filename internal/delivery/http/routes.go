package http

import (
	"github.com/gin-gonic/gin"
	"github.com/homepage408/go-rest-boilerplate/di"
)

func NewRouter(di *di.Application) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/", di.HealthHandler.Root)
	router.GET("/health", di.HealthHandler.Health)

	v1 := router.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", di.Handler.Register)
			auth.POST("/login", di.Handler.Login)
		}
	}

	return router
}
