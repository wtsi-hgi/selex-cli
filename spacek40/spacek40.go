package spacek40

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"selex-cli/batch"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/beevik/etree"
)

var OutputMode = Directory
var RootDir string
var outputFiles []string
var TempDir = "."

var Verbose bool

type outMode int

const (
	Directory outMode = iota
	Php
)

// FullLogosCmd runs the sequence of actions to generate the logos, dinuc cropouts and the main logos output.
func FullLogosCmd(bI *batch.BInfo, cutoff int) error {
	outputPath := filepath.Join(TempDir, "full_logos", bI.Identifier())
	err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm)

	args := []string{
		"--f",
		"-dinuc",
		"-nocall",
		"-m=" + strconv.Itoa(bI.Mul),
		"-" + bI.KmerStrSize() + "N",
		"-outname=" + outputPath + ".svg",
		bI.BakFile(),
		bI.SigFile(),
		bI.Seed,
		strconv.Itoa(cutoff),
	}

	stdout, err := runSpacek40Cmd(args)
	if err != nil {
		return fmt.Errorf("could not run full_logos init cmd: %w", err)
	}

	stdoutPath := outputPath + ".spacek40output"
	err = recordOutput(stdout, stdoutPath)
	if err != nil {
		return fmt.Errorf("could not write full_logos output: %w", err)
	}

	for _, out := range fullLogosOutputFiles(bI) {
		outputFiles = append(outputFiles, out)
	}

	err = fullLogosHandleOutput(bI)
	if err != nil {
		return fmt.Errorf("could not handle full_logos output: %w", err)
	}

	return nil
}

// fullLogosHandleOutput moves files to the Php file structure
func fullLogosHandleOutput(bI *batch.BInfo) error {
	logoFile := findFileBySuffix(bI.Identifier() + ".svg")

	destPath := filepath.Join(
		TempDir,
		"full_logos",
		strings.Join([]string{
			bI.Identifier(),
			"one",
			"hit",
		}, "_"),
	)
	oneHitLogo, err := pruneSvg(logoFile, "group4", destPath, true)
	if err != nil {
		return fmt.Errorf("could not prune one_hit logos: %w", err)
	}

	destPath = filepath.Join(
		TempDir,
		"full_logos",
		strings.Join([]string{
			bI.Identifier(),
			"dinucdep",
			"sub",
			"s",
		}, "_"),
	)
	dinucFile, err := pruneSvg(logoFile, "group_Dinucleotide_dependencies", destPath, true)
	if err != nil {
		return fmt.Errorf("could not prune dinuc_dep logos: %w", err)
	}

	oneHitLogoDest := ""
	dinucFileDest := ""
	logoFileDest := ""
	admRiverLakeDest := ""

	switch OutputMode {
	case Directory:
		oneHitLogoDest = filepath.Join(RootDir, filepath.Base(oneHitLogo))
		dinucFileDest = filepath.Join(RootDir, filepath.Base(dinucFile))
		logoFileDest = filepath.Join(RootDir, bI.Identifier()+".svg")
		admRiverLakeDest = filepath.Join(RootDir, bI.Identifier()+"_ADM_riverlake_logo.svg")
	case Php:
		oneHitLogoDest = filepath.Join(RootDir, "png", "onehit", filepath.Base(oneHitLogo))
		dinucFileDest = filepath.Join(RootDir, "thum", "dinucdep_sub", filepath.Base(dinucFile))
		logoFileDest = filepath.Join(RootDir, "svg", "svg", bI.Identifier()+".svg")
		admRiverLakeDest = filepath.Join(RootDir, "png", "ADM_riverlake", bI.Identifier()+"_ADM_riverlake_logo.svg")
	}

	err = moveFile(oneHitLogo, oneHitLogoDest, true)
	if err != nil {
		return fmt.Errorf("could not move one_hit logos: %w", err)
	}

	err = moveFile(dinucFile, dinucFileDest, true)
	if err != nil {
		return fmt.Errorf("could not move dinuc_dep logos: %w", err)
	}

	err = moveFile(logoFile, logoFileDest, true)
	if err != nil {
		return fmt.Errorf("could not move logos logos: %w", err)
	}

	err = moveFile(findFileBySuffix("_ADM_riverlake_logo.svg"), admRiverLakeDest, true)
	if err != nil {
		return fmt.Errorf("could not move ADM_riverlake logos: %w", err)
	}

	return nil
}

