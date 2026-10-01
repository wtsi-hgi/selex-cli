package cmd

import (
	"log"
	"selex-cli/batch"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"
	"selex-cli/wr"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var pwRow string
var pwOutputDir string
var pwCutoff int
var pwOutputMode string
var pwOverwrite bool
var pwId string

// processWellCmd represents the processWell command
var processWellCmd = &cobra.Command{
	Use:    "processWell",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := parseArgs(pwOutputMode, &pwOutputDir)
		if err != nil {
			return err
		}

		info, err := initSubCommand(pwRow)
		if err != nil {
			return err
		}

		log.Println("Processing", info)

		log.Println("Checking if files exist...")
		err = spacek40.VerifyBaseInputFiles(info)
		if err != nil {
			return nil
		}

		log.Println("Starting dedup")

		if info.Unique {
			err := seqDeDuper.CreateUniques(info)
			if err != nil {
				return err
			}
		}

		log.Println("Starting Full logos cmd")

		err = spacek40.FullLogosCmd(info, pwCutoff)
		if err != nil {
			return err
		}

		log.Println("Starting PFM")

		err = spacek40.PFM(info)
		if err != nil {
			return err
		}

		log.Println("Starting KmerSpace")
		asCmds, ksCmds, err := generateKsAsCmds(info, pwOutputMode, pwOutputDir, pwId, pwCutoff, pwOverwrite)
		if err != nil {
			return err
		}

		wrClient, err := wr.New(time.Hour*5, pwOutputDir)
		if err != nil {
			return err
		}

		wrClient.SetJobRerun(pwOverwrite)

		err = wrClient.Execute(ksCmds, pwId, selexKmerSpace, nil)
		if err != nil {
			return err
		}

		err = wrClient.Execute(asCmds, pwId, selexAutoSeedFork, nil)
		if err != nil {
			return err
		}

		return nil
	},
}

func generateKsAsCmds(info *batch.BInfo, oMode, oDir, id string, cutoff int, overwrite bool) (asCmds, ksCmds []string, err error) {
	for _, cyc := range info.CycleIterations() {
		i, err := info.Marshal()
		if err != nil {
			return nil, nil, err
		}

		c1 := []string{
			"selex-cli",
			"processKs",
			"--row",
			strconv.Quote(i),
			"--outputMode",
			oMode,
			"--outputDir",
			strconv.Quote(oDir),
			"--cutoff",
			strconv.Itoa(cutoff),
			"--cycle",
			cyc,
		}
		c2 := []string{
			"selex-cli",
			"processAutoSeed",
			"--row",
			strconv.Quote(i),
			"--outputMode",
			oMode,
			"--outputDir",
			strconv.Quote(oDir),
			"--cutoff",
			strconv.Itoa(cutoff),
			"--cycle",
			cyc,
			"--id",
			id,
		}

		if overwrite {
			c1 = append(c1, "--overwrite")
			c2 = append(c2, "--overwrite")
		}

		ksCmds = append(ksCmds, strings.Join(c1, " "))
		asCmds = append(asCmds, strings.Join(c2, " "))
	}

	return
}

func init() {
	rootCmd.AddCommand(processWellCmd)
	processWellCmd.Flags().StringVar(&pwRow, "row", "", "")
	err := processWellCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processWellCmd.Flags().StringVar(&pwOutputMode, "outputMode", "", "")
	processWellCmd.Flags().StringVar(&pwOutputDir, "outputDir", "", "")
	processWellCmd.Flags().IntVar(&pwCutoff, "cutoff", 200, "")
	processWellCmd.Flags().BoolVar(&pwOverwrite, "overwrite", false, "")
	processWellCmd.Flags().StringVar(&pwId, "id", "", "")
}
