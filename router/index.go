package router

import (
	"net/http"

	"github.com/KetilJacobsen/golang-gin-web-development/router/handlers"
	"github.com/gin-gonic/gin"
)

func MountRoutes() *gin.Engine {
	handler := gin.Default() // Create Gin handler
	handler.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Ok from Air",
		})
	})

	taskRoutes := handler.Group("/task")
	{
		taskRoutes.POST("/", handlers.SaveTask)
		taskRoutes.GET("/", handlers.ReadTask)
	}

	handler.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{"message": "Route not found"})
	})

	return handler

}
