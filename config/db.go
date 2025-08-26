package config

import (
	"log"

	"github.com/jinzhu/gorm"
	_ "github.com/mattn/go-sqlite3"
)

func ConnectDB() *gorm.DB {
	db, err := gorm.Open("sqlite3", "./auth.db")
	if err != nil {
		log.Fatal("Erro ao conectar com o banco:", err)
	}

	db.LogMode(true)
	return db
}
