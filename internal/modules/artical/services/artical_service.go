package services

import (
	ArticleRepository "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/repositories"
	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/responses"
)

type ArticalService struct {
	articalRepo ArticleRepository.ArticalRepositoryInterface
}

func New() *ArticalService {
	return &ArticalService{
		articalRepo: ArticleRepository.New(),
	}
}

func (s *ArticalService) GetFeaturedArticles() responses.Articals {
	articals := s.articalRepo.List(5)

	return responses.ToArticals(articals)
}

func (s *ArticalService) GetStoriesArticles() responses.Articals {
	articals := s.articalRepo.List(5)

	return responses.ToArticals(articals)
}
