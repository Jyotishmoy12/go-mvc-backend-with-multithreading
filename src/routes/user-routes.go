package routes

import (
	"go-mvc-backend/src/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(
	router *gin.Engine,
	userController *controllers.UserController,
) {
	api := router.Group("/api/v1")
	{
		api.GET("/users", userController.GetUsers)
	}
}
