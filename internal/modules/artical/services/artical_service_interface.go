package services

import "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/responses"

type ArticalServiceInterface interface {
	GetFeaturedArticles() responses.Articals
	GetStoriesArticles() responses.Articals
	FindById(id int) (responses.Artical, error)
}
