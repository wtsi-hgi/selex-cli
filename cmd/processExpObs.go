package cmd

import (
	"github.com/spf13/cobra"
)

var processPFMRow string
var processPFMOutputMode string
var processPFMOutputDir string
var processPFMSk40Out string

// processPFM represents the processExpObs command
var processPFMCmd = &cobra.Command{
	Use:    "processPFM",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		info, sk40Client, err := initSubCommand(processPFMRow, processPFMOutputMode, &processPFMOutputDir)
		if err != nil {
			return err
		}

		sk40Client.AddFile(processPFMSk40Out)

		err = sk40Client.PFM(info)
		if err != nil {
			return err
		}

		err = sk40Client.PrePlotProcessing(info)
		if err != nil {
			return err
		}

		// TODO: this job does not take an --overwrite flag, so outputs are always regenerated, unlike processKs and processAutoSeed.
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
	rootCmd.AddCommand(processPFMCmd)

	processPFMCmd.Flags().StringVar(&processPFMRow, "row", "", "")
	err := processPFMCmd.MarkFlagRequired("row")
	if err != nil {
		panic(err)
	}

	processPFMCmd.Flags().StringVar(&processPFMOutputMode, "outputMode", "", "If 0 : dir mode, If 1 : php mode")
	processPFMCmd.Flags().StringVar(&processPFMOutputDir, "outputDir", "", "")
	processPFMCmd.Flags().StringVar(&processPFMSk40Out, "sk40Out", "", "")
	err = processPFMCmd.MarkFlagRequired("sk40Out")
	if err != nil {
		panic(err)
	}

}
