/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"selex-cli/batch"
	"selex-cli/spacek40"
	"selex-cli/wr"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var batchPath string
var batchName string
var logoCutoff int
var rootDir string
var outputMode string
var overwrite bool

// batchCmd represents the logo command
var batchCmd = &cobra.Command{
	Use:   "batch",
	Short: "Do the analysis for a determined batch file",
	Long: `The batch command will generate the logo files of a given batch file. The following env variables and wr are needed:

SELEX_PHP_ROOT: Directory matching the php data folder
SELEX_SEQ_DIR: Directory matching the sequence directory
SELEX_BATCH_DIR: Directory matching the batch directory
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(outputMode, rootDir)
		if err != nil {
			return err
		}

		val, err := checkEnvVar("SELEX_BATCH_DIR")
		if err != nil {
			return err
		}
		if err = checkDirExists(val); err != nil {
			return err
		}
		batchPath = val

		dir, err := spacek40.CreateTmpDir()
		if err != nil {
			return err
		}

		err = os.Setenv("SELEX_TMP_DIR_ROOT", dir)
		if err != nil {
			return err
		}

		fmt.Println("Reading batch file...")
		parser, err := batch.New(batchPath)
		if err != nil {
			return err
		}

		batch, err := parser.Parse(batchName)
		if err != nil {
			return err
		}

		cmds := []string{}

		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}

			i, err := info.Marshal()
			if err != nil {
				return err
			}

			cmd := []string{
				"selex-cli",
				"processWell",
				"--row",
				"'" + string(i) + "'",
				"--outputMode",
				outputMode,
				"--outputDir",
				rootDir,
				"--cutoff",
				strconv.Itoa(logoCutoff),
				"--id",
				batchName,
			}
			if overwrite {
				cmd = append(cmd, "--overwrite")
			}

			cmds = append(cmds, strings.Join(cmd, " "))
		}

		wrClient, err := wr.New(time.Hour * 24 * 5)
		if err != nil {
			return err
		}

		fmt.Println("Processing", len(cmds), "batch file rows...")

		wrClient.SetJobRerun(overwrite)

		err = wrClient.Execute(
			[]string{"selex-cli processCleanup --tmpDir " + dir},
			"3-selex-cli-processCleanUp-"+batchName,
			[]string{
				"1-selex-cli-processWell-" + batchName,
				"2-selex-cli-kemerSpace-" + batchName,
				"2-selex-cli-autoseed-" + batchName,
			},
		)

		err = wrClient.ExecuteAndWait(cmds, "1-selex-cli-processWell-"+batchName, nil)
		if err != nil {
			return err
		}

		fmt.Println("All batch file logos+dinucs have finished being computed...")
		fmt.Println("AutoSeed and KmerSpace results will populate over time as they complete...")

		return nil
	},
}

func checkEnvVar(env string) (string, error) {
	if val, ok := os.LookupEnv(env); ok {
		return val, nil
	} else {
		return "", errors.New(env + " environment variable not set")
	}
}

func checkDirExists(dir string) error {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return err
	}
	return nil
}

func parseArgs(dirMode, outputDir string) error {
	val, err := checkEnvVar("SELEX_SEQ_DIR")
	if err = checkDirExists(val); err != nil {
		return err
	}
	batch.SequencesDir = val

	fmt.Println("Setting output mode to:", outputMode)

	switch dirMode {
	case "dir":
		spacek40.SetOutputDirectoryMode(outputDir)
	case "php":
		val, err := checkEnvVar("SELEX_PHP_ROOT")
		if err != nil {
			return err
		}
		outputDir = val
		spacek40.SetOutputPhpMode(outputDir)
	default:
		return errors.New("Invalid output mode")
	}

	return nil
}

func init() {
	rootCmd.AddCommand(batchCmd)

	batchCmd.Flags().StringVar(&batchName, "name", "", "The name of the batch file to process without the extension")
	err := batchCmd.MarkFlagRequired("name")
	if err != nil {
		panic(err)
	}

	batchCmd.Flags().StringVar(&outputMode, "outputMode", "php", "[ php | dir ] dir outputs to a given directory instead of the php integration")
	batchCmd.Flags().StringVar(&rootDir, "dest-dir", "", "Optional: The directory to place the files in")

	batchCmd.Flags().BoolVar(&overwrite, "overwrite", false, "Overwrite destination files")
	batchCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "Optional: The cutoff to use when generating the files")

}
