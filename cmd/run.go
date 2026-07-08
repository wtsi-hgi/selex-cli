package cmd

import (
	"asks-gen/scripts"
	"asks-gen/utils"
	"fmt"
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

// Kmer args
var emsa bool
var kmerOption string

var baseName string

var guidePath = "/home/ubuntu/selex-20TB-volume/test/selex-guide"
var allCommands []string

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "",
	Long:  ``,
	Run: func(cmd *cobra.Command, args []string) {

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
		//fmt.Println("guide:", guide)

		motifColumns := 1
		if guide[0][0] != "GROUP" {
			motifColumns = 2
			if len(guide[0]) >= 30 {
				motifColumns = 3
			}
		}

		for cycleIdx := cycleStart; cycleIdx > cycleEnd; cycleIdx-- {
			for _, row := range guide {
				for colOffset := 0; colOffset < motifColumns; colOffset++ {
					if row[0] == "GROUP" {
						break
					}
					for unique := 0; unique < 2; unique++ {
						colOffset = 7 * colOffset

						q := scripts.Query{
							Name:    row[0+colOffset],
							QType:   row[1+colOffset],
							Barcode: row[2+colOffset],
							Batch:   row[3+colOffset],
							Seed:    row[4+colOffset],
							Mul:     row[5+colOffset],
							Cycle:   row[6+colOffset],
							F1:      row[7+colOffset],
							F2:      row[8+colOffset],
							F3:      row[9+colOffset],
						}

						if strings.HasPrefix(q.Barcode, "CIP") && unique == 1 {
							break
						}

						q.ParseCycle(cycleIdx, unique == 1, readCycle)
						q.ParseFileNames()
						q.ParseRandomLength()

						q.BuildRandomLengthOptions()
						q.LoadSequences(unique == 1)

						if kmerspaceRun {
							q.KmerSpace(emsa, unique == 1, kmerOverwrite, kmerOption)
						}
						if autoseedRun {
							q.AutoSeed(emsa, unique == 1, "8", cutoff, autoseedOverwrite)
							q.AutoSeed(emsa, unique == 1, "10", cutoff, autoseedOverwrite)
						}

						if automodelRun {
							q.AutoModel(emsa, unique == 1, automodelOverwrite)
						}

						for _, c := range q.Commands {
							allCommands = append(allCommands, c)
							fmt.Println(strings.Replace(c, "/home/ubuntu/selex-20TB-volume/test/selex-data/", "/var/www/php/data/", -1))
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

	runCmd.Flags().IntVar(&cutoff, "cutoff", 50, "")
	runCmd.Flags().StringArrayVar(&order, "order", []string{"Mix"}, "")

	runCmd.Flags().StringVar(&baseName, "batch-file", "", "")

	//kmerspace args
	runCmd.Flags().BoolVar(&emsa, "emsa", false, "")
	runCmd.Flags().StringVar(&kmerOption, "kmer-option", "10", "")

	err := runCmd.MarkFlagRequired("batch-file")
	if err != nil {
		panic("batch-file is required")
	}
}
