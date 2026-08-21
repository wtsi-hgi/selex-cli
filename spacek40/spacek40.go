package spacek40

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"selex-cli/batch"
	"slices"
	"strconv"
	"strings"

	"github.com/beevik/etree"
)

var outMode = directory
var rootDir string
var outputFiles []string
var fullLogosStdoutPath string

type outputMode int

const (
	directory outputMode = iota
	php
)

// SetOutputPhpMode changes the outputMode and rootDir globals to the paths provided
func SetOutputPhpMode(phpRootDir string) {
	outMode = php
	rootDir = phpRootDir
}

// SetOutputDirectoryMode changes the outputMode and rootDir globals to the paths provided
func SetOutputDirectoryMode(dir string) {
	outMode = directory
	rootDir = dir
}

// FullLogosCmd runs the sequence of actions to generate the logos, dinuc cropouts and the main logos output.
func FullLogosCmd(bI *batch.BInfo, cutoff int) ([]string, error) {
	args := []string{
		"--f",
		"-dinuc",
		"-nocall",
		"-m=" + strconv.Itoa(bI.Mul),
		"-" + bI.KmerStrSize() + "N",
		bI.BakFile(),
		bI.SigFile(),
		bI.Seed,
		strconv.Itoa(cutoff),
	}

	stdout, err := runSpacek40Cmd(args)
	if err != nil {
		return nil, err
	}

	stdoutPath := filepath.Join(rootDir, bI.Identifier()+".spacek40output")
	err = recordOutput(stdout, stdoutPath)
	if err != nil {
		return nil, err
	}

	for _, out := range fullLogosOutputFiles(bI) {
		newPath := filepath.Join(rootDir, filepath.Base(out))
		err := moveFile(out, newPath, true)
		if err != nil {
			return nil, err
		}
		outputFiles = append(outputFiles, newPath)
	}

	fullLogosStdoutPath = filepath.Join(rootDir, filepath.Base(stdoutPath))

	if outMode == php {
		err = fullLogosToPhp(bI)
		if err != nil {
			return nil, err
		}
	}

	return outputFiles, nil
}

// PFM runs the sequence of actions to generate the PFM, trim it and then generate the logos of it
func PFM(bI *batch.BInfo) ([]string, error) {
	args := []string{
		"One.Hit......[ACGTU]",
		fullLogosStdoutPath,
	}

	stdout, err := runGrepCmd(args)
	if err != nil {
		return nil, err
	}

	pfmPath := filepath.Join(rootDir, bI.Identifier()+".pfm")
	err = recordOutput(stdout, pfmPath)
	if err != nil {
		return nil, err
	}

	shortPfmPath := filepath.Join(rootDir, bI.Identifier()+"_short.pfm")
	err = TrimPfm(pfmPath, shortPfmPath, bI.Seed)
	if err != nil {
		return nil, err
	}

	args = []string{
		"--logo",
		"-path",
		"-noname",
		"-nocall",
		shortPfmPath,
	}

	_, err = runSpacek40Cmd(args)
	if err != nil {
		return nil, err
	}

	outputFiles = append(outputFiles, pfmPath, shortPfmPath, filepath.Join(rootDir, bI.Identifier()+"_short.pfm.png"))

	if outMode == php {
		err := pfmToPhp()
		if err != nil {
			return nil, err
		}
	}

	return []string{pfmPath, shortPfmPath}, nil
}

// KmerSpace runs the sequence of actions to generate the KmerSpace logos of a given row
func KmerSpace(bI *batch.BInfo) ([]string, error) {
	outputPath := filepath.Join(rootDir, bI.SimpleIdentifier()+"_sig.seq_Kmer_summary10to10.svg")

	if !fileExists(bI.BakFile()) || !fileExists(bI.SigFile()) {
		return []string{}, nil
	}

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-o=" + outputPath,
		bI.BakFile(),
		bI.SigFile(),
		"10",
		"10",
		"50000",
	}

	_, err := runSpacek40Cmd(args)
	if err != nil {
		return nil, err
	}

	outputFiles = append(outputFiles, outputPath)

	if outMode == php {
		err = moveFile(outputPath, filepath.Join(rootDir, "svg", "kmerspace10", filepath.Base(outputPath)), true)
		if err != nil {
			return nil, err
		}
	}

	return []string{}, nil

}

