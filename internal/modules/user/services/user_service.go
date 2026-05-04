package services

import (
	"errors"

	userModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"
	UserRepository "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/repositories"
	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/requests"
	UserResponse "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/responses"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo UserRepository.UserRepositoryInterface
}

func New() *UserService {
	return &UserService{
		userRepo: UserRepository.New(),
	}
}

func (userServices *UserService) Create(request requests.RegisterRequest) (UserResponse.User, error) {
	var response UserResponse.User
	var user userModel.User

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), 12)
	if err != nil {
		return response, errors.New("error hashing password")
	}

	user.Name = request.Name
	user.Email = request.Email
	user.Password = string(hashedPassword)

	newUser := userServices.userRepo.Create(user)

	if newUser.ID == 0 {
		return response, errors.New("error on creating the user")
	}

	return UserResponse.ToUser(newUser), nil
}
