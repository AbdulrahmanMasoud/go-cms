package repositories

import (
	ArticleModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/database"
	"gorm.io/gorm"
)

type ArticalRepository struct {
	DB *gorm.DB
}

func New() *ArticalRepository {
	return &ArticalRepository{
		DB: database.Connection(),
	}
}

func (articalRepo *ArticalRepository) List(limit int) []ArticleModel.Artical {
	var articals []ArticleModel.Artical
	articalRepo.DB.Limit(limit).Joins("User").Order("rand()").Find(&articals)

	return articals
}

func (articalRepo *ArticalRepository) FindById(id int) ArticleModel.Artical {
	var artical ArticleModel.Artical

	articalRepo.DB.Joins("User").First(&artical, id)

	return artical
}
