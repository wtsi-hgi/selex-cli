package spacek40

import (
	"fmt"
	"io"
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

func SetOutputPhpMode(phpRootDir string) {
	outMode = php
	rootDir = phpRootDir
}

func SetOutputDirectoryMode(dir string) {
	outMode = directory
	rootDir = dir
}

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
		err := moveFile(out, newPath)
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

func KmerSpace(bI *batch.BInfo) ([]string, error) {
	outputPath := filepath.Join(rootDir, bI.Barcode+bI.Batch+bI.Cycle+"_sig.seq_Kmer_summary10to10.svg")

	if !fileExists(bI.BakPath()) || !fileExists(bI.SigPath()) {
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
		err = moveFile(outputPath, filepath.Join(rootDir, "svg", "kmerspace10", filepath.Base(outputPath)))
		if err != nil {
			return nil, err
		}
	}

	return []string{}, nil

}

func fullLogosToPhp(bI *batch.BInfo) error {
	logoFile := findFileBySuffix("_sig.seq_logo.svg")

	oneHitLogo, err := pruneSvg(
		logoFile,
		"group4",
		"1600",
		"100",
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
	err = moveFile(oneHitLogo, filepath.Join(rootDir, "png", "onehit", filepath.Base(oneHitLogo)))
	if err != nil {
		return err
	}

	dinucFile, err := pruneSvg(
		logoFile,
		"group_Dinucleotide_dependencies",
		"700",
		"525",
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
	err = moveFile(dinucFile, filepath.Join(rootDir, "thum", "dinucdep_sub", filepath.Base(dinucFile)))
	if err != nil {
		return err
	}

	err = moveFile(logoFile, filepath.Join(
		rootDir,
		"svg",
		"svg",
		bI.Identifier()+".svg",
	))
	if err != nil {
		return err
	}

	err = moveFile(
		findFileBySuffix("_sig.seq_ADM_riverlake_logo.svg"),
		filepath.Join(rootDir, "png", "ADM_riverlake", bI.Identifier()+"_ADM_riverlake_logo.svg"),
	)

	return nil
}

func pfmToPhp() error {
	shortPfmLogoFile := findFileBySuffix("_short.pfm.png")
	err := moveFile(shortPfmLogoFile,
		filepath.Join(rootDir, "png", "shortpfm", filepath.Base(shortPfmLogoFile)),
	)
	if err != nil {
		return err
	}

	shortPfmFile := findFileBySuffix("_short.pfm")
	err = moveFile(shortPfmFile,
		filepath.Join(rootDir, "pfm", "shortspacek", filepath.Base(shortPfmFile)),
	)
	if err != nil {
		return err
	}
	return nil
}

func runSpacek40Cmd(args []string) (string, error) {

	cmd := exec.Command("spacek40", args...)
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running spacek40 command", string(stdout))
		return string(stdout), err
	}

	return string(stdout), nil

}

func runGrepCmd(args []string) (string, error) {
	cmd := exec.Command("grep", args...)
	stdout, err := cmd.Output()
	if err != nil {
		fmt.Println("Error running spacek40 command", string(stdout))
		return string(stdout), err
	}

	return string(stdout), nil
}

func recordOutput(data, fileAbsPath string) error {
	return os.WriteFile(fileAbsPath, []byte(data), 0755)
}

func moveFile(sourcePath, destPath string) error {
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
	return nil
}

func fullLogosOutputFiles(bI *batch.BInfo) []string {
	fName := filepath.Base(bI.SigFile())
	extPos := strings.LastIndexByte(fName, '.')

	basename := fName[:extPos]
	basePath := filepath.Join(filepath.Dir(bI.SigFile()), basename)
	out := []string{}
	out = append(out, basePath+".seq_ADM_background_corrected_riverlake_logo.svg")
	out = append(out, basePath+".seq_ADM_logo.svg")
	out = append(out, basePath+".seq_ADM_riverlake_logo.svg")
	out = append(out, basePath+".seq_logo.svg")

	return out
}

func findFileBySuffix(suffix string) string {
	fileIdx := slices.IndexFunc(outputFiles, func(s string) bool { return strings.HasSuffix(s, suffix) })
	return outputFiles[fileIdx]
}

// pruneSvg removes all elements of the svg save for the one passed through svgGroup and crops it to the width
// and height provided and places the file on the destPath.
func pruneSvg(sourcePath, svgGroup, width, height, destPath string) (string, error) {
	destPath = destPath + ".svg"
	svg := etree.NewDocument()
	err := svg.ReadFromFile(sourcePath)
	if err != nil {
		return "", err
	}

	root := svg.Root()
	root.SelectAttr("width").Value = width
	root.SelectAttr("height").Value = height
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

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		_ = os.WriteFile(filepath.Join(destPath), []byte{}, 0777)
	} else {
		err := os.Remove(destPath)
		if err != nil {
			return "", err
		}
	}

	output, err := svg.WriteToBytes()

	err = os.WriteFile(destPath, output, 0777)

	return destPath, nil
}

func fileExists(path string) bool {
	if _, err := os.Stat(path); err != nil {
		return false
	}
	return true
}