// AutoSeed runs the sequence of actions to find possible seeds and then generate the logos file detailing each one
func AutoSeed(bI *batch.BInfo) ([]string, error) {
	if !fileExists(bI.BakFile()) || !fileExists(bI.SigFile()) {
		return []string{}, nil
	}

	multiNomial := "1"
	minSeedLen := "10"
	maxSeedLen := "10"
	lengthCutoff := "0.35"
	localMaxCutoff := "50"
	logoNumberCutoff := "100"
	iupacCutoff := "-"

	seedFields := 6

	outputBaseName := strings.Join([]string{
		bI.SimpleIdentifier() + batch.SeqFileSuffix,
		multiNomial,
		minSeedLen,
		maxSeedLen,
		lengthCutoff,
		iupacCutoff,
		localMaxCutoff,
	}, "_")

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-longer=" + lengthCutoff,
		bI.BakFile(),
		bI.SigFile(),
		minSeedLen,
		maxSeedLen,
		localMaxCutoff,
	}

	out, err := runSpacek40Cmd(args)
	if err != nil {
		return nil, err
	}

	cmd1OutputPath := filepath.Join(rootDir, bI.Identifier()+".spacek40AutoSeed")
	err = recordOutput(out, cmd1OutputPath)
	if err != nil {
		return nil, err
	}

	fmt.Println("First Cmd Done")

	out, err = runCmd([]string{
		"grep",
		"local_max",
		cmd1OutputPath,
		"|",
		"sort",
		"-r",
		"-n",
		"-k11",
		"|",
		"head",
		"-n",
		logoNumberCutoff,
	})
	if err != nil {
		return nil, err
	}

	cmd2OutputName := strings.Join([]string{
		outputBaseName,
		"current_local_max_seeds.tmp",
	}, "_")

	rawLogosOuptutPath := filepath.Join(rootDir, "sequence", filepath.Base(bI.SigFile())+"_logo.svg")

	cmd2OutputPath := filepath.Join(rootDir, cmd2OutputName)
	err = recordOutput(out, cmd2OutputPath)
	if err != nil {
		return nil, err
	}

	fmt.Println("Second Cmd Done")

	// Read Seeds file
	file, err := os.Open(cmd2OutputPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	csvReader.FieldsPerRecord = -1
	csvReader.Comma = '\t'

	// Create output SVG
	svg := etree.NewDocument()
	var rootSvg *etree.Element

	logoSvgPosition := 0
	groupPresent := false
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		} else if err != nil {
			return nil, err
		}

		seed := record[seedFields]
		seed = strings.Replace(seed, "n", "N", -1)

		_, err = runSpacek40Cmd([]string{
			"--f",
			"-nocall",
			"-m=" + multiNomial,
			"-" + bI.KmerStrSize() + "N",
			bI.BakFile(),
			bI.SigFile(),
			seed,
			"100000",
		})
		if err != nil {
			return nil, err
		}

		logosSvg := etree.NewDocument()
		err = logosSvg.ReadFromFile(rawLogosOuptutPath)
		if err != nil {
			return nil, err
		}
		logosSvgRoot := logosSvg.Root()
		if rootSvg == nil {
			rootSvg = svg.CreateElement(logosSvgRoot.FullTag())
			rootSvg.Attr = logosSvgRoot.Attr
		}

		for _, elem := range logosSvgRoot.ChildElements() {
			if elem.SelectAttrValue("id", "nil") == "group3" {
				elem.SelectAttr("transform").Value = "translate(0," + strconv.Itoa(logoSvgPosition) + ")"
				textElem := elem.ChildElements()[len(elem.ChildElements())-1]
				textElem.SetText(seed + " - " + textElem.Text())
				rootSvg.AddChild(elem)
				groupPresent = true
				break
			}
		}
		logoSvgPosition += 110
	}

	if !groupPresent {
		return nil, nil
	}

	svgPath := filepath.Join(rootDir, outputBaseName+".svg")
	if outMode == php {
		svgPath = filepath.Join(rootDir, "svg", "totalauto_logos", outputBaseName+"_logos.svg")
	}

	file, err = os.Create(svgPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := svg.WriteToBytes()
	if err != nil {
		return nil, err
	}

	_, err = file.Write(data)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

// fullLogosToPhp moves files to the php file structure
func fullLogosToPhp(bI *batch.BInfo) error {
	logoFile := findFileBySuffix("_sig.seq_logo.svg")

	oneHitLogo, err := pruneSvg(
		logoFile,
		"group4",
		filepath.Join(
			rootDir,
			strings.Join([]string{
				bI.Identifier(),
				"one",
				"hit",
			}, "_"),
		),
	)
	if err != nil {
		return err
	}
	err = moveFile(oneHitLogo, filepath.Join(rootDir, "png", "onehit", filepath.Base(oneHitLogo)), true)
	if err != nil {
		return err
	}

	dinucFile, err := pruneSvg(
		logoFile,
		"group_Dinucleotide_dependencies",
		filepath.Join(
			rootDir,
			strings.Join([]string{
				bI.Identifier(),
				"dinucdep",
				"sub",
				"s",
			}, "_"),
		),
	)
	if err != nil {
		return err
	}
	err = moveFile(dinucFile, filepath.Join(rootDir, "thum", "dinucdep_sub", filepath.Base(dinucFile)), true)
	if err != nil {
		return err
	}

	err = moveFile(logoFile, filepath.Join(
		rootDir,
		"svg",
		"svg",
		bI.Identifier()+".svg",
	), true)
	if err != nil {
		return err
	}

	err = moveFile(
		findFileBySuffix("_sig.seq_ADM_riverlake_logo.svg"),
		filepath.Join(rootDir, "png", "ADM_riverlake", bI.Identifier()+"_ADM_riverlake_logo.svg"),
		true,
	)

	return nil
}

// pfmToPhp moves the pfm files to the php file structure
func pfmToPhp() error {
	shortPfmLogoFile := findFileBySuffix("_short.pfm.png")
	err := moveFile(shortPfmLogoFile,
		filepath.Join(rootDir, "png", "shortpfm", filepath.Base(shortPfmLogoFile)),
		true,
	)
	if err != nil {
		return err
	}

	shortPfmFile := findFileBySuffix("_short.pfm")
	err = moveFile(shortPfmFile,
		filepath.Join(rootDir, "pfm", "shortspacek", filepath.Base(shortPfmFile)),
		true,
	)
	if err != nil {
		return err
	}
	return nil
}

// runSpacek40Cmd runs a spacek40 command with the given args
func runSpacek40Cmd(args []string) (string, error) {
	fmt.Println("Running: spacek40 " + strings.Join(args, " "))

	cmd := exec.Command("spacek40", args...)
	cmd.Dir = rootDir
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running spacek40 command", string(stdout))
		return string(stdout), err
	}

	return string(stdout), nil

}

