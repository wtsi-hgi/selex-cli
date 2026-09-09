package cmd

import (
	"fmt"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pasRow string
var pasOutputMode string
var pasOutputDir string
var pasCutoff int
var pasCycle string
var pasOverwrite bool

// processAsCmd represents the processAs command
var processAsCmd = &cobra.Command{
	Use:    "processAutoSeed",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(pasOutputMode, &pasOutputDir)
		if err != nil {
			return err
		}

		info, err := initSubCommand(pasRow)
		if err != nil {
			return err
		}

		fmt.Println("Processing", info)
		err = info.SetCycle(pasCycle)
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

		err = spacek40.AutoSeed(info, pasOverwrite)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAsCmd)
	processAsCmd.Flags().StringVar(&pasRow, "row", "", "")
	err := processAsCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processAsCmd.Flags().StringVar(&pasOutputMode, "outputMode", "", "If 0 : dir mode, If 1 : php mode")
	processAsCmd.Flags().StringVar(&pasOutputDir, "outputDir", "", "")
	processAsCmd.Flags().IntVar(&pasCutoff, "cutoff", 200, "")
	processAsCmd.Flags().StringVar(&pasCycle, "cycle", "", "")
	processAsCmd.Flags().BoolVar(&pasOverwrite, "overwrite", false, "")
}
