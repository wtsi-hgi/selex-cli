package cmd

import (
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pagRow string
var pagOutputMode string
var pagOutputDir string

// processAutoGenCmd represents the processAutoGen command
var processAutoGenCmd = &cobra.Command{
	Use:    "processAutoGen",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(pagOutputMode, &pagOutputDir)
		if err != nil {
			return err
		}

		info, err := initSubCommand(pagRow)
		if err != nil {
			return err
		}

		pagTmpPath, err := checkEnvVar("SELEX-AUTOGEN-TMP-DIR")
		if err != nil {
			return err
		}

		err = spacek40.AutoSeedGen(info, pagTmpPath)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoGenCmd)
	processAutoGenCmd.Flags().StringVar(&pagRow, "row", "", "")
	err := processAutoGenCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processAutoGenCmd.Flags().StringVar(&pagOutputMode, "outputMode", "", "")
	processAutoGenCmd.Flags().StringVar(&pagOutputDir, "outputDir", "", "")

}
