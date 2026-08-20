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

var row string
var outputMode string
var outputDir string
var cutoff int

// processWellCmd represents the processWell command
var processWellCmd = &cobra.Command{
	Use:    "processWell",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := batch.UnmarshalBInfo([]byte(row))
		if err != nil {
			return err
		}

		err = parseArgs()
		if err != nil {
			return err
		}

		fmt.Println("Processing", info)
		fmt.Println("Starting dedup")

		if info.Unique {
			err := seqDeDuper.CreateUniques(info)
			if err != nil {
				return err
			}
		}

		fmt.Println("Starting Full logos cmd")

		_, err = spacek40.FullLogosCmd(info, cutoff)
		if err != nil {
			return err
		}

		fmt.Println("Starting PFM")

		_, err = spacek40.PFM(info)
		if err != nil {
			return err
		}

		fmt.Println("Starting KmerSpace")

		cmds := []string{}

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
				mode,
				"--outputDir",
				outputDir,
				"--cutoff",
				strconv.Itoa(cutoff),
				"--cycle",
				cyc,
			}
			c2 := []string{
				"selex-cli",
				"processAs",
				"--row",
				"'" + string(i) + "'",
				"--outputMode",
				mode,
				"--outputDir",
				outputDir,
				"--cutoff",
				strconv.Itoa(cutoff),
				"--cycle",
				cyc,
			}
			cmds = append(cmds, strings.Join(c1, " "))
			cmds = append(cmds, strings.Join(c2, " "))
		}

		wrClient, err := wr.New(time.Hour * 5)
		if err != nil {
			return err
		}

		wrClient.SetJobRerun(overwrite)

		err = wrClient.Execute(cmds)
		if err != nil {
			return err
		}
		return nil
	},
}

func parseArgs() error {
	val, err := checkEnvVar("SELEX_SEQ_DIR")
	if err = checkDirExists(val); err != nil {
		return err
	}
	batch.SequencesDir = val

	fmt.Println("Setting output mode")

	switch outputMode {
	case "dir":
		spacek40.SetOutputDirectoryMode(outputDir)
	case "php":
		val, err := checkEnvVar("SELEX_PHP_ROOT")
		if err != nil {
			return err
		}
		outputDir = val
		spacek40.SetOutputPhpMode(outputDir)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(processWellCmd)
	processWellCmd.Flags().StringVar(&row, "row", "", "")
	err := processWellCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processWellCmd.Flags().StringVar(&outputMode, "outputMode", "dir", "If 0 : dir mode, If 1 : php mode")
	processWellCmd.Flags().StringVar(&outputDir, "outputDir", "", "")

	processWellCmd.Flags().IntVar(&cutoff, "cutoff", 200, "")

	processWellCmd.Flags().BoolVar(&overwrite, "overwrite", false, "")
}
