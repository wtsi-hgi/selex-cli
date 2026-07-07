package cmd

import (
	"fmt"
	"path"
	"selex-revenge/utils"
	"strconv"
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

var chipCycle = [4]string{"7b3", "6b3", "5b3", "4"}

var baseName string

var guidePath = "/home/ubuntu/selex-20TB-volume/test/selex-guide"
var dataPath = "/home/ubuntu/selex-20TB-volume/test/selex-data"
var allCommands []string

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

						q := query{
							name:    row[0+colOffset],
							qType:   row[1+colOffset],
							barcode: row[2+colOffset],
							batch:   row[3+colOffset],
							seed:    row[4+colOffset],
							mul:     row[5+colOffset],
							cycle:   row[6+colOffset],
							f1:      row[7+colOffset],
							f2:      row[8+colOffset],
							f3:      row[9+colOffset],
						}

						if strings.HasPrefix(q.barcode, "CIP") && unique == 1 {
							break
						}

						q.parseCycle(cycleIdx, unique == 1)
						q.parseFileNames()
						q.parseRandomLength()

						q.buildRandomLengthOptions()
						q.loadSequences(unique == 1)

						if kmerspaceRun {
							q.kmerSpace(emsa, unique == 1)
						}
						if autoseedRun {
							q.autoSeed(emsa, unique == 1, "8")
							q.autoSeed(emsa, unique == 1, "10")
						}

						if automodelRun {
							q.autoModel(emsa, unique == 1)
						}

						for _, c := range q.commands {
							allCommands = append(allCommands, c)
						}

					}
				}
			}
		}

	},
}

type query struct {
	name    string
	qType   string
	barcode string
	batch   string
	seed    string
	mul     string
	cycle   string
	f1      string
	f2      string
	f3      string

	backCycle string

	filenameBase  string
	spacekOutBase string
	sigFile       string
	sigUnique     string
	bakFile       string
	bakUnique     string
	randomLength  string

	randomLengthOptionsKS []string
	randomLengthOptionsAS []string

	commands []string
}

func (q *query) parseCycle(cycleIdx int, unique bool) {
	if readCycle == "chip_all" {
		q.cycle = chipCycle[cycleIdx-1]
	} else if readCycle != "guide" {
		q.cycle = strconv.Itoa(cycleIdx)
	}

	if strings.Contains("u", q.cycle) {
		q.cycle = strings.Replace(q.cycle, "u", "", -1)
	}

	if strings.Contains("b", q.cycle) {
		tmp := strings.Split(q.cycle, "b")
		q.cycle = tmp[0]
		q.backCycle = tmp[1]
		q.filenameBase = q.barcode + q.batch + q.cycle + "b" + q.backCycle
	} else {
		atoi, err := strconv.Atoi(q.cycle)
		if err != nil {
			panic(err)
		}
		q.backCycle = strconv.Itoa(atoi - 1)
		q.filenameBase = q.barcode + q.batch + q.cycle
	}
	q.spacekOutBase = q.barcode + q.batch + q.cycle

	if unique {
		q.filenameBase += "u"
		q.spacekOutBase += "u"
	}
}

func (q *query) parseFileNames() {
	q.sigFile = q.barcode + q.batch + q.cycle + "_sig.seq"
	q.sigUnique = q.barcode + q.batch + q.cycle + "u_sig.seq"

	if q.backCycle == "" || q.backCycle == "0" {
		q.bakFile = q.barcode + q.backCycle + "_sig.seq"
		q.bakUnique = q.barcode + q.backCycle + "u_sig.seq"
	} else if q.backCycle == "-" {
		q.bakFile = "Empty.seq"
		q.bakUnique = "Empty.seq"
	} else {
		q.bakFile = q.barcode + q.batch + q.backCycle + "_sig.seq"
		q.bakUnique = q.barcode + q.batch + q.backCycle + "u_sig.seq"
	}
}

func (q *query) parseRandomLength() {
	nPos := strings.Index(q.barcode, "N")
	if nPos < 2 || nPos-2+3 > len(q.barcode) {
		panic("No nPos found. Can not compute random length")
	} else {
		q.randomLength = q.barcode[nPos-2 : nPos-2+3]
	}
}

func (q *query) buildRandomLengthOptions() {

	q.randomLengthOptionsKS = append(q.randomLengthOptionsKS, "-"+q.randomLength)
	q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-"+q.randomLength)

	if q.batch == "CEX" && strings.HasPrefix(q.barcode, "CIP") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-mono")
	}

	if strings.Contains(q.f1+q.f2+q.f3, "oligo=Bisulfite;") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-lim=F")

	}

	if strings.Contains(q.f1+q.f2+q.f3, "oligo=RNA;") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-rna")
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-lim=R")
	}
}

