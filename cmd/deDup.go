/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"selex-cli/SequenceDeDuper"

	"github.com/spf13/cobra"
)

var orgPath string
var dstUniquePath string

// deDupCmd represents the deDup command
var deDupCmd = &cobra.Command{
	Use:    "deDup",
	Hidden: true,
	Short:  "Given a path remove duplicates form sequence path to new file",
	Long: `Given the origin path and the destination path, 
create a file without any duplicates of the original sequence file`,
	RunE: func(cmd *cobra.Command, args []string) error {
		err := SequenceDeDuper.CreateUnique(orgPath, dstUniquePath)
		return err
	},
}

func init() {
	rootCmd.AddCommand(deDupCmd)
	deDupCmd.Flags().StringVar(&orgPath, "origin", "", "")
	deDupCmd.Flags().StringVar(&dstUniquePath, "dest", "", "")
}
