package cmd

import (
	"github.com/AbdulrahmanMasoud/go-blog/pkg/bootstarp"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(seedCmd)
}

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed the database",
	Long:  `Seed the database`,
	Run: func(cmd *cobra.Command, args []string) {
		seed()
	},
}

func seed() {
	bootstarp.Seed()
}
