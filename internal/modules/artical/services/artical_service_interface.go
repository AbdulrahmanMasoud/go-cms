package services

import ArticleModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"

type ArticalServiceInterface interface {
	GetFeaturedArticles() []ArticleModel.Artical
	GetStoriesArticles() []ArticleModel.Artical
}
