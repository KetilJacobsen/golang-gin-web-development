package router

import (
	"net/http"

	"github.com/KetilJacobsen/golang-gin-web-development/router/handlers"
	"github.com/gin-gonic/gin"
)

func MounteRoutes() *gin.Engine {
	handler := gin.Default() // Create Gin handler
	handler.GET("/", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Ok from Air",
		})
	})

	handler.POST("/task", handlers.SaveTask)
	return handler
}
