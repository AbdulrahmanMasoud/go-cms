package services

import (
	"errors"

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

func (s *ArticalService) FindById(id int) (responses.Artical, error) {
	var response responses.Artical

	artical := s.articalRepo.FindById(id)
	if artical.ID == 0 {
		return response, errors.New("artical not found")
	}

	return responses.ToArtical(artical), nil
}
