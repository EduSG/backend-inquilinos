package types

import "github.com/dgrijalva/jwt-go"

type User struct {
	ID       uint   `gorm:"primary_key"`
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

type JWTClaims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}

type LoginResult struct {
	Token string `json:"token"`
}
