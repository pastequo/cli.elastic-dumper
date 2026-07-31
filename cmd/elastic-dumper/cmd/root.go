package cmd

import (
	"os"

	"github.com/pastequo/cli.elastic-dumper/internal/config"
	"github.com/spf13/cobra"
)

var (
	cfgFile string

	index  string
	file   string
	output string

	conf config.Config
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "elastic-dumper",
	Short: "Import/Export elastic data behind a proxy",
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file")
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
