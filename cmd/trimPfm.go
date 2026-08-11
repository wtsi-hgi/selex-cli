/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pfmPath string
var shortPfmPath string
var seed string

// trimPfmCmd represents the trimPfm command
var trimPfmCmd = &cobra.Command{
	Use:    "trimPfm",
	Short:  "",
	Long:   ``,
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := spacek40.TrimPfm(pfmPath, shortPfmPath, seed)
		return err
	},
}

func init() {
	rootCmd.AddCommand(trimPfmCmd)
	trimPfmCmd.Flags().StringVar(&pfmPath, "pfm-path", "", "")
	trimPfmCmd.Flags().StringVar(&shortPfmPath, "short-pfm-path", "", "")
	trimPfmCmd.Flags().StringVar(&seed, "seed", "", "")
}
