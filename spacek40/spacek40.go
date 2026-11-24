package spacek40

import (
	"errors"
	"fmt"
	"io"
	"log"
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

type OutMode int

const (
	Directory OutMode = iota
	Php
)

const (
	Spacek40output    = ".sk40out"
	TrimmedPfm        = "_short.pfm"
	TrimmedPfmLogo    = TrimmedPfm + ".png"
	AutoGenSeedStep   = ".autogenseed"
	ExpObsKmerPlot    = ".expObsKmerPlot.png"
	KmerSpace         = ".kmerSpace"
	KmerSpaceFiltered = ".kmerSpaceFiltered"
	Sk40OutDinuc      = ".sk40KDOut"
	Sk40SCOut         = ".sk40SCOut"
	DinucGOut         = ".dinucGrepOut"
	KmerCount         = ".kmercount_outfile"
	KmerHeatmapPlot   = ".10mer_spacing.png"
	KmerHeatmapThumb  = ".10mer_spacing_s.png"
)

type Client struct {
	OutputMode  OutMode
	RootDir     string
	TempDir     string
	outputFiles []string
}

func New(outputMode OutMode, outputDir, tempDir string) (c *Client) {
	c = &Client{
		OutputMode:  outputMode,
		RootDir:     outputDir,
		TempDir:     tempDir,
		outputFiles: make([]string, 0),
	}
	return
}

// FullLogosCmd runs the sequence of actions to generate the logos, dinuc cropouts and the main logos output.
func (sk40 *Client) FullLogosCmd(bI *batch.BInfo, cutoff int) error {
	outputPath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier())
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

	stdout, err := runSpacek40Cmd(args, sk40.TempDir)
	if err != nil {
		return fmt.Errorf("could not run full_logos init cmd: %w", err)
	}

	stdoutPath := outputPath + Spacek40output
	err = sk40.recordOutput(stdout, stdoutPath)
	if err != nil {
		return fmt.Errorf("could not write full_logos output: %w", err)
	}

	for _, out := range sk40.fullLogosOutputFiles(bI) {
		sk40.outputFiles = append(sk40.outputFiles, out)
	}

	err = sk40.fullLogosHandleOutput(bI)
	if err != nil {
		return fmt.Errorf("could not handle full_logos output: %w", err)
	}

	return nil
}

// fullLogosHandleOutput moves files to the Php file structure
func (sk40 *Client) fullLogosHandleOutput(bI *batch.BInfo) error {
	logoFile := sk40.FindFileBySuffix(bI.Identifier() + ".svg")

	destPath := filepath.Join(
		sk40.TempDir,
		"full_logos",
		strings.Join([]string{
			bI.Identifier(),
			"one",
			"hit",
		}, "_"),
	)
	oneHitLogo, err := pruneSvg(logoFile, "group4", destPath, true, sk40.TempDir)
	if err != nil {
		return fmt.Errorf("could not prune one_hit logos: %w", err)
	}

	destPath = filepath.Join(
		sk40.TempDir,
		"full_logos",
		strings.Join([]string{
			bI.Identifier(),
			"dinucdep",
			"sub",
			"s",
		}, "_"),
	)
	dinucFile, err := pruneSvg(logoFile, "group_Dinucleotide_dependencies", destPath, true, sk40.TempDir)
	if err != nil {
		return fmt.Errorf("could not prune dinuc_dep logos: %w", err)
	}

	var oneHitLogoDest string
	var dinucFileDest string
	var logoFileDest string
	var admRiverLakeDest string
	var sk40Output string

	switch sk40.OutputMode {
	case Directory:
		oneHitLogoDest = filepath.Join(sk40.RootDir, filepath.Base(oneHitLogo))
		dinucFileDest = filepath.Join(sk40.RootDir, filepath.Base(dinucFile))
		logoFileDest = filepath.Join(sk40.RootDir, bI.Identifier()+".svg")
		admRiverLakeDest = filepath.Join(sk40.RootDir, bI.Identifier()+"_ADM_riverlake_logo.svg")
		sk40Output = filepath.Join(sk40.RootDir, filepath.Base(sk40.FindFileBySuffix(Spacek40output)))
	case Php:
		oneHitLogoDest = filepath.Join(sk40.RootDir, "png", "onehit", filepath.Base(oneHitLogo))
		dinucFileDest = filepath.Join(sk40.RootDir, "thum", "dinucdep_sub", filepath.Base(dinucFile))
		logoFileDest = filepath.Join(sk40.RootDir, "svg", "svg", bI.Identifier()+".svg")
		admRiverLakeDest = filepath.Join(sk40.RootDir, "png", "ADM_riverlake", bI.Identifier()+"_ADM_riverlake_logo.svg")
		sk40Output = filepath.Join(sk40.RootDir, "text", "spacek_log", filepath.Base(sk40.FindFileBySuffix(Spacek40output)))
	}

	err = sk40.moveFile(oneHitLogo, oneHitLogoDest)
	if err != nil {
		return fmt.Errorf("could not move one_hit logos: %w", err)
	}

	err = sk40.moveFile(dinucFile, dinucFileDest)
	if err != nil {
		return fmt.Errorf("could not move dinuc_dep logos: %w", err)
	}

	err = sk40.moveFile(logoFile, logoFileDest)
	if err != nil {
		return fmt.Errorf("could not move logos logos: %w", err)
	}

	err = sk40.moveFile(sk40.FindFileBySuffix("_ADM_riverlake_logo.svg"), admRiverLakeDest)
	if err != nil {
		return fmt.Errorf("could not move ADM_riverlake logos: %w", err)
	}

	err = sk40.moveFile(sk40.FindFileBySuffix(Spacek40output), sk40Output)
	if err != nil {
		return fmt.Errorf("could not move spacek40 output: %w", err)
	}

	return nil
}

