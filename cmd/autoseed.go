package cmd

import (
	"fmt"
	"selex-cli/batch"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var eLBatchName string

// autoSeedCmd represents the editLine command
var autoSeedCmd = &cobra.Command{
	Use:   "autoseed",
	Short: "",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := parseArgs(outputMode, rootDir)
		if err != nil {
			return err
		}

		batchPath, err := checkEnvVar("SELEX_BATCH_DIR")
		if err != nil {
			return err
		}
		if err = checkDirExists(batchPath); err != nil {
			return err
		}

		fmt.Println("Reading batch file...")
		parser, err := batch.New(batchPath)
		if err != nil {
			return err
		}

		batch, err := parser.Parse(eLBatchName)
		if err != nil {
			return err
		}

		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}
			fmt.Println(info)
			seed, err := spacek40.AutoSeedGeneration(info, 10, 10, 1)
			if err != nil {
				return err
			}
			fmt.Println(seed)
			err = info.SetSeed(seed[0])
			if err != nil {
				return err
			}
		}

		fmt.Println(batch)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(autoSeedCmd)
	autoSeedCmd.Flags().StringVar(&eLBatchName, "name", "", "The name of the batch file to process without the extension")
}
