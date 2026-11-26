package cmd

import (
	"selex-cli/batch"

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
		val, err := checkEnvVar("SELEX_SEQ_DIR")
		if err != nil {
			return err
		}

		err = checkDirExists(val)
		if err != nil {
			return err
		}
		batch.SequencesDir = val

		tmpDir, err := checkEnvVar("SELEX_AUTOSEED_TMP_DIR")
		if err != nil {
			return err
		}

		info, sk40Client, err := initSubCommand(passRow, "dir", &tmpDir)
		if err != nil {
			return err
		}

		err = info.SetSeed(passSeed)
		if err != nil {
			return err
		}

		err = sk40Client.AutoSeedStep(info, passId)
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
