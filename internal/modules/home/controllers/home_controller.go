package controllers

import (
	"net/http"

	"github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/services"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/html"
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
	featured := c.articalService.GetFeaturedArticles()
	stories := c.articalService.GetStoriesArticles()

	html.Render(context, http.StatusOK, "modules/home/html/home", gin.H{
		"featured": featured,
		"stories":  stories,
		"title":    "Home",
	})
}
