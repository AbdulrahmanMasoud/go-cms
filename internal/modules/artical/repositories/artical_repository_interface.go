package repositories

import ArticleModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"

type ArticalRepositoryInterface interface {
	List(limit int) []ArticleModel.Artical
	FindById(id int) ArticleModel.Artical
}
