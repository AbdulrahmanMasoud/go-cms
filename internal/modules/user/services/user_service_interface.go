package services

import (
	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/requests"
	UserResponse "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/responses"
)

type UserServiceInterface interface {
	Create(request requests.RegisterRequest) (UserResponse.User, error)
}
