package main

import (
	"backend-inquilinos/config"
	"backend-inquilinos/controllers"
	"backend-inquilinos/repositories"
	"backend-inquilinos/routes"
	"backend-inquilinos/services"
)

func main() {
	db := config.ConnectDB()

	userRepo := repositories.NewUserRepository(db)
	authService := services.NewAuthService(userRepo)
	authController := controllers.AuthController{AuthService: authService}

	r := routes.SetupRouter(&authController)

	r.Run(":8080")
}
