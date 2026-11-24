package cmd

import (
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

		sk40Client.AddFile(pExpObsSk40Out)

		err = sk40Client.PFM(info)
		if err != nil {
			return err
		}

		err = sk40Client.PrePlotProcessing(info)
		if err != nil {
			return err
		}

		err = sk40Client.ExpectObservedPlot(info, 6, false)
		if err != nil {
			return err
		}

		err = sk40Client.ExpectObservedPlot(info, 8, false)
		if err != nil {
			return err
		}

		err = sk40Client.ExpectObservedPlot(info, 10, false)
		if err != nil {
			return err
		}

		err = sk40Client.KmerHeatmapPlotter(info)
		if err != nil {
			return err
		}

		err = sk40Client.TotalDinucPlotter(info)
		if err != nil {
			return err
		}

		err = sk40Client.ExpectObservedPlot(info, 10, true)
		if err != nil {
			return err
		}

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
