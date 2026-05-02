package database

import (
	"fmt"
	"log"

	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() {

	configs := config.Get()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		configs.DB.User, configs.DB.Password, configs.DB.Host, configs.DB.Port, configs.DB.Name)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	DB = db
}
