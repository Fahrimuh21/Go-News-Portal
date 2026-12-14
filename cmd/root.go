package cmd

//ini akan menjadi sebagai eksekusi utama dari aplikasi ini,
//karena di dalam file ini terdapat fungsi main yang akan dijalankan pertama kali ketika aplikasi dijalankan.

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string
var rootCmd = &cobra.Command{
	Use:   "core-api",
	Short: "this api for news portal",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Run(startCmd, nil)
	},
}

// ini untuk menjalankan fungsi Execute ketika aplikasi dijalankan, yang akan digunakan untuk menjalankan command dari aplikasi ini.
func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

// ini untuk menjalankan fungsi initConfig ketika aplikasi dijalankan, yang akan digunakan untuk mengambil data configurasi dari aplikasi ini.
func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .env)")
	// rootCmd.AddCommand(startCmd)
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle") //ini untuk menambahkan flag toggle, yang akan digunakan untuk menampilkan pesan help ketika aplikasi dijalankan.
}

// ini untuk nge load config file dari env file, yang akan digunakan untuk mengambil data configurasi dari aplikasi ini.
func initConfig() {
	if cfgFile != "" {
		// menggunakan config file dari flag command line
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigFile(`.env`)
	}

	viper.AutomaticEnv() //membaca value dari env file, yang akan digunakan untuk mengambil data configurasi dari aplikasi ini.

	if err := viper.ReadInConfig(); err != nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