// runGrepCmd runs a grep command with the given args
func runGrepCmd(args []string) (string, error) {
	cmd := exec.Command("grep", args...)
	cmd.Dir = rootDir
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running spacek40 command", string(stdout))
		return string(stdout), err
	}

	return string(stdout), nil
}

// runCmd runs a shell command
func runCmd(cmd_ []string) (string, error) {
	fmt.Println("Running: " + strings.Join(cmd_, " "))
	cmd := exec.Command("bash", "-c", strings.Join(cmd_, " "))
	cmd.Dir = rootDir
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running command", string(stdout))
		return string(stdout), err
	}

	return string(stdout), nil
}

// Writes a file with the given data and path
func recordOutput(data, fileAbsPath string) error {
	err := os.WriteFile(fileAbsPath, []byte(data), 0755)
	if err != nil {
		return err
	}
	outputFiles = append(outputFiles, fileAbsPath)
	return err
}

func moveFile(sourcePath, destPath string, record bool) error {
	inputFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	outputFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, inputFile)
	if err != nil {
		return err
	}

	inputFile.Close()
	err = os.Remove(sourcePath)
	if err != nil {
		return err
	}

	if record {
		idx := slices.Index(outputFiles, sourcePath)
		if idx != -1 {
			outputFiles = slices.Delete(outputFiles, idx, idx)
		}
		outputFiles = append(outputFiles, destPath)
	}
	return nil
}

