package cmd

import (
	"selex-cli/batch"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var passRow string
var passId string
var passSeed string

// processAutoSeedStepCmd represents the processAutoSeedStep command
var processAutoSeedStepCmd = &cobra.Command{
	Use:    "processAutoSeedStep",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		spacek40.Verbose = true
		val, err := checkEnvVar("SELEX_SEQ_DIR")
		if err = checkDirExists(val); err != nil {
			return err
		}
		batch.SequencesDir = val

		tmpDir, err := checkEnvVar("SELEX_AUTOSEED_TMP_DIR")
		if err != nil {
			return err
		}
		spacek40.RootDir = tmpDir

		info, err := initSubCommand(passRow)
		if err != nil {
			return err
		}

		err = info.SetSeed(passSeed)
		if err != nil {
			return err
		}

		err = spacek40.AutoSeedStep(info, passId)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoSeedStepCmd)

	processAutoSeedStepCmd.Flags().StringVar(&passRow, "row", "", "")
	processAutoSeedStepCmd.Flags().StringVar(&passId, "id", "", "")
	processAutoSeedStepCmd.Flags().StringVar(&passSeed, "seed", "", "")
}
