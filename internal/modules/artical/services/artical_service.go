package services

import (
	ArticleModel "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/models"
	ArticleRepository "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/repositories"
)

type ArticalService struct {
	articalRepo ArticleRepository.ArticalRepositoryInterface
}

func New() *ArticalService {
	return &ArticalService{
		articalRepo: ArticleRepository.New(),
	}
}

func (s *ArticalService) GetFeaturedArticles() []ArticleModel.Artical {
	return s.articalRepo.List(5)
}

func (s *ArticalService) GetStoriesArticles() []ArticleModel.Artical {
	return s.articalRepo.List(5)
}
