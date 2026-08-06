package cmd

import (
	"portalnews/internal/app"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "start",
	Long:  "start",
	Run: func(cmd *cobra.Command, args []string) {
		app.RunServer()
	},
}

func init() {
	// startCmd.Flags().StringP("config", "c", "", "config file (default is .env)")

	rootCmd.AddCommand(startCmd)

}
