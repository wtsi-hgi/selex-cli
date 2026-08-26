/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"selex-cli/batch"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var cycle string

// processKsCmd represents the processAsKs command
var processKsCmd = &cobra.Command{
	Use:    "processKs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs()
		if err != nil {
			return err
		}

		info, err := batch.UnmarshalBInfo([]byte(row))
		if err != nil {
			return err
		}

		fmt.Println("Processing", info)
		err = info.SetCycle(cycle)
		if err != nil {
			return err
		}

		err = spacek40.VerifyBaseInputFiles(info)
		if err != nil {
			return nil
		}

		if info.Unique {
			err := seqDeDuper.CreateUniques(info)
			if err != nil {
				return err
			}
		}

		err = spacek40.KmerSpace(info)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processKsCmd)
	processKsCmd.Flags().StringVar(&row, "row", "", "")
	err := processKsCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processKsCmd.Flags().StringVar(&outputMode, "outputMode", "dir", "If 0 : dir mode, If 1 : php mode")
	processKsCmd.Flags().StringVar(&outputDir, "outputDir", "", "")

	processKsCmd.Flags().IntVar(&cutoff, "cutoff", 200, "")
	processKsCmd.Flags().StringVar(&cycle, "cycle", "", "")
}
