package spacek40

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"slices"
	"strconv"
	"strings"

	"github.com/beevik/etree"
)

const (
	multiNomial      = "1"
	minSeedLen       = 10
	maxSeedLen       = 10
	lengthCutoff     = "0.35"
	localMaxCutoff   = "50"
	logoNumberCutoff = 100
	iupacCutoff      = "-"
	seedFields       = 5
)

// AutoSeedGenFork carries out the initial seed discovery and returns a sorted by value list of seeds
func (sk40 *Client) AutoSeedGenFork(bI *batch.BInfo, overwrite bool) ([]string, error) {
	destPath, err := sk40.autoSeedDestPath(bI)
	if err != nil {
		return nil, err
	}
	if fileExists(destPath) && !overwrite {
		return nil, nil
	}

	seeds, err := sk40.autoSeedGeneration(bI, minSeedLen, maxSeedLen, logoNumberCutoff)
	if err != nil {
		return nil, err
	}

	log.Printf("Found %d seeds.\n", len(seeds))

	return seeds, nil
}

func (sk40 *Client) AutoSeedStep(bI *batch.BInfo, id string) error {
	idS, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("error converting id to int: %w", err)
	}
	fullLogosOutput := filepath.Join(sk40.TempDir, id+".svg")

	_, err = runCmd([]string{
		"spacek40",
		"--f",
		"-nocall",
		"-m=" + multiNomial,
		"-" + bI.KmerStrSize() + "N",
		"-outname=" + fullLogosOutput,
		bI.BakFile(),
		bI.SigFile(),
		bI.Seed,
		"100000",
	}, sk40.TempDir)
	if err != nil {
		return fmt.Errorf("error running spacek40 on found seed autoseed output: %w", err)
	}

	inputLogosSvg := etree.NewDocument()
	err = inputLogosSvg.ReadFromFile(fullLogosOutput)
	if err != nil {
		return fmt.Errorf("error reading logos svg output: %w", err)
	}
	inputLogosSvgRoot := inputLogosSvg.Root()

	for _, elem := range inputLogosSvgRoot.ChildElements() {
		if elem.SelectAttrValue("id", "nil") == "group3" {
			if len(elem.Child) == 0 {
				return errors.New("error no group3 on svg output")
			}

			elem.SelectAttr("transform").Value = "translate(0," + strconv.Itoa(idS*110) + ")"
			textElem := elem.ChildElements()[len(elem.ChildElements())-1]
			textElem.SetText(bI.Seed + " - " + textElem.Text())
		} else {
			inputLogosSvgRoot.RemoveChild(elem)
		}
	}

	svgPath := filepath.Join(sk40.TempDir, id+".svg")
	destPath := filepath.Join(sk40.RootDir, filepath.Base(svgPath))

	file, err := os.Create(svgPath)
	if err != nil {
		return fmt.Errorf("could not create autoseed output svg file: %w", err)
	}
	defer file.Close()

	data, err := inputLogosSvg.WriteToBytes()
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg data: %w", err)
	}

	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg file: %w", err)
	}

	err = sk40.moveFile(svgPath, destPath)
	if err != nil {
		return fmt.Errorf("error writing autoseed output svg file: %w", err)
	}

	return nil
}

func (sk40 *Client) AutoSeedJoin(bI *batch.BInfo, dir string) error {
	ls, err := filepath.Glob(filepath.Join(dir, "*.svg"))
	if err != nil {
		return err
	}
	var err2, err3 error
	slices.SortFunc(ls, func(a, b string) int {
		var ai, bi int
		a, b = filepath.Base(a), filepath.Base(b)
		a, b = a[:len(a)-4], b[:len(b)-4]
		ai, err2 = strconv.Atoi(a)
		bi, err3 = strconv.Atoi(b)
		return ai - bi
	})
	if err2 != nil {
		return fmt.Errorf("error converting svg files to ints: %w", err2)
	}
	if err3 != nil {
		return fmt.Errorf("error converting svg files to ints: %w", err3)
	}

	outputSvg := etree.NewDocument()
	var outputSvgRoot *etree.Element

	for _, path := range ls {
		log.Println("Joining: ", path)

		inputLogosSvg := etree.NewDocument()
		err = inputLogosSvg.ReadFromFile(path)
		if err != nil {
			return fmt.Errorf("error reading logos svg output: %w", err)
		}
		inputLogosSvgRoot := inputLogosSvg.Root()

		if outputSvgRoot == nil {
			outputSvgRoot = outputSvg.CreateElement(inputLogosSvgRoot.FullTag())
			outputSvgRoot.Attr = inputLogosSvgRoot.Attr
		}

		groupPresent := false

		for _, elem := range inputLogosSvgRoot.ChildElements() {
			if elem.SelectAttrValue("id", "nil") == "group3" {
				outputSvgRoot.AddChild(elem)
				groupPresent = true
				break
			}
		}

		if !groupPresent {
			return nil
		}
	}

	svgPath := filepath.Join(sk40.TempDir, bI.Identifier()+".svg")
	destPath, err := sk40.autoSeedDestPath(bI)
	if err != nil {
		return err
	}

	file, err := os.Create(svgPath)
	if err != nil {
		return fmt.Errorf("could not create autoseed output svg file: %w", err)
	}
	defer file.Close()

	data, err := outputSvg.WriteToBytes()
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg data: %w", err)
	}

	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg file: %w", err)
	}

	err = sk40.moveFile(svgPath, destPath)
	if err != nil {
		return fmt.Errorf("error writing autoseed output svg file: %w", err)
	}

	err = DeleteTmpDir(dir)
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) autoSeedDestPath(bI *batch.BInfo) (string, error) {
	outBaseName := outputBaseName(bI)
	var destPath string
	switch sk40.OutputMode {
	case Directory:
		destPath = filepath.Join(sk40.RootDir, outBaseName+".svg")
	case Php:
		destPath = filepath.Join(sk40.RootDir, "svg", "totalauto_logos", outBaseName+"_logos.svg")
	default:
		return "", fmt.Errorf("invalid ouput mode: %v", sk40.OutputMode)
	}

	return destPath, nil
}

