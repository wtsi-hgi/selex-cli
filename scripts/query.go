package scripts

import (
	"asks-gen/utils"
	"fmt"
	"path"
	"strconv"
	"strings"
)

var dataPath = "/home/ubuntu/selex-20TB-volume/test/selex-data"
var chipCycle = [4]string{"7b3", "6b3", "5b3", "4"}

type Query struct {
	Name    string
	QType   string
	Barcode string
	Batch   string
	Seed    string
	Mul     string
	Cycle   string
	F1      string
	F2      string
	F3      string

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

	Commands []string
}

func (q *Query) ParseCycle(cycleIdx int, unique bool, readCycle string) {
	if readCycle == "chip_all" {
		q.Cycle = chipCycle[cycleIdx-1]
	} else if readCycle != "guide" {
		q.Cycle = strconv.Itoa(cycleIdx)
	}

	if strings.Contains("u", q.Cycle) {
		q.Cycle = strings.Replace(q.Cycle, "u", "", -1)
	}

	if strings.Contains("b", q.Cycle) {
		tmp := strings.Split(q.Cycle, "b")
		q.Cycle = tmp[0]
		q.backCycle = tmp[1]
		q.filenameBase = q.Barcode + q.Batch + q.Cycle + "b" + q.backCycle
	} else {
		atoi, err := strconv.Atoi(q.Cycle)
		if err != nil {
			panic(err)
		}
		q.backCycle = strconv.Itoa(atoi - 1)
		q.filenameBase = q.Barcode + q.Batch + q.Cycle
	}
	q.spacekOutBase = q.Barcode + q.Batch + q.Cycle

	if unique {
		q.filenameBase += "u"
		q.spacekOutBase += "u"
	}
}

func (q *Query) ParseFileNames() {
	q.sigFile = q.Barcode + q.Batch + q.Cycle + "_sig.seq"
	q.sigUnique = q.Barcode + q.Batch + q.Cycle + "u_sig.seq"

	if q.backCycle == "" || q.backCycle == "0" {
		q.bakFile = q.Barcode + q.backCycle + "_sig.seq"
		q.bakUnique = q.Barcode + q.backCycle + "u_sig.seq"
	} else if q.backCycle == "-" {
		q.bakFile = "Empty.seq"
		q.bakUnique = "Empty.seq"
	} else {
		q.bakFile = q.Barcode + q.Batch + q.backCycle + "_sig.seq"
		q.bakUnique = q.Barcode + q.Batch + q.backCycle + "u_sig.seq"
	}
}

func (q *Query) ParseRandomLength() {
	nPos := strings.Index(q.Barcode, "N")
	if nPos < 2 || nPos-2+3 > len(q.Barcode) {
		panic("No nPos found. Can not compute random length")
	} else {
		q.randomLength = q.Barcode[nPos-2 : nPos-2+3]
	}
}

func (q *Query) BuildRandomLengthOptions() {

	q.randomLengthOptionsKS = append(q.randomLengthOptionsKS, "-"+q.randomLength)
	q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-"+q.randomLength)

	if q.Batch == "CEX" && strings.HasPrefix(q.Barcode, "CIP") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-mono")
	}

	if strings.Contains(q.F1+q.F2+q.F3, "oligo=Bisulfite;") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-lim=F")
	}

	if strings.Contains(q.F1+q.F2+q.F3, "oligo=RNA;") {
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-rna")
		q.randomLengthOptionsAS = append(q.randomLengthOptionsAS, "-lim=R")
	}
}

func (q Query) sigFullPath() string {
	return path.Join(dataPath, "sequence", q.sigFile)
}

func (q Query) bakFullPath() string {
	return path.Join(dataPath, "sequence", q.bakFile)
}

func (q Query) sigUniqueFullPath() string {
	return path.Join(dataPath, "sequence", q.sigUnique)
}

func (q Query) bakUniqueFullPath() string {
	return path.Join(dataPath, "sequence", q.bakUnique)
}

func (q Query) sigFullInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.sigFile)
}

func (q Query) bakFullInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.bakFile)
}

func (q Query) sigUniqueInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.sigUnique)
}

func (q Query) bakUniqueInfoPath() string {
	return path.Join(dataPath, "sequence_info", q.bakUnique)
}

func (q *Query) KmerSpace(emsa, unique, overwrite bool, kmerOption string) {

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

	if utils.FileExists(outputFilePath) && !overwrite {
		return
	}

	//TODO: add load sequence import (Seems to do de duplication through perl)

	if !unique {
		q.createKmsAutoCommand(
			strconv.Itoa(kmsCutoff),
			q.sigFullPath(),
			q.bakFullPath(),
			outputFileName,
			kmerOption,
		)
	} else {
		q.createKmsAutoCommand(
			strconv.Itoa(kmsCutoff),
			q.sigUniqueFullPath(),
			q.bakUniqueFullPath(),
			outputFileName,
			kmerOption,
		)
	}
}

func (q *Query) createKmsAutoCommand(kmsCutoff, sigFile, bakFile, outputFileName, kmerOption string) {
	if !utils.FileExists(sigFile) {
		fmt.Println("MISSING FILE:" + sigFile)
	}
	if !utils.FileExists(bakFile) {
		fmt.Println("MISSING FILE:" + bakFile)
	}

	// TODO: Skipped additional records besides this
	q.Commands = append(q.Commands, strings.Join(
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

func (q *Query) AutoSeed(emsa, unique bool, minSeedLength string, cutoff int, overwrite bool) {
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

	if (!utils.FileExists(outputFile2Path) && !utils.FileExists(dummyOutputFile2Path)) || overwrite {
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

		q.Commands = append(q.Commands, strings.Join([]string{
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

func (q *Query) AutoModel(emsa, unique, automodelOverwrite bool) {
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

	if (!utils.FileExists(outputFile2) && !utils.FileExists(dummyOutputFile2Path)) || automodelOverwrite {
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

	q.Commands = append(q.Commands, strings.Join([]string{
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

	fmt.Println(q.Commands[len(q.Commands)-1])

	TotalAutomodel(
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
		logFile,
	)

}

func (q *Query) LoadSequences(unique bool) {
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

		q.PopuleteSeqInfoFile(q.sigUniqueFullPath(), q.sigUniqueInfoPath())
		q.PopuleteSeqInfoFile(q.bakUniqueFullPath(), q.bakUniqueInfoPath())
	} else {
		q.PopuleteSeqInfoFile(q.sigFullPath(), q.sigFullInfoPath())
		q.PopuleteSeqInfoFile(q.bakFullPath(), q.bakFullInfoPath())
	}

}

func (q Query) PopuleteSeqInfoFile(seqPath, seqInfoPath string) {
	// Count lines of sig unique
	// Write to sequence info the number of lines in file
	// Set perms of file to 666
	if utils.FileExists(seqPath) {
		lenFile, err := utils.CountLines(seqPath)
		if err != nil {
			panic(err)
		}

		utils.WriteFile(seqInfoPath, strconv.Itoa(lenFile))
	} else {
		fmt.Printf("WARNING: sequence file %s does not exist\n", seqPath)
	}

}
