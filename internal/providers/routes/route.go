package routes

import (
	articalRoutes "github.com/AbdulrahmanMasoud/go-blog/internal/modules/artical/routes"
	homeRoutes "github.com/AbdulrahmanMasoud/go-blog/internal/modules/home/routes"
	userRoutes "github.com/AbdulrahmanMasoud/go-blog/internal/modules/user/routes"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	homeRoutes.Routes(router)
	articalRoutes.Routes(router)
	userRoutes.Routes(router)
}
