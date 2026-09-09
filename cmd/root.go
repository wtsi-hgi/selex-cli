package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "selex-cli",
	Short:   "CLI utility to run the selex analysis through spacek40 and wr",
	Long:    `CLI utility to run the selex analysis through spacek40 and wr`,
	Version: "1.1.0",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
