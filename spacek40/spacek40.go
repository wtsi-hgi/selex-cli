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

var outputMode = directory
var rootDir string
var outputFiles []string
var TempDir string

type outMode int

const (
	directory outMode = iota
	php
)

// SetOutputPhpMode changes the outputMode and rootDir globals to the paths provided
func SetOutputPhpMode(phpRootDir string) {
	outputMode = php
	rootDir = phpRootDir
}

// SetOutputDirectoryMode changes the outputMode and rootDir globals to the paths provided
func SetOutputDirectoryMode(dir string) {
	outputMode = directory
	rootDir = dir
}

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
		return err
	}

	stdoutPath := outputPath + ".spacek40output"
	err = recordOutput(stdout, stdoutPath)
	if err != nil {
		return err
	}

	for _, out := range fullLogosOutputFiles(bI) {
		outputFiles = append(outputFiles, out)
	}

	if outputMode == php {
		err = fullLogosToPhp(bI)
		if err != nil {
			return err
		}
	}

	return nil
}

// fullLogosToPhp moves files to the php file structure
func fullLogosToPhp(bI *batch.BInfo) error {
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
	oneHitLogo, err := pruneSvg(logoFile, "group4", destPath)
	if err != nil {
		return err
	}

	err = moveFile(oneHitLogo, filepath.Join(rootDir, "png", "onehit", filepath.Base(oneHitLogo)), true)
	if err != nil {
		return err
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
	dinucFile, err := pruneSvg(logoFile, "group_Dinucleotide_dependencies", destPath)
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
		findFileBySuffix("_ADM_riverlake_logo.svg"),
		filepath.Join(rootDir, "png", "ADM_riverlake", bI.Identifier()+"_ADM_riverlake_logo.svg"),
		true,
	)

	return nil
}

// runSpacek40Cmd runs a spacek40 command with the given args
func runSpacek40Cmd(args []string) (string, error) {
	fmt.Println("Running: spacek40 " + strings.Join(args, " "))

	cmd := exec.Command("spacek40", args...)
	cmd.Dir = rootDir
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf("Error running spacek40 command: %v\nSTDOUT:\n%v", err, string(stdout))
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
	file, err := os.Create(fileAbsPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write([]byte(data))
	outputFiles = append(outputFiles, fileAbsPath)
	return err
}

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

func CreateTmpDir() (string, error) {
	//TODO: Revert to creating a dir once wr bugs are fixed
	tempDir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	TempDir = tempDir
	return TempDir, err
}

func CreateSubTmpDir(path, name string) (string, error) {
	//TODO: Revert to creating a subdir once wr bugs are fixed
	path, err := os.Getwd()
	if err != nil {
		return "", err
	}

	TempDir = filepath.Join(path, name)
	err = os.MkdirAll(TempDir, 0755)
	return TempDir, err
}

func DeleteTempDir(path string) error {
	return os.RemoveAll(path)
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
