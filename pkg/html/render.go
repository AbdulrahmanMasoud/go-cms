package html

import (
	"github.com/AbdulrahmanMasoud/go-blog/internal/providers/view"
	"github.com/gin-gonic/gin"
)

func Render(c *gin.Context, status int, name string, data gin.H) {
	view.WithGlobalData(data)
	c.HTML(status, name, data)
}
