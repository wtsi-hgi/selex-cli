/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"selex-cli/batch"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var cycle string

// processAsKsCmd represents the processAsKs command
var processAsKsCmd = &cobra.Command{
	Use:    "processAsKs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := batch.UnmarshalBInfo([]byte(row))
		if err != nil {
			return err
		}

		err = parseArgs()
		if err != nil {
			return err
		}

		fmt.Println("Processing", info)
		err = info.SetCycle(cycle)
		if err != nil {
			return err
		}

		_, err = spacek40.KmerSpace(info)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAsKsCmd)
	processAsKsCmd.Flags().StringVar(&row, "row", "", "")
	err := processAsKsCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processAsKsCmd.Flags().StringVar(&outputMode, "outputMode", "dir", "If 0 : dir mode, If 1 : php mode")
	processAsKsCmd.Flags().StringVar(&outputDir, "outputDir", "", "")

	processAsKsCmd.Flags().IntVar(&cutoff, "cutoff", 200, "")
	processAsKsCmd.Flags().StringVar(&cycle, "cycle", "", "")
}
