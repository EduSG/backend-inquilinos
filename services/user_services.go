package services

import (
	"backend-inquilinos/repositories"
	"backend-inquilinos/utils"
	"fmt"
)

type AuthService struct {
	UserRepo *repositories.UserRepository
}

func NewAuthService(userRepo *repositories.UserRepository) *AuthService {
	return &AuthService{UserRepo: userRepo}
}

func (service *AuthService) Authenticate(username, password string) (string, error) {
	user, err := service.UserRepo.FindByUsername(username)
	if err != nil {
		return "", fmt.Errorf("usuário não encontrado")
	}

	if user.Password != password {
		return "", fmt.Errorf("senha inválida")
	}

	token, err := utils.GenerateToken(user.Username)
	if err != nil {
		return "", fmt.Errorf("erro ao gerar token")
	}

	return token, nil
}
