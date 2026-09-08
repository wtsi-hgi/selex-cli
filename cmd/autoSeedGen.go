package cmd

import (
	"fmt"
	"selex-cli/batch"
	"selex-cli/wr"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var asBatchName string
var asOutputMode string
var asDestDir string
var asOverwrite bool
var asOverwriteBatch bool

// autoSeedCmd represents the editLine command
var autoSeedCmd = &cobra.Command{
	Use:   "auto-seed-gen",
	Short: "",
	Long:  ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(asOutputMode, &asDestDir)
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

		batch, err := parser.Parse(asBatchName)
		if err != nil {
			return err
		}

		var cmds []string

		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}
			fmt.Println(info)

			i, err := info.Marshal()
			if err != nil {
				return err
			}

			c := []string{
				"selex-cli",
				"processAutoGen",
				"--row",
				"'" + string(i) + "'",
				"--outputMode",
				asOutputMode,
				"--outputDir",
				asDestDir,
			}

			cmds = append(cmds, strings.Join(c, " "))
		}

		wrClient, err := wr.New(time.Hour*5, asDestDir)
		if err != nil {
			return err
		}

		wrClient.SetJobRerun(asOverwrite)

		err = wrClient.Execute(cmds, asBatchName, "1-selex-cli-AutoGen", nil)
		if err != nil {
			return err
		}

		joinCmd := []string{
			"selex-cli",
			"processAGJoin",
			"--name",
			asBatchName,
			"--outputMode",
			asOutputMode,
			"--outputDir",
			asDestDir,
		}

		if asOverwriteBatch {
			joinCmd = append(joinCmd, "--batch-overwrite")
		}

		err = wrClient.Execute([]string{strings.Join(joinCmd, " ")}, asBatchName, "2-selex-cli-AutoGenJoin", []string{"1-selex-cli-AutoGen-" + asBatchName})

		bCmd := []string{
			"selex-cli",
			"batch",
			"--outputMode",
			asOutputMode,
			"--dest-dir",
			asDestDir,
		}

		if asOverwriteBatch {
			bCmd = append(bCmd, "--name")
			bCmd = append(bCmd, asBatchName)
		} else {
			bCmd = append(bCmd, "--name")
			bCmd = append(bCmd, asBatchName+"-autogen")
		}

		if asOverwrite {
			bCmd = append(bCmd, "--overwrite")
		}

		err = wrClient.Execute([]string{strings.Join(bCmd, " ")}, asBatchName, "3-selex-cli-AutoGenBatch", []string{"2-selex-cli-AutoGenJoin-" + asBatchName})
		if err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(autoSeedCmd)
	autoSeedCmd.Flags().StringVar(&asBatchName, "name", "", "The name of the batch file to process without the extension")

	autoSeedCmd.Flags().BoolVar(&asOverwrite, "overwrite", false, "Whether the plots and graphs should be overwritten")
	autoSeedCmd.Flags().StringVar(&asOutputMode, "outputMode", "php", "")
	autoSeedCmd.Flags().StringVar(&asDestDir, "outputDir", "", "")
	autoSeedCmd.Flags().BoolVar(&asOverwriteBatch, "batch-overwrite", false, "Weather the batch file should be overwritten")
}
