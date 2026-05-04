package repositories

import usereModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/models"

type UserRepositoryInterface interface {
	Create(user usereModel.User) usereModel.User
}
