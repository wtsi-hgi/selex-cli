package scripts

import (
	"asks-gen/utils"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var similarityCutoff = 0.2
var complexity = 0.01
var seedComplexity = 0.01
var flankComplexity = 0.01

var modeLok = 1
var totalLogos = 0
var similarLogoPosition = 100
var unrefinedLogoPosition = 100

func trimPfm(pfmBaseFile string, input []string, a, b string) {
	//flankLength := 0.1
	//pfmFileName := pfmBaseFile + "tmp.pfm"
	//pfmEnd := 0
	//pfmStart := 0
	//seedCols := 0
	endTrim := 2

	var negNumRegex = regexp.MustCompile(`-[0-9]*`)

	inputMatrix := make([][]float64, len(input))
	for idx, line := range input {
		input[idx] = strings.Replace(line, " ", "\t", -1)
		negNumRegex.ReplaceAllString(input[idx], "0")

		var f []float64
		for _, val := range strings.Fields(input[idx])[3:] {
			v, _ := strconv.ParseFloat(val, 64)
			f = append(f, v)
		}
		inputMatrix[idx] = f
	}

	// Line 40

	totalCols := strings.Count(input[0], "\t")
	//seedLength := totalCols - 22
	//seedComplexity2 := 0
	//complexity2 := 0

	for col := 0; col < totalCols-endTrim; col++ {
		var maxi float64 = 0
		seedSum := 0.001
		for _, line := range inputMatrix {
			maxi = math.Max(maxi, line[col])
			seedSum += line[col]
		}
		maxFrac := maxi / seedSum
		fmt.Println(maxFrac)
	}

}

func iupacPfm() {}

func kmerPfm() {}

func trimKmer() {}

func qcPfm() {}

func refineSeed() {}

// 1 - q.randomLength
// 2 - file1 - bakFile
// 3 - file2 - sigFile
// 4 - multiNomial
// 5 - minSeedLength
// 6 - maxSeedLength
// 7 - lengthCutoff
// 8 - iupacCutoff
// 9 - localMaxCutoffCount
// 10 - logoNumberCutoff
// 11 - logoSimilarityCutoff
// 12 - outputNameBase

func TotalAutomodel(
	randomLength, //1
	bakFile, //2
	sigFile, //3
	multiNomial, //4
	minSeedLength, //5
	maxSeedLength, //6
	lengthCutoff, //7
	iupacCutoff, //8
	localMaxCutoffCount, //9
	logoNumberCutoff, //10
	logoSimilarityCutoff, //11
	outputNameBase, //12
	logFile string, //13
) {
	var seedField int = 5
	kmerLength, _ := strconv.Atoi(randomLength[1:3])

	cmdArgs := []string{
		"spacek40",
		randomLength,
		"-local=" + lengthCutoff,
		"-o=" + outputNameBase + ".tmp",
		bakFile,
		sigFile,
		minSeedLength,
		maxSeedLength,
		localMaxCutoffCount,
	}
	if iupacCutoff != "-" {
		cmdArgs = append(cmdArgs, "-iupac="+iupacCutoff)
		seedField++
	}
	output := spacek40(
		cmdArgs[1:]...,
	)

	lines := utils.GrepContents(output, "local_max")
	utils.SortFields(lines, 11)
	n, _ := strconv.Atoi(logoNumberCutoff)
	lines = lines[max(0, len(lines)-n):]
	slices.Reverse(lines)
	utils.WriteFile(outputNameBase+"_current_local_max_seeds.tmp", strings.Join(lines, "\n"))
	// LINE 285

	// Remove files

	filenameSuffix := "logos.svg"

	var fileNamesToDelte = []string{
		outputNameBase + "_" + filenameSuffix,                //acceptedLogoFilename
		"rejected_" + outputNameBase + "_" + filenameSuffix,  //rejectedLogoFilename
		"unrefined_" + outputNameBase + "_" + filenameSuffix, //unrefinedLogoFilename
		outputNameBase + "_refined_seed.tmp.txt",             // refined seeds
	}

	for _, fileName := range fileNamesToDelte {
		utils.DeleteFile(fileName)
	}

	// LINE 298

	var out []string
	for _, line := range lines {
		out = append(out, strings.Replace(strings.Fields(line)[seedField], "n", "N", -1))
	}
	utils.WriteFile(outputNameBase+"_seed.tmp", strings.Join(out, "\n"))

	// LINE 303

	logoPosition := 0
	failedDueTo := ""
	for idx, seed := range out {
		idx = idx + 1

		originalSeed := seed
		modeLok++
		totalLogos++
		fmt.Println("modeLok:", modeLok, " seed:", seed)

		if idx == 1 {
			firstSeed := seed
			fmt.Println("FirstSeed:", firstSeed)
		}
		failedDueTo = ""

		fmt.Println(kmerLength, logoPosition, failedDueTo, originalSeed)

		if intSeed, _ := strconv.Atoi(seed); intSeed > (kmerLength - 4) {
			modeLok = 0
			failedDueTo = "long seed"
		}

		output = spacek40(
			"--f",
			"-m="+multiNomial,
			"-o="+outputNameBase+".tmp",
			randomLength,
			bakFile,
			sigFile,
			seed,
			"500000",
		)

		// Extract all lines with All.Hits.[ACGT] from spacek40 output
		utils.WriteFile(
			outputNameBase+"_longmodel"+strconv.Itoa(idx)+".tmp.pfm",
			strings.Join(utils.GrepContents(output, "All.Hits.[ACGT]"), "\n"),
		)
		// LINE 327

		counter := 1
		if modeLok == 1 {

			trimPfm(outputNameBase+"_longmodel"+strconv.Itoa(counter)+".tmp.pfm", utils.GrepContents(output, "All.Hits.[ACGT]"), "", "")
			// TODO: Trim-pfm from previous output line 307-331
			//complexity = cut -f1
			//seedComplexity = cut -f2
			//flankComplexity = cut -f3

			//check complexity
			//Checks if original model is too close to previously accepted models

		}

	}

}
