package cmd

import (
	"log"
	"os"
	"selex-cli/batch"
	"selex-cli/wr"
	"strconv"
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
	Use:   "autoseedgen",
	Short: "Chooses the first seed returned by autoseed and then runs the batch command on the resulting batch file",
	Long: `This command will perform an autoseed command on every row of a given batch file. 
It will then create a new batch file or overwrite the existing one to run the pipeline over this resulting batch file`,
	RunE: func(cmd *cobra.Command, args []string) error {
		sk40Client, err := parseArgs(asOutputMode, &asDestDir, "")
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

		batchFile, err := parser.Parse(asBatchName)
		if err != nil {
			return err
		}
		defer batchFile.Close()

		tmpDir, err := sk40Client.CreateTmpDir()
		if err != nil {
			return err
		}

		err = os.Setenv("SELEX_AUTOGEN_DIR", tmpDir)
		if err != nil {
			return err
		}

		var cmds []string

		for batchFile.Rows() {
			info, err := batchFile.Info()
			if err != nil {
				return err
			}

			i, err := info.Marshal()
			if err != nil {
				return err
			}

			c := []string{
				"selex-cli",
				"processAutoGenStep",
				"--row",
				strconv.Quote(i),
				"--outputMode",
				asOutputMode,
				"--outputDir",
				strconv.Quote(asDestDir),
			}

			cmds = append(cmds, strings.Join(c, " "))
		}

		wrClient, err := wr.New(time.Hour*5, asDestDir)
		if err != nil {
			return err
		}
		defer wrClient.Close()

		wrClient.SetJobRerun(asOverwrite)

		log.Println("Queueing autoSeed commands...")

		err = wrClient.Execute(cmds, asBatchName, selexAutoGenSeedStep, nil)
		if err != nil {
			return err
		}

		joinCmd := []string{
			"selex-cli",
			"processAutoGenJoin",
			"--name",
			strconv.Quote(asBatchName),
			"--outputMode",
			asOutputMode,
			"--outputDir",
			strconv.Quote(asDestDir),
		}
		if asOverwriteBatch {
			joinCmd = append(joinCmd, "--batch-overwrite")
		}

		cmds = []string{strings.Join(joinCmd, " ")}

		err = wrClient.Execute(cmds, asBatchName, selexAutoGenSeedJoin, []string{
			depGroup(selexAutoGenSeedStep, asBatchName),
		})
		if err != nil {
			return err
		}

		bCmd := []string{
			"selex-cli",
			"batch",
			"--outputMode",
			asOutputMode,
			"--outputDir",
			strconv.Quote(asDestDir),
		}

		bCmd = append(bCmd, "--name")
		var bName string
		if asOverwriteBatch {
			bName = asBatchName
		} else {
			bName = asBatchName + "-autogen"
		}
		bCmd = append(bCmd, bName)
		if asOverwrite {
			bCmd = append(bCmd, "--overwrite")
		}

		log.Println("Queueing batch process for batch file:", bName)

		cmds = []string{strings.Join(bCmd, " ")}

		err = wrClient.Execute(cmds, bName, selexAutoGenSeedBatch, []string{depGroup(selexAutoGenSeedJoin, asBatchName)})
		if err != nil {
			return err
		}

		log.Println("All commands have been queued...")
		log.Println("Results will begin to pop in as commands complete...")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(autoSeedCmd)
	autoSeedCmd.Flags().StringVar(&asBatchName, "name", "", "The name of the batch file to process without the extension")
	if err := autoSeedCmd.MarkFlagRequired("name"); err != nil {
		log.Fatal(err)
	}

	autoSeedCmd.Flags().BoolVar(&asOverwrite, "overwrite", false, "Whether the plots and graphs should be overwritten")
	autoSeedCmd.Flags().StringVar(&asOutputMode, "outputMode", "php", "[ php | dir ] Weather to output to a directory or to integrate with the php server")
	autoSeedCmd.Flags().StringVar(&asDestDir, "outputDir", "", "Used when in output mode directory as the destination folder")
	autoSeedCmd.Flags().BoolVar(&asOverwriteBatch, "batch-overwrite", false, "Weather the batch file should be overwritten")

}
