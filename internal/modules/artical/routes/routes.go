package routes

import (
	articalCtrl "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/controllers"
	"github.com/gin-gonic/gin"
)

func Routes(router *gin.Engine) {
	articalController := articalCtrl.New()
	router.GET("/articles/:id", articalController.Show)
}
