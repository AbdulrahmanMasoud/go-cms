package view

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func WithGlobalData(data gin.H) gin.H {
	data["app_name"] = viper.Get("app.name")

	return data
}
