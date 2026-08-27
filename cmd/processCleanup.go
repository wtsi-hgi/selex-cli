/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pclTempDir string

// processCleanupCmd represents the processCleanup command
var processCleanupCmd = &cobra.Command{
	Use:    "processCleanup",
	Short:  "",
	Long:   ``,
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if pclTempDir == "" {
			return fmt.Errorf("tmpDir can not be empty")
		}
		err := spacek40.DeleteTempDir(pclTempDir)
		return err
	},
}

func init() {
	rootCmd.AddCommand(processCleanupCmd)

	processCleanupCmd.Flags().StringVar(&pclTempDir, "tmpDir", "", "")
}