func (q query) sigFullPath() string {
	return path.Join(dataPath, "sequence", q.sigFile)
}

func (q query) bakFullPath() string {
	return path.Join(dataPath, "sequence", q.bakFile)
}

func (q query) sigUniqueFullPath() string {
	return path.Join(dataPath, "sequence", q.sigUnique)
}

func (q query) bakUniqueFullPath() string {
	return path.Join(dataPath, "sequence", q.bakUnique)
}

func (q query) sigFullInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.sigFile)
}

func (q query) bakFullInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.bakFile)
}

func (q query) sigUniqueInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.sigUnique)
}

func (q query) bakUniqueInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.bakUnique)
}

func (q *query) kmerSpace(emsa, unique bool) {

	kmsCutoff := 400
	if !emsa {
		kmsCutoff = 50000
	}

	kmerDirName := "kmerspace"
	if kmerOption == "10" {
		kmerDirName += "10"
	}

	outputFileName := q.filenameBase + "_sig.seq_Kmer_summary" + kmerOption + "to" + kmerOption + ".svg"
	outputFilePath := path.Join(dataPath, "svg", kmerDirName, outputFileName)

	if utils.FileExists(outputFilePath) && !kmerOverwrite && !overwrite {
		return
	}

	//TODO: add load sequence import (Seems to do de duplication through perl)

	if !unique {
		q.createKmsAutoCommand(strconv.Itoa(kmsCutoff), q.sigFullPath(), q.bakFullPath(), outputFileName)
	} else {
		q.createKmsAutoCommand(strconv.Itoa(kmsCutoff), q.sigUniqueFullPath(), q.bakUniqueFullPath(), outputFileName)
	}
}

func (q *query) createKmsAutoCommand(kmsCutoff, sigFile, bakFile, outputFileName string) {
	if !utils.FileExists(sigFile) {
		fmt.Println("MISSING FILE:" + sigFile)
	}
	if !utils.FileExists(bakFile) {
		fmt.Println("MISSING FILE:" + bakFile)
	}

	// TODO: Skipped additional records besides this
	q.commands = append(q.commands, strings.Join(
		[]string{
			"spacek40",
			strings.Join(q.randomLengthOptionsKS, " "),
			"-o=" + outputFileName,
			bakFile,
			sigFile,
			kmerOption,
			kmerOption,
			kmsCutoff,
		}, " "))
}

func (q *query) autoSeed(emsa, unique bool, minSeedLength string) {
	multiNomial := "1"
	maxSeedLength := "10"
	lengthCutoff := "0.35"
	iupacCutoff := "-" // "0.5"
	localMaxCutoffCount := strconv.Itoa(cutoff)
	logoNumberCutoff := "100"
	timeLimit := "3h"

	if emsa {
		logoNumberCutoff = "200"
		timeLimit = "50h"
	}

	params := strings.Join([]string{
		multiNomial,
		minSeedLength,
		maxSeedLength,
		lengthCutoff,
		iupacCutoff,
		localMaxCutoffCount,
	}, "_")

	//outputFile1 := q.filenameBase + "_sig.seq_" + params + "_logo.svg"
	outputFile2 := q.filenameBase + "_sig.seq_" + params + "_logos.svg"
	dummyOutputFile2 := q.filenameBase + "_sig.seq_" + params + "_logos.txt"
	//spacekOutputFile1 := outputFile1
	//spacekOutputFile2 := outputFile2

	//outputFile1Path := path.Join(dataPath, "svg", "totalauto_logos", outputFile1)
	outputFile2Path := path.Join(dataPath, "svg", "totalauto_logos", outputFile2)
	dummyOutputFile2Path := path.Join(dataPath, "svg", "totalauto_logos", dummyOutputFile2)
	//spacekOutputFile1Path := path.Join(dataPath, "svg", "totalauto_logos", spacekOutputFile1)
	//spacekOutputFile2Path := path.Join(dataPath, "svg", "totalauto_logos", spacekOutputFile2)

	if (!utils.FileExists(outputFile2Path) && !utils.FileExists(dummyOutputFile2Path)) || autoseedOverwrite || overwrite {
		if utils.FileExists(dummyOutputFile2Path) {
			// Delete file
		}

		script := "totalautoseed4"
		if emsa {
			script = "totalautoseed_folds2"
		}

		file1 := q.bakFullPath()
		file2 := q.sigFullPath()
		if unique {
			file1 = q.bakUniqueFullPath()
			file2 = q.sigUniqueFullPath()
		}

		// TODO Only added to commands

		q.commands = append(q.commands, strings.Join([]string{
			"timeout",
			timeLimit,
			script,
			strings.Join(q.randomLengthOptionsAS, " "),
			file1,
			file2,
			multiNomial,
			minSeedLength,
			maxSeedLength,
			lengthCutoff,
			iupacCutoff,
			localMaxCutoffCount,
			logoNumberCutoff,
		}, " "))
	}

}

