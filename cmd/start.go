package cmd

//ini akan menjadi sebagai eksekusi utama dari aplikasi ini,
//karena di dalam file ini terdapat fungsi main yang akan dijalankan pertama kali ketika aplikasi dijalankan.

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

// function yang akan dijalankan ketika command start dijalankan, yang akan menjalankan fungsi RunServer dari package app.
func init() {
	// startCmd.Flags().StringP("config", "c", "", "config file (default is .env)")

	rootCmd.AddCommand(startCmd) //ini untuk menambahkan command start ke dalam root command, yang akan digunakan untuk menjalankan command start ketika aplikasi dijalankan.

}
