package cmd

import (
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pasjOutputMode string
var pasjOutputDir string
var pasjRow string

// processAutoSeedJoinCmd represents the processAutoSeedJoin command
var processAutoSeedJoinCmd = &cobra.Command{
	Use:    "processAutoSeedJoin",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(pasjOutputMode, &pasjOutputDir)
		if err != nil {
			return err
		}

		info, err := initSubCommand(pasjRow)
		if err != nil {
			return err
		}

		val, err := checkEnvVar("SELEX_AUTOSEED_TMP_DIR")
		if err != nil {
			return err
		}

		err = spacek40.AutoSeedJoin(info, val)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoSeedJoinCmd)

	processAutoSeedJoinCmd.Flags().StringVar(&pasjOutputMode, "outputMode", "", "Output mode")
	processAutoSeedJoinCmd.Flags().StringVar(&pasjOutputDir, "outputDir", "", "Output directory")
	processAutoSeedJoinCmd.Flags().StringVar(&pasjRow, "row", "", "")
}
