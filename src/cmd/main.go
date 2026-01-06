package main

import (
	"go-mvc-backend/src/controllers"
	"go-mvc-backend/src/repositories"
	"go-mvc-backend/src/routes"
	"go-mvc-backend/src/services"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	userRepo := &repositories.UserRepository{}
	userService := &services.UserService{}
	userController := controllers.NewUserController(userRepo, userService)
	routes.RegisterUserRoutes(router, userController)

	router.Run(":8080")
}
