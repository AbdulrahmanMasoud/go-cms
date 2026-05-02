package seeder

import (
	"fmt"
	"log"

	articalModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"
	userModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
	"golang.org/x/crypto/bcrypt"
)

func Seed() {
	db := database.Connection()
	password, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("failed to generate password: %v", err)
	}

	user := &userModel.User{
		Name:     "John Doe",
		Email:    "john.doe@example.com",
		Password: string(password),
	}

	db.Create(user)

	fmt.Println("User seeded successfully", user.Email)

	// Seed articles
	for i := 0; i < 10; i++ {
		articals := &articalModel.Artical{
			Title:   fmt.Sprintf("Article %d", i),
			Content: fmt.Sprintf("Content of article %d", i),
			UserID:  user.ID,
		}

		db.Create(articals)

		log.Printf("article seeded successfully %s \n", articals.Title)
	}

	fmt.Println("seeded successfully")
}
