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

// processAsCmd represents the processAs command
var processAsCmd = &cobra.Command{
	Use:    "processAs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("AutoSeed")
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

		err = spacek40.AutoSeed(info)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAsCmd)
	processAsCmd.Flags().StringVar(&row, "row", "", "")
	err := processAsCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processAsCmd.Flags().StringVar(&outputMode, "outputMode", "dir", "If 0 : dir mode, If 1 : php mode")
	processAsCmd.Flags().StringVar(&outputDir, "outputDir", "", "")

	processAsCmd.Flags().IntVar(&cutoff, "cutoff", 200, "")
	processAsCmd.Flags().StringVar(&cycle, "cycle", "", "")

}
