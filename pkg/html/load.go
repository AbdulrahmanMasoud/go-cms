package html

import "github.com/gin-gonic/gin"

func LoadTemplates(r *gin.Engine) {
	r.LoadHTMLGlob("internal/**/**/**/*.tmpl")
}
