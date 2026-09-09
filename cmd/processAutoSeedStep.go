/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// processAutoSeedStepCmd represents the processAutoSeedStep command
var processAutoSeedStepCmd = &cobra.Command{
	Use:   "processAutoSeedStep",
	Short: "",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoSeedStepCmd)
}
