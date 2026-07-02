/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"selex-revenge/utils"
	"strings"

	"github.com/spf13/cobra"
)

// ARGs
var readCycle string
var kmerLength int
var kmerspaceRun bool
var autoseedRun bool
var automodelRun bool
var overwrite bool
var kmerOverwrite bool
var autoseedOverwrite bool
var automodelOverwrite bool
var cutoff int
var order []string

var baseName string

var guidePath = "/home/ubuntu/selex-20TB-volume/test/selex-guide"
var dataPath = "/home/ubuntu/selex-20TB-volume/test/selex-data"

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("run called")

		if !(automodelRun && autoseedRun && kmerspaceRun) {
			kmerspaceRun = true
			automodelRun = true
			autoseedRun = true
		}

		if cutoff != 50 && cutoff != 10 && cutoff != 0 {
			panic("Cutoff must be 50 or 10")
		}

		cycleStart := 1
		cycleEnd := 0

		switch readCycle {
		case "all":
			cycleStart = 4
			cycleEnd = 0
		case "all3":
			cycleStart = 3
			cycleEnd = 0
		case "ciona":
			cycleStart = 7
			cycleEnd = 0
		case "ciona57":
			cycleStart = 7
			cycleEnd = 4
		case "chip_all":
			cycleStart = 4
			cycleEnd = 0
		}

		guide := utils.ReadGuideFile(guidePath, baseName)
		fmt.Println("guide:", guide)

		motifColumns := 1
		if guide[0][0] != "GROUP" {
			motifColumns = 2
			if len(guide[0]) >= 30 {
				motifColumns = 3
			}
		}

		for cycleIdx := cycleStart; cycleIdx > cycleEnd; cycleIdx-- {
			for _, row := range guide {
				if row[0] == "GROUP" {
					break
				}

				for col := 0; col < motifColumns; col++ {
					for unique := 0; unique < 2; unique++ {
						if strings.HasPrefix(row[2], "CIP") && unique == 1 {
							break
						}

					}
				}
			}
		}

	},
}

func init() {
	rootCmd.AddCommand(runCmd)

	runCmd.Flags().StringVarP(&readCycle, "cycle", "c", "guide", "")
	// all | all3 | ciona | ciona57 | chip_all
	runCmd.Flags().IntVarP(&kmerLength, "kmer-length", "l", 10, "")
	// 8 || 10
	runCmd.Flags().BoolVarP(&automodelRun, "automodel", "a", false, "")
	runCmd.Flags().BoolVarP(&autoseedRun, "autoseed", "s", false, "")
	runCmd.Flags().BoolVarP(&kmerspaceRun, "kmerspace", "k", false, "")
	runCmd.MarkFlagsMutuallyExclusive("automodel", "autoseed", "kmerspace")

	runCmd.Flags().BoolVarP(&overwrite, "overwrite", "o", false, "")
	runCmd.Flags().BoolVar(&kmerOverwrite, "ksow", false, "")
	runCmd.Flags().BoolVar(&autoseedOverwrite, "asow", false, "")
	runCmd.Flags().BoolVar(&automodelOverwrite, "amow", false, "")

	runCmd.Flags().IntVar(&cutoff, "cutoff", 0, "")
	runCmd.Flags().StringArrayVar(&order, "order", []string{"Mix"}, "")

	runCmd.Flags().StringVar(&baseName, "batch-file", "", "")
	err := runCmd.MarkFlagRequired("batch-file")
	if err != nil {
		panic("batch-file is required")
	}
}
