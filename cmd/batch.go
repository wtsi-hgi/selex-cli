package cmd

import (
	"log"
	"selex-cli/batch"
	"selex-cli/wr"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var batchName string
var outputDir string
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
		_, err := parseArgs(outputMode, &outputDir, "")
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

		log.Println("Reading batch file...")
		parser, err := batch.New(batchPath)
		if err != nil {
			return err
		}

		batchFile, err := parser.Parse(batchName)
		if err != nil {
			return err
		}
		defer batchFile.Close()

		cmds := []string{}

		for batchFile.Rows() {
			if batchFile.Err != nil {
				return err
			}
			info, err := batchFile.Info()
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
				strconv.Quote(i),
				"--outputMode",
				outputMode,
				"--outputDir",
				strconv.Quote(outputDir),
				"--cutoff",
				"200",
				"--id",
				strconv.Quote(batchName),
			}
			if overwrite {
				cmd = append(cmd, "--overwrite")
			}

			cmds = append(cmds, strings.Join(cmd, " "))
		}

		wrClient, err := wr.New(time.Hour*24*5, outputDir)
		if err != nil {
			return err
		}
		defer wrClient.Close()

		log.Println("Processing", len(cmds), "batch file rows...")

		wrClient.SetJobRerun(overwrite)

		err = wrClient.Execute(cmds, batchName, selexWellGroup, nil)
		if err != nil {
			return err
		}

		log.Println("All batch file logos+dinucs have been queued...")
		log.Println("Logos, Dinuc, AutoSeed and KmerSpace results will populate over time as they complete...")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(batchCmd)

	batchCmd.Flags().StringVar(&batchName, "name", "", "The name of the batch file to process without the extension")
	err := batchCmd.MarkFlagRequired("name")
	if err != nil {
		panic(err)
	}

	batchCmd.Flags().StringVar(&outputMode, "outputMode", "php", "[ php | dir ] dir outputs to a given directory instead of the php integration")
	batchCmd.Flags().StringVar(&outputDir, "outputDir", "", "Optional: The directory to place the files in")

	batchCmd.Flags().BoolVar(&overwrite, "overwrite", false, "Overwrite destination files")
}
