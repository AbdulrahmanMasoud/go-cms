package controllers

import (
	"net/http"

	ArticleRepository "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/repositories"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	articalRepo ArticleRepository.ArticalRepositoryInterface
}

func New() *Controller {
	return &Controller{
		articalRepo: ArticleRepository.New(),
	}
}

func (c *Controller) Index(context *gin.Context) {
	articals := c.articalRepo.List(10)
	context.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Articles fetched successfully",
		"data":    articals,
	})
}
