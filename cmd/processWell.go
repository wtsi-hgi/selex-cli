/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"selex-cli/batch"
	"selex-cli/seqDeDuper"
	"selex-cli/spacek40"

	"errors"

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

		if val, ok := os.LookupEnv("SELEX_SEQ_DIR"); ok {
			seqDir = val
		} else {
			return errors.New("SELEX_PHP_ROOT environment variable not set")
		}
		if seqDir != "" {
			batch.SequencesDir = seqDir
		}

		fmt.Println("Processing", info)
		fmt.Println("Setting output mode")

		switch outputMode {
		case "dir":
			spacek40.SetOutputDirectoryMode(outputDir)
		case "php":
			if val, ok := os.LookupEnv("SELEX_PHP_ROOT"); ok {
				outputDir = val
			}
			spacek40.SetOutputPhpMode(outputDir)
		}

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

		return nil
	},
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
}