func outputBaseName(bI *batch.BInfo) string {
	return strings.Join([]string{
		bI.SimpleIdentifier() + batch.SeqFileSuffix,
		multiNomial,
		strconv.Itoa(minSeedLen),
		strconv.Itoa(maxSeedLen),
		lengthCutoff,
		iupacCutoff,
		localMaxCutoff,
	}, "_")
}

// AutoSeedGen handles the generation of seeds for the autoSeedGen command.
func (sk40 *Client) AutoSeedGenStep(bI *batch.BInfo) (string, error) {
	seeds, err := sk40.autoSeedGeneration(bI, minSeedLen, maxSeedLen, 1)
	if err != nil {
		return "", err
	}

	if len(seeds) == 0 {
		return "", errors.New("could not find a seed for " + bI.Identifier())
	}
	err = sk40.recordOutput(bI.Identifier()+":"+seeds[0], filepath.Join(sk40.RootDir, bI.Identifier()+":"+seeds[0]+autoGenSeedStep))
	if err != nil {
		return "", err
	}

	return bI.Identifier() + ":" + seeds[0], nil
}

// AutoSeedGenJoin handles the joining of all AutoSeedGen outputs. It will then write the outputs onto the same or new batch file.
func (sk40 *Client) AutoSeedGenJoin(b *batch.Batch, dir string, batchDir string, overwrite bool) error {
	seeds := make(map[string]string)
	ls, err := filepath.Glob(filepath.Join(dir, "*"+autoGenSeedStep))
	if err != nil {
		return fmt.Errorf("could not list autoseed steps: %w", err)
	}

	for _, asOutput := range ls {
		asOutput = strings.TrimSuffix(asOutput, autoGenSeedStep)
		asOutput = filepath.Base(asOutput)
		discovered := strings.Split(asOutput, "\n")
		discovered = strings.Split(discovered[len(discovered)-1], ":")

		id, seed := discovered[0], discovered[1]
		seeds[id] = seed
	}

	for b.Rows() {
		info, err := b.Info()
		if err != nil {
			return err
		}

		log.Println(info, " -> New Seed:", seeds[info.Identifier()])
		err = info.SetSeed(seeds[info.Identifier()])
		if err != nil {
			return err
		}
	}

	var outPath string
	if overwrite {
		outPath = filepath.Join(sk40.TempDir, b.Name+batch.BatchFileExtension)
	} else {
		outPath = filepath.Join(sk40.TempDir, b.Name+"-autogen"+batch.BatchFileExtension)
	}

	err = b.WriteTo(outPath)
	if err != nil {
		return fmt.Errorf("error writing autoseed batch outputs: %w", err)
	}

	err = sk40.moveFile(outPath, filepath.Join(batchDir, filepath.Base(outPath)))
	if err != nil {
		return fmt.Errorf("error writing autoseed batch file: %w", err)
	}

	err = DeleteTmpDir(dir)
	if err != nil {
		return err
	}

	return nil
}

// autoSeedGeneration uses spacek40 to return a list of candidate seeds for a given batch row/
func (sk40 *Client) autoSeedGeneration(bI *batch.BInfo, minLength, maxLength, seedNum int) ([]string, error) {
	outBaseName := outputBaseName(bI)
	rawLogosInputSvg := filepath.Join(sk40.TempDir, outBaseName+".svg")

	args := []string{
		"spacek40",
		"-" + bI.KmerStrSize() + "N",
		"-longer=" + lengthCutoff,
		"-outname=" + rawLogosInputSvg,
		bI.BakFile(),
		bI.SigFile(),
		strconv.Itoa(minLength),
		strconv.Itoa(maxLength),
		localMaxCutoff,
	}

	out, err := runCmd(args, sk40.TempDir)
	if err != nil {
		return nil, fmt.Errorf("error running cmd 1 autoseed: %w", err)
	}

	cmd1OutputPath := filepath.Join(sk40.TempDir, bI.Identifier()+".spacek40AutoSeedGenerator")
	err = sk40.recordOutput(out, cmd1OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 1 autoseed output: %w", err)
	}

	log.Println("Step 1 done: Initial Spacek40 output")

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
		strconv.Itoa(seedNum),
	}, sk40.TempDir)
	if err != nil {
		return nil, fmt.Errorf("error running cmd 2 autoseed output: %w", err)
	}

	cmd2OutputName := strings.Join([]string{
		outBaseName,
		"current_local_max_seeds.tmp",
	}, "_")

	cmd2OutputPath := filepath.Join(sk40.TempDir, cmd2OutputName)
	err = sk40.recordOutput(out, cmd2OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 2 autoseed output: %w", err)
	}

	log.Println("Step 2 Done: ")

	file, err := os.Open(cmd2OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error opening cmd 2 autoseed output: %w", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	csvReader.FieldsPerRecord = -1
	csvReader.Comma = '\t'

	var seeds []string

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("error reading seed record autoseed: %w", err)
		}

		if len(record) < seedFields {
			return nil, errors.New("seed record is too short")
		}
		seed := record[seedFields]
		seed = strings.Replace(seed, "n", "N", -1)
		seeds = append(seeds, seed)
	}

	return seeds, nil
}
