/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"asks-gen/batch"
	"asks-gen/spacek40"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
)

var batchPath string
var batchName string
var logoCutoff int
var seqDir string

// logoCmd represents the logo command
var logoCmd = &cobra.Command{
	Use:   "logo",
	Short: "Generate logo files",
	Long:  `The logo command will generate the logo files of a given batch file`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if seqDir != "" {
			batch.SequencesDir = seqDir
		}

		parser, err := batch.New(filepath.Dir(batchPath))
		if err != nil {
			return err
		}

		batch, err := parser.Parse(batchName)
		if err != nil {
			return err
		}

		for batch.Rows() {
			for batch.Motifs() {
				info, err := batch.Info()
				if err != nil {
					return err
				}

				sk40, err := spacek40.NewLogo(*info, logoCutoff)
				if err != nil {
					return err
				}
				fmt.Println(sk40.Command())
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoCmd)

	logoCmd.Flags().StringVar(&batchPath, "batch-dir", "", "The absolute path to the batch file")
	err := logoCmd.MarkFlagRequired("batch-dir")
	if err != nil {
		return
	}

	logoCmd.Flags().StringVar(&batchName, "batch-name", "/home/ubuntu/selex-20TB-volume/test/selex-data/sequence/", "The name of batch file")
	err = logoCmd.MarkFlagRequired("batch-name")
	if err != nil {
		return
	}

	logoCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "The cutoff to use when generating the files")

	logoCmd.Flags().StringVar(&seqDir, "seq-dir", "", "The absolute path to the sequence directory")

}
