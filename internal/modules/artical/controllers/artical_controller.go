package controllers

import (
	"net/http"
	"strconv"

	ArticalService "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/services"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/html"
	"github.com/gin-gonic/gin"
)

type Controller struct {
	articalService ArticalService.ArticalServiceInterface
}

func New() *Controller {
	return &Controller{
		articalService: ArticalService.New(),
	}
}

func (c *Controller) Show(context *gin.Context) {
	id, err := strconv.Atoi(context.Param("id"))
	if err != nil {
		html.Render(context, http.StatusBadRequest, "templates/errors/html/500", gin.H{
			"title":   "Internal Server Error",
			"message": "An error occurred while processing your request",
		})
		return
	}

	artical, err := c.articalService.FindById(id)
	if err != nil {
		html.Render(context, http.StatusNotFound, "templates/errors/html/404", gin.H{
			"title":   "Not Found",
			"message": "The article you are looking for does not exist",
		})
		return
	}
	html.Render(context, http.StatusOK, "modules/artical/html/show", gin.H{
		"artical": artical,
		"title":   "Article",
	})
}
