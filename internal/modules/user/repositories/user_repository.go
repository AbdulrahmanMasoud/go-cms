package repositories

import (
	userModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"
	usereModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func New() *UserRepository {
	return &UserRepository{
		DB: database.Connection(),
	}
}

func (userRepo *UserRepository) Create(user userModel.User) usereModel.User {
	var newUser usereModel.User

	userRepo.DB.Create(&user).Scan(&newUser)

	return newUser
}
