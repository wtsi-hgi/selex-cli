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
		info, sk40Client, err := initSubCommand(pwRow, pwOutputMode, &pwOutputDir)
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

		sk40Output, err := sk40Client.FullLogosCmd(info, pwCutoff)
		if err != nil {
			return err
		}

		log.Println("Generate KemerSpace and Autoseed commands")
		asCmds, ksCmds, pfmCmd, err := generateChildCmds(info, sk40Output, pwOutputMode, pwOutputDir, pwId, pwCutoff, pwOverwrite)
		if err != nil {
			return err
		}

		wrClient, err := wr.New(time.Hour*5, pwOutputDir)
		if err != nil {
			return err
		}
		defer wrClient.Close()
		wrClient.SetJobRerun(pwOverwrite)

		err = wrClient.Execute(pfmCmd, pwId, selexPfmPlots, nil)
		if err != nil {
			return err
		}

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

func generateChildCmds(info *batch.BInfo, sk40Output, oMode, oDir, id string, cutoff int, overwrite bool) (asCmds, ksCmds, pfmCmd []string, err error) {
	i, err := info.Marshal()
	if err != nil {
		return nil, nil, nil, err
	}
	for _, cyc := range info.CycleIterations() {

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
			strconv.Quote(id),
		}

		if overwrite {
			c1 = append(c1, "--overwrite")
			c2 = append(c2, "--overwrite")
		}

		ksCmds = append(ksCmds, strings.Join(c1, " "))
		asCmds = append(asCmds, strings.Join(c2, " "))
	}

	pfmCmd = []string{strings.Join([]string{
		"selex-cli",
		"processPFM",
		"--row",
		strconv.Quote(i),
		"--outputMode",
		oMode,
		"--outputDir",
		strconv.Quote(oDir),
		"--sk40Out",
		strconv.Quote(sk40Output),
	}, " ")}

	return
}

func init() {
	rootCmd.AddCommand(processWellCmd)
	processWellCmd.Flags().StringVar(&pwRow, "row", "", "")
	err := processWellCmd.MarkFlagRequired("row")
	if err != nil {
		log.Fatal(err)
	}

	processWellCmd.Flags().StringVar(&pwOutputMode, "outputMode", "", "")
	processWellCmd.Flags().StringVar(&pwOutputDir, "outputDir", "", "")
	processWellCmd.Flags().IntVar(&pwCutoff, "cutoff", 200, "")
	processWellCmd.Flags().BoolVar(&pwOverwrite, "overwrite", false, "")
	processWellCmd.Flags().StringVar(&pwId, "id", "", "")
}