// runSpacek40Cmd runs a spacek40 command with the given args
func runSpacek40Cmd(args []string) (string, error) {
	if Verbose {
		fmt.Println("Running: spacek40 " + strings.Join(args, " "))
	}

	cmd := exec.Command("spacek40", args...)
	cmd.Dir = TempDir
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf(
			"Error running spacek40 command: %w\nCMD: %s\nSTDOUT: %s",
			err,
			"spacek40 "+strings.Join(args, " "),
			string(stdout),
		)
	}

	return string(stdout), nil

}

// runGrepCmd runs a grep command with the given args
func runGrepCmd(args []string) (string, error) {
	cmd := exec.Command("grep", args...)
	cmd.Dir = TempDir
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf("error running spacek40 command %w", err)
	}

	return string(stdout), nil
}

// runCmd runs a shell command
func runCmd(cmd_ []string) (string, error) {
	if Verbose {
		fmt.Println("Running: " + strings.Join(cmd_, " "))
	}

	cmd := exec.Command("bash", "-c", strings.Join(cmd_, " "))
	cmd.Dir = TempDir
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf("error running generic command %w", err)
	}

	return string(stdout), nil
}

// Writes a file with the given data and path
func recordOutput(data, fileAbsPath string) error {
	file, err := os.Create(fileAbsPath)
	if err != nil {
		return fmt.Errorf("failed to record output: %w", err)
	}
	defer file.Close()

	_, err = file.Write([]byte(data))
	outputFiles = append(outputFiles, fileAbsPath)
	if err != nil {
		return fmt.Errorf("failed to record output: %w", err)
	}

	return nil
}

// moveFile moves files from the source to the destination path.
// Optionally recording the paths into the global output files for later use.
func moveFile(sourcePath, destPath string, record bool) error {
	inputFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	tmpPath := destPath + "-" + randomString(20)
	outputFile, err := os.Create(tmpPath)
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

	err = os.Rename(tmpPath, destPath)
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
	basePath := filepath.Join(TempDir, "full_logos", bI.Identifier())
	out := []string{}
	out = append(out, basePath+".svg_ADM_riverlake_logo.svg")
	out = append(out, basePath+".svg_ADM_background_corrected_riverlake_logo.svg")
	out = append(out, basePath+".svg_ADM_logo.svg")
	out = append(out, basePath+".svg")

	return out
}

// findFileBySuffix searches for files listed on the outputFiles record
func findFileBySuffix(suffix string) string {
	fileIdx := slices.IndexFunc(outputFiles, func(s string) bool { return strings.HasSuffix(s, suffix) })
	return outputFiles[fileIdx]
}

// pruneSvg removes all elements of the svg save for the one passed through svgGroup and crops it to the width
// and height provided and places the file on the destPath.
func pruneSvg(sourcePath, svgGroup, destPath string, trim bool) (string, error) {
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

	if trim {
		err = trimWhiteSpaceSvg(destPath)
		if err != nil {
			return "", err
		}
	}

	return destPath, nil
}

// trimeWhiteSpaceSvg trims the svg in a given path and then returns the svg with the white space cropped out.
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

func VerifyBaseInputFiles(bI *batch.BInfo) error {
	if !fileExists(bI.BakPath()) {
		return fmt.Errorf("file %s does not exist", bI.BakPath())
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

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}
	return string(b)
}

func CreateTmpDir() (string, error) {
	path, err := os.MkdirTemp(RootDir, "tmp-"+randomString(35))
	if err != nil {
		return "", err
	}
	return path, nil
}