// runSpacek40Cmd runs a spacek40 command with the given args
func runSpacek40Cmd(args []string, cwd string) (string, error) {
	log.Println("Running: spacek40 " + strings.Join(args, " "))

	cmd := exec.Command("spacek40", args...)
	cmd.Dir = cwd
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
func runGrepCmd(args []string, cwd string) (string, error) {
	cmd := exec.Command("grep", args...)
	cmd.Dir = cwd
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf("error running spacek40 command %w", err)
	}

	return string(stdout), nil
}

// runCmd runs a shell command
func runCmd(cmd_ []string, cwd string) (string, error) {
	log.Println("Running: " + strings.Join(cmd_, " "))

	cmd := exec.Command("bash", "-c", strings.Join(cmd_, " "))
	cmd.Dir = cwd
	stdout, err := cmd.Output()
	if err != nil {
		return string(stdout), fmt.Errorf("error running generic command %w", err)
	}

	return string(stdout), nil
}

// Writes a file with the given data and path
func (sk40 *Client) recordOutput(data, fileAbsPath string) error {
	file, err := os.Create(fileAbsPath)
	if err != nil {
		return fmt.Errorf("failed to record output: %w", err)
	}
	defer file.Close()

	_, err = file.Write([]byte(data))
	sk40.outputFiles = append(sk40.outputFiles, fileAbsPath)
	if err != nil {
		return fmt.Errorf("failed to record output: %w", err)
	}

	return nil
}

// moveFile moves files from the source to the destination path.
// Optionally recording the paths into the global output files for later use.
func (sk40 *Client) moveFile(sourcePath, destPath string) error {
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

	idx := slices.Index(sk40.outputFiles, sourcePath)
	if idx != -1 {
		sk40.outputFiles = slices.Delete(sk40.outputFiles, idx, idx+1)
	}
	sk40.outputFiles = append(sk40.outputFiles, destPath)
	return nil
}

func (sk40 *Client) copyFile(sourcePath, destPath string) error {
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return err
	}

	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	if err != nil {
		return err
	}
	return nil
}

// fullLogosOutputFiles returns the list of files generated by the full logos command
func (sk40 *Client) fullLogosOutputFiles(bI *batch.BInfo) []string {
	basePath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier())
	out := []string{}
	out = append(out, basePath+".svg_ADM_riverlake_logo.svg")
	out = append(out, basePath+".svg_ADM_background_corrected_riverlake_logo.svg")
	out = append(out, basePath+".svg_ADM_logo.svg")
	out = append(out, basePath+".svg")

	return out
}

// FindFileBySuffix searches for files listed on the sk40.outputFiles record
func (sk40 *Client) FindFileBySuffix(suffix string) string {
	fileIdx := slices.IndexFunc(sk40.outputFiles, func(s string) bool { return strings.HasSuffix(s, suffix) })
	return sk40.outputFiles[fileIdx]
}

// pruneSvg removes all elements of the svg save for the one passed through svgGroup and crops it to the width
// and height provided and places the file on the destPath.
func pruneSvg(sourcePath, svgGroup, destPath string, trim bool, cwd string) (string, error) {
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
		err = trimWhiteSpaceSvg(destPath, cwd)
		if err != nil {
			return "", err
		}
	}

	return destPath, nil
}

// trimeWhiteSpaceSvg trims the svg in a given path and then returns the svg with the white space cropped out.
func trimWhiteSpaceSvg(path string, cwd string) error {
	pngPath := filepath.Join(filepath.Dir(path), baseName(path)+".png")
	_, err := runCmd([]string{
		"convert",
		path,
		"-trim",
		pngPath,
	}, cwd)

	stdout, err := runCmd([]string{
		"identify",
		pngPath,
		"| grep",
		"-Eo",
		"' [0-9]+x[0-9]+ '",
	}, cwd)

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

func (sk40 *Client) CreateTmpDir() (string, error) {
	path, err := os.MkdirTemp(sk40.RootDir, "tmp-"+randomString(35))
	if err != nil {
		return "", err
	}
	return path, nil
}

func DeleteTmpDir(path string) error {
	log.Println("CLEANING:", path)
	if !strings.Contains(filepath.Base(path), "tmp") {
		return errors.New("failed to clean tmp dir: " + path + " does not look like a tmp directory")
	}

	err := os.RemoveAll(path)
	if err != nil {
		return fmt.Errorf("error removing tmp dir %s: %w", path, err)
	}

	return nil
}

func (sk40 *Client) AddFile(path string) {
	sk40.outputFiles = append(sk40.outputFiles, path)
}
