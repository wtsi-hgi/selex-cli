/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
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
var pwTmpDir string
var pwId string

// processWellCmd represents the processWell command
var processWellCmd = &cobra.Command{
	Use:    "processWell",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := batch.UnmarshalBInfo([]byte(pwRow))
		if err != nil {
			return err
		}

		err = parseArgs(pwOutputMode, pwOutputDir)
		if err != nil {
			return err
		}

		dir, err := spacek40.CreateSubTmpDir(pwTmpDir, info.Identifier())
		if err != nil {
			return err
		}
		fmt.Println("Created temp dir:", dir)

		fmt.Println("Processing", info)

		fmt.Println("Checking if files exist...")
		err = spacek40.VerifyBaseInputFiles(info)
		if err != nil {
			return nil
		}

		fmt.Println("Starting dedup")

		if info.Unique {
			err := seqDeDuper.CreateUniques(info)
			if err != nil {
				return err
			}
		}

		fmt.Println("Starting Full logos cmd")

		err = spacek40.FullLogosCmd(info, pwCutoff)
		if err != nil {
			return err
		}

		fmt.Println("Starting PFM")

		err = spacek40.PFM(info)
		if err != nil {
			return err
		}

		fmt.Println("Starting KmerSpace")

		asCmds := []string{}
		ksCmds := []string{}

		fmt.Println("Cycles to queue: ", info.CycleIterations())
		for _, cyc := range info.CycleIterations() {
			i, err := info.Marshal()
			if err != nil {
				return err
			}

			c1 := []string{
				"selex-cli",
				"processKs",
				"--row",
				"'" + string(i) + "'",
				"--outputMode",
				pwOutputMode,
				"--outputDir",
				pwOutputDir,
				"--cutoff",
				strconv.Itoa(pwCutoff),
				"--cycle",
				cyc,
				"--tmpDir",
				spacek40.TempDir,
			}
			c2 := []string{
				"selex-cli",
				"processAs",
				"--row",
				"'" + string(i) + "'",
				"--outputMode",
				pwOutputMode,
				"--outputDir",
				pwOutputDir,
				"--cutoff",
				strconv.Itoa(pwCutoff),
				"--cycle",
				cyc,
				"--tmpDir",
				spacek40.TempDir,
			}
			ksCmds = append(ksCmds, strings.Join(c1, " "))
			asCmds = append(asCmds, strings.Join(c2, " "))
		}

		wrClient, err := wr.New(time.Hour * 5)
		if err != nil {
			return err
		}

		wrClient.SetJobRerun(pwOverwrite)

		err = wrClient.Execute(ksCmds, "2-selex-cli-kemerSpace-"+pwId, []string{"1-selex-cli-processWell-" + pwId})
		if err != nil {
			return err
		}

		err = wrClient.Execute(asCmds, "2-selex-cli-autoseed-"+pwId, []string{"1-selex-cli-processWell-" + pwId})
		if err != nil {
			return err
		}

		return nil
	},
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
	processWellCmd.Flags().StringVar(&pwTmpDir, "tmpDir", "", "")
	processWellCmd.Flags().StringVar(&pwId, "id", "", "")
}
