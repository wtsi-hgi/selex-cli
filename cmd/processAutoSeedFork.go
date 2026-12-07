package cmd

import (
	"log"
	"os"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"
	"selex-cli/wr"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var pasRow string
var pasOutputMode string
var pasOutputDir string
var pasCutoff int
var pasCycle string
var pasOverwrite bool
var pasId string

// processAsCmd represents the processAs command
var processAsCmd = &cobra.Command{
	Use:    "processAutoSeed",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, sk40Client, err := initSubCommand(pasRow, pasOutputMode, &pasOutputDir)
		if err != nil {
			return err
		}

		log.Println("Processing", info)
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

		seeds, err := sk40Client.AutoSeedGenFork(info, pasOverwrite)
		if err != nil {
			return err
		}

		if len(seeds) == 0 {
			log.Println("No seeds found")
			return nil
		}

		tmpDir, err := sk40Client.CreateTmpDir()
		if err != nil {
			return err
		}
		err = os.Setenv("SELEX_AUTOSEED_TMP_DIR", tmpDir)
		if err != nil {
			return err
		}

		i, err := info.Marshal()
		if err != nil {
			return err
		}

		var asCmds []string
		for id, seed := range seeds {

			c := []string{
				"selex-cli",
				"processAutoSeedStep",
				"--seed",
				seed,
				"--row",
				strconv.Quote(i),
				"--id",
				strconv.Itoa(id),
			}

			asCmds = append(asCmds, strings.Join(c, " "))
		}

		wrClient, err := wr.New(time.Hour*5, pasOutputDir)
		if err != nil {
			return err
		}
		defer wrClient.Close()

		wrClient.SetJobRerun(pasOverwrite)

		jId := pasId + " " + info.String()
		err = wrClient.Execute(asCmds, jId, selexAutoSeedStep, nil)
		if err != nil {
			return err
		}

		c := []string{
			"selex-cli",
			"processAutoSeedJoin",
			"--outputMode",
			pasOutputMode,
			"--outputDir",
			strconv.Quote(pasOutputDir),
			pasOutputDir,
			"--row",
			strconv.Quote(i),
		}

		cmds := []string{
			strings.Join(c, " "),
		}

		err = wrClient.Execute(cmds, jId, selexAutoSeedJoin, []string{
			depGroup(selexAutoSeedStep, jId),
		})
		if err != nil {
			return err
		}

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
	processAsCmd.Flags().BoolVar(&pasOverwrite, "overwrite", false, "")
	processAsCmd.Flags().StringVar(&pasId, "id", "", "")
}
