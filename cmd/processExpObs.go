package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var pExpObsRow string
var pExpObsOutputMode string
var pExpObsOutputDir string
var pExpObsSk40Out string

// processExpObsCmd represents the processExpObs command
var processExpObsCmd = &cobra.Command{
	Use:    "processExpObs",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, sk40Client, err := initSubCommand(pExpObsRow, pExpObsOutputMode, &pExpObsOutputDir)
		if err != nil {
			return err
		}

		fmt.Println(info)
		fmt.Println(sk40Client)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processExpObsCmd)

	processExpObsCmd.Flags().StringVar(&pExpObsRow, "row", "", "")
	err := processExpObsCmd.MarkFlagRequired("row")
	if err != nil {
		panic(err)
	}

	processExpObsCmd.Flags().StringVar(&pExpObsOutputMode, "outputMode", "", "If 0 : dir mode, If 1 : php mode")
	processExpObsCmd.Flags().StringVar(&pExpObsOutputDir, "outputDir", "", "")
	processExpObsCmd.Flags().StringVar(&pExpObsSk40Out, "sk40Out", "", "")
	err = processExpObsCmd.MarkFlagRequired("sk40Out")
	if err != nil {
		panic(err)
	}

}
