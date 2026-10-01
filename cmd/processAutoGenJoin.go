package cmd

import (
	"log"
	"os"
	"selex-cli/batch"
	"selex-cli/wr"
	"time"

	"github.com/spf13/cobra"
)

var pajBatchName string
var pajDestDir string
var pajOutputMode string
var pajBatchOverwrite bool

// processAGJoinCmd represents the processAGJoin command
var processAGJoinCmd = &cobra.Command{
	Use:    "processAGJoin",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		tDir, err := os.Getwd()
		if err != nil {
			return err
		}
		sk40Client, err := parseArgs(pajOutputMode, &pajDestDir, tDir)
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

		batch, err := parser.Parse(pajBatchName)
		if err != nil {
			return err
		}

		wrClient, err := wr.New(time.Hour*5, pajDestDir)
		if err != nil {
			return err
		}

		outputs, err := wrClient.GetGroupStdout(pajBatchName, selexAutoGenSeedStep)
		if err != nil {
			return err
		}

		err = sk40Client.AutoSeedGenJoin(batch, outputs, batchPath, pajBatchOverwrite)
		if err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAGJoinCmd)

	processAGJoinCmd.Flags().StringVar(&pajBatchName, "name", "", "The name of the batch file to process without the extension")
	err := processAGJoinCmd.MarkFlagRequired("name")
	if err != nil {
		panic(err)
	}

	processAGJoinCmd.Flags().StringVar(&pajOutputMode, "outputMode", "php", "[ php | dir ] dir outputs to a given directory instead of the php integration")
	processAGJoinCmd.Flags().StringVar(&pajDestDir, "outputDir", "", "Optional: The directory to place the files in")
	processAGJoinCmd.Flags().BoolVar(&pajBatchOverwrite, "batch-overwrite", false, "Overwrite destination files")

}
