package cmd

import (
	"net/http"

	"github.com/AbdulrahmanMasoud/go-blog/pkg/config"
	"github.com/AbdulrahmanMasoud/go-blog/pkg/routing"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	rootCmd.AddCommand(serveCmd)
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Serve the application",
	Long:  `Serve the application`,
	Run: func(cmd *cobra.Command, args []string) {
		serve()
	},
}

func serve() {
	config.Set()

	routing.Init()
	router := routing.GetRouter()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": viper.Get("app.name"),
		})
	})

	routing.Serve()
}
