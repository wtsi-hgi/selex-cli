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
var logoCutoff int
var destDir string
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
		_, err := parseArgs(outputMode, &destDir, "")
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
				strconv.Quote(i),
				"--outputMode",
				outputMode,
				"--outputDir",
				strconv.Quote(destDir),
				"--cutoff",
				strconv.Itoa(logoCutoff),
				"--id",
				strconv.Quote(batchName),
			}
			if overwrite {
				cmd = append(cmd, "--overwrite")
			}

			cmds = append(cmds, strings.Join(cmd, " "))
		}

		wrClient, err := wr.New(time.Hour*24*5, destDir)
		if err != nil {
			return err
		}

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
	batchCmd.Flags().StringVar(&destDir, "dest-dir", "", "Optional: The directory to place the files in")

	batchCmd.Flags().BoolVar(&overwrite, "overwrite", false, "Overwrite destination files")
	batchCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "Optional: The cutoff to use when generating the files")

}
