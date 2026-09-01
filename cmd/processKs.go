package cmd

import (
	"fmt"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

var pksRow string
var pksOutputMode string
var pksOutputDir string
var pksCutoff int
var pksCycle string

// processKsCmd represents the processAsKs command
var processKsCmd = &cobra.Command{
	Use:    "processKs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(pksOutputMode, pksOutputDir)
		if err != nil {
			return err
		}

		info, err := batch.UnmarshalBInfo([]byte(pksRow))
		if err != nil {
			return err
		}

		dir, err := checkEnvVar("SELEX_TMP_DIR_ROOT")
		if err != nil {
			return err
		}

		tmpDir, err := spacek40.CreateSubTmpDir(filepath.Join(dir, info.Identifier()), "kmerSpace")
		if err != nil {
			return err
		}
		fmt.Println("Created temp dir:", tmpDir)

		fmt.Println("Processing", info)
		err = info.SetCycle(pksCycle)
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

		err = spacek40.DeleteTempDir(tmpDir)
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processKsCmd)
	processKsCmd.Flags().StringVar(&pksRow, "row", "", "")
	err := processKsCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processKsCmd.Flags().StringVar(&pksOutputMode, "outputMode", "", "If 0 : dir mode, If 1 : php mode")
	processKsCmd.Flags().StringVar(&pksOutputDir, "outputDir", "", "")
	processKsCmd.Flags().IntVar(&pksCutoff, "cutoff", 200, "")
	processKsCmd.Flags().StringVar(&pksCycle, "cycle", "", "")
}
