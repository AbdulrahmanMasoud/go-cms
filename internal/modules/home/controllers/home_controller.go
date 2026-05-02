package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
}

func New() *Controller {
	return &Controller{}
}

func (c *Controller) Index(context *gin.Context) {
	context.HTML(http.StatusOK, "modules/home/html/home", gin.H{
		"title": "Home",
	})
}
