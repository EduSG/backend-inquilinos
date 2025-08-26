package models

import (
	"backend-inquilinos/types"

	"github.com/jinzhu/gorm"
)

type User struct {
	ID       uint   `gorm:"primary_key"`
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&User{})
}

func (u *User) ToDTO() *types.User {
	return &types.User{
		ID:       u.ID,
		Username: u.Username,
	}
}