// fullLogosOutputFiles returns the list of files generated by the full logos command
func fullLogosOutputFiles(bI *batch.BInfo) []string {
	basePath := filepath.Join(batch.SequencesDir, baseName(bI.SigFile()))
	out := []string{}
	out = append(out, basePath+".seq_ADM_background_corrected_riverlake_logo.svg")
	out = append(out, basePath+".seq_ADM_logo.svg")
	out = append(out, basePath+".seq_ADM_riverlake_logo.svg")
	out = append(out, basePath+".seq_logo.svg")

	return out
}

// findFileBySuffix searches for files listed on the outputFiles record
func findFileBySuffix(suffix string) string {
	fileIdx := slices.IndexFunc(outputFiles, func(s string) bool { return strings.HasSuffix(s, suffix) })
	return outputFiles[fileIdx]
}

// pruneSvg removes all elements of the svg save for the one passed through svgGroup and crops it to the width
// and height provided and places the file on the destPath.
func pruneSvg(sourcePath, svgGroup, destPath string) (string, error) {
	destPath = destPath + ".svg"
	svg := etree.NewDocument()
	err := svg.ReadFromFile(sourcePath)
	if err != nil {
		return "", err
	}

	root := svg.Root()
	for _, elem := range root.ChildElements() {
		id := elem.SelectAttrValue("id", "nil")
		if id != svgGroup {
			root.RemoveChild(elem)
			continue
		}

		minTranslate := 10000.0
		for _, groupChildren := range elem.ChildElements() {
			groupChildren.SelectAttrValue("x", "10000")
			x, err := strconv.ParseFloat(groupChildren.SelectAttrValue("x", "100000"), 32)
			if err != nil {
				return "", err
			}
			minTranslate = min(minTranslate, x)
		}
		elem.SelectAttr("transform").Value = "translate(-" + fmt.Sprintf("%f", minTranslate) + ",0" + ")"
	}

	create, err := os.Create(destPath)
	if err != nil {
		return "", err
	}
	defer create.Close()

	output, err := svg.WriteToBytes()
	_, err = create.Write(output)
	if err != nil {
		return "", err
	}

	err = trimWhiteSpaceSvg(destPath)
	if err != nil {
		return "", err
	}

	return destPath, nil
}

func trimWhiteSpaceSvg(path string) error {
	pngPath := filepath.Join(filepath.Dir(path), baseName(path)+".png")
	_, err := runCmd([]string{
		"convert",
		path,
		"-trim",
		pngPath,
	})

	stdout, err := runCmd([]string{
		"identify",
		pngPath,
		"| grep",
		"-Eo",
		"' [0-9]+x[0-9]+ '",
	})

	height, err := strconv.Atoi(strings.TrimSpace(strings.Split(stdout, "x")[1]))
	width, err := strconv.Atoi(strings.TrimSpace(strings.Split(stdout, "x")[0]))

	height = int(math.Ceil(float64(height)/100) * 100)
	width = int(math.Ceil(float64(width)/100) * 100)

	doc := etree.NewDocument()
	err = doc.ReadFromFile(path)
	if err != nil {
		return err
	}

	doc.Root().SelectAttr("height").Value = strconv.Itoa(height)
	doc.Root().SelectAttr("width").Value = strconv.Itoa(width)

	data, err := doc.WriteToBytes()
	if err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(data)
	if err != nil {
		return err
	}

	return err
}

func baseName(path string) string {
	pos := strings.LastIndexByte(path, '.')
	if pos == -1 {
		return filepath.Base(path)
	}
	return filepath.Base(path[:pos])
}

func VerifyFilesExist(bI *batch.BInfo) error {
	if !fileExists(bI.BakPath()) {
		return fmt.Errorf("file %s does not exist", bI.BakFile())
	}
	if !fileExists(bI.SigPath()) {
		return fmt.Errorf("file %s does not exist", bI.SigFile())
	}
	return nil
}

func fileExists(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}
