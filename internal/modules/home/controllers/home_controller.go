package controllers

import (
	"net/http"

	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/services"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	articalService services.ArticalServiceInterface
}

func New() *Controller {
	return &Controller{
		articalService: services.New(),
	}
}

func (c *Controller) Index(context *gin.Context) {
	featuredArticles := c.articalService.GetFeaturedArticles()
	storiesArticles := c.articalService.GetStoriesArticles()

	context.JSON(http.StatusOK, gin.H{
		"status":           "success",
		"message":          "Articles fetched successfully",
		"featuredArticles": featuredArticles,
		"storiesArticles":  storiesArticles,
	})
}
