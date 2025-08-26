package routes

import (
	"backend-inquilinos/controllers"
	"backend-inquilinos/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(authController *controllers.AuthController) *gin.Engine {
	r := gin.Default()

	r.POST("/login", authController.Login)

	r.POST("/register", authController.Register)

	protected := r.Group("/profile")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/", func(c *gin.Context) {
			username := c.MustGet("username").(string)
			c.JSON(200, gin.H{
				"message": "Profile",
				"user":    username,
			})
		})
	}

	return r
}
