package cmd

import (
	"github.com/AbdulrahmanMasoud/go-blog/pkg/bootstarp"
	"github.com/spf13/cobra"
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
	bootstarp.Serve()
}
