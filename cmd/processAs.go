package cmd

import (
	"fmt"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pasRow string
var pasOutputMode string
var pasOutputDir string
var pasCutoff int
var pasCycle string

// processAsCmd represents the processAs command
var processAsCmd = &cobra.Command{
	Use:    "processAs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("AutoSeed")
		err := parseArgs(pasOutputMode, pasOutputDir)
		if err != nil {
			return err
		}

		info, err := batch.UnmarshalBInfo([]byte(pasRow))
		if err != nil {
			return err
		}

		dir, err := checkEnvVar("SELEX_TMP_DIR_ROOT")
		if err != nil {
			return err
		}

		tmpDir, err := spacek40.CreateSubTmpDir(filepath.Join(dir, info.Identifier()), "AutoSeed")
		if err != nil {
			return err
		}
		fmt.Println("Created temp dir:", tmpDir)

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

		err = spacek40.AutoSeed(info)
		if err != nil {
			return err
		}

		err = spacek40.DeleteTempDir(tmpDir)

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
}