func (q *query) autoModel(emsa, unique bool) {
	multiNomial := "1"
	minSeedLength := "8"
	maxSeedLength := "8"
	lengthCutoff := "0.35"
	iupacCutoff := "-"
	localMaxCutoffCount := "500" // uses given cut of which can be only 50 or 10 but also replaces it with 500 at times
	logoNumberCutoff := "50"
	logoSimilarityCutoff := "0.1"
	timeLimit := "1h"

	if emsa {
		logoNumberCutoff = "160"
	}

	params := strings.Join([]string{
		multiNomial,
		minSeedLength,
		maxSeedLength,
		lengthCutoff,
		iupacCutoff,
		localMaxCutoffCount,
		logoNumberCutoff,
		logoSimilarityCutoff,
	}, "_")

	//outputFile1 := q.filenameBase + "_sig.seq_" + params + "_logo.svg"
	outputNameBase := q.filenameBase + "_sig.seq_" + params
	outputFile2 := q.filenameBase + "_sig.seq_" + params + "_logos.svg"
	dummyOutputFile2 := q.filenameBase + "_sig.seq_" + params + "_logos.txt"
	//spacekOutputFile1 := outputFile1
	//spacekOutputFile2 := outputFile2
	logFile := q.filenameBase + "_sig.seq_" + params + "_log.txt"
	//outputFile1Path := path.Join(dataPath, "svg", "totalautomodel", outputFile1)
	// outputFile2Path := path.Join(dataPath, "svg", "totalautomodel", outputFile2)
	dummyOutputFile2Path := path.Join(dataPath, "svg", "totalautomodel", dummyOutputFile2)

	if (!utils.FileExists(outputFile2) && !utils.FileExists(dummyOutputFile2Path)) || automodelOverwrite || overwrite {
		if utils.FileExists(dummyOutputFile2Path) {
			// Delete file
		}
	}

	file1 := q.bakFullPath()
	file2 := q.sigFullPath()
	if unique {
		file1 = q.bakUniqueFullPath()
		file2 = q.sigUniqueFullPath()
	}

	q.commands = append(q.commands, strings.Join([]string{
		"timeout",
		timeLimit,
		"totalautomodel",
		strings.Join(q.randomLengthOptionsAS, " "),
		file1,
		file2,
		multiNomial,
		minSeedLength,
		maxSeedLength,
		lengthCutoff,
		iupacCutoff,
		localMaxCutoffCount,
		logoNumberCutoff,
		logoSimilarityCutoff,
		outputNameBase,
		">",
		logFile,
	}, " "))
}

func (q *query) loadSequences(unique bool) {
	if unique {

		if !utils.FileExists(q.bakUniqueFullPath()) && utils.FileExists(q.bakFullPath()) {
			// Remove duplicate genes and create unique file
			if _, err := utils.RemoveDuplicates(q.bakFullPath(), q.bakUniqueFullPath()); err != nil {
				panic(err)
			}
		}

		if !utils.FileExists(q.sigUniqueFullPath()) && utils.FileExists(q.sigFullPath()) {
			// Remove duplicate genes and create unique file
			if _, err := utils.RemoveDuplicates(q.sigFullPath(), q.sigUniqueFullPath()); err != nil {
				panic(err)
			}
		}

		q.populeteSeqInfoFile(q.sigUniqueFullPath(), q.sigUniqueInfoPath())
		q.populeteSeqInfoFile(q.bakUniqueFullPath(), q.bakUniqueInfoPath())
	} else {
		q.populeteSeqInfoFile(q.sigFullPath(), q.sigFullInfoPath())
		q.populeteSeqInfoFile(q.bakFullPath(), q.bakFullInfoPath())
	}

}

func (q query) populeteSeqInfoFile(seqPath, seqInfoPath string) {
	// Count lines of sig unique
	// Write to sequence info the number of lines in file
	// Set perms of file to 666
	if utils.FileExists(seqPath) {
		lenFile, err := utils.CountLines(seqPath)
		if err != nil {
			panic(err)
		}

		if err := utils.WriteFile(seqInfoPath, strconv.Itoa(lenFile)); err != nil {
			panic(err)
		}
	} else {
		fmt.Printf("WARNING: sequence file %s does not exist\n", seqPath)
	}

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
