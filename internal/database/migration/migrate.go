package migration

import (
	"fmt"
	"log"

	articalModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"
	userModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
)

func Migrate() {
	db := database.Connection()
	err := db.AutoMigrate(&userModel.User{}, &articalModel.Artical{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	fmt.Println("Database migrated successfully")
}
