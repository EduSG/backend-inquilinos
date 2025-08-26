package controllers

import (
	"backend-inquilinos/models"
	"backend-inquilinos/repositories"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	UserRepo *repositories.UserRepository
}

// GetUsers lista todos os usuários
func (controller *UserController) GetUsers(c *gin.Context) {
	var users []models.User
	if err := controller.UserRepo.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar usuários"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": users})
}
