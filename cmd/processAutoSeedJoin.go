/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// processAutoSeedJoinCmd represents the processAutoSeedJoin command
var processAutoSeedJoinCmd = &cobra.Command{
	Use:   "processAutoSeedJoin",
	Short: "",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoSeedJoinCmd)
}
