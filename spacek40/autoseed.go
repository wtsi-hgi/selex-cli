package spacek40

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"selex-cli/batch"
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

// AutoSeed runs the sequence of actions to find possible seeds and then generate the logos file detailing each one.
func AutoSeed(bI *batch.BInfo, overwrite bool) error {
	outBaseName := outputBaseName(bI)
	rawLogosInputSvg := filepath.Join(TempDir, outBaseName+".svg")

	var destPath string
	switch OutputMode {
	case Directory:
		destPath = filepath.Join(RootDir, outBaseName+".svg")
	case Php:
		destPath = filepath.Join(RootDir, "svg", "totalauto_logos", outBaseName+"_logos.svg")
	default:
		return fmt.Errorf("invalid ouput mode: %w", OutputMode)
	}

	if fileExists(destPath) && !overwrite {
		return nil
	}

	seeds, err := autoSeedGeneration(bI, minSeedLen, maxSeedLen, logoNumberCutoff)

	// Create output SVG
	outputSvg := etree.NewDocument()
	var outputSvgRoot *etree.Element

	logoSvgPosition := 0
	groupPresent := false
	for _, seed := range seeds {

		_, err = runSpacek40Cmd([]string{
			"--f",
			"-nocall",
			"-m=" + multiNomial,
			"-" + bI.KmerStrSize() + "N",
			"-outname=" + rawLogosInputSvg,
			bI.BakFile(),
			bI.SigFile(),
			seed,
			"100000",
		})
		if err != nil {
			return fmt.Errorf("error running spacek40 on found seed autoseed output: %w", err)
		}

		inputLogosSvg := etree.NewDocument()
		err = inputLogosSvg.ReadFromFile(rawLogosInputSvg)
		if err != nil {
			return fmt.Errorf("error reading logos svg output: %w", err)
		}
		inputLogosSvgRoot := inputLogosSvg.Root()
		if outputSvgRoot == nil {
			outputSvgRoot = outputSvg.CreateElement(inputLogosSvgRoot.FullTag())
			outputSvgRoot.Attr = inputLogosSvgRoot.Attr
		}

		for _, elem := range inputLogosSvgRoot.ChildElements() {
			if elem.SelectAttrValue("id", "nil") == "group3" {
				elem.SelectAttr("transform").Value = "translate(0," + strconv.Itoa(logoSvgPosition) + ")"
				textElem := elem.ChildElements()[len(elem.ChildElements())-1]
				textElem.SetText(seed + " - " + textElem.Text())

				outputSvgRoot.AddChild(elem)
				groupPresent = true
				break
			}
		}
		logoSvgPosition += 110
	}

	if !groupPresent {
		return nil
	}

	svgPath := filepath.Join(TempDir, bI.Identifier()+".svg")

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

	err = moveFile(svgPath, destPath, true)
	if err != nil {
		return fmt.Errorf("error writing autoseed output svg file: %w", err)
	}

	return nil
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
func AutoSeedGen(bI *batch.BInfo) error {
	seeds, err := autoSeedGeneration(bI, minSeedLen, maxSeedLen, 1)
	if err != nil {
		return err
	}

	fmt.Println("Seed discovered:")
	fmt.Println(bI.Identifier() + ":" + seeds[0])

	return nil
}

// AutoSeedGenJoin handles the joining of all AutoSeedGen outputs. It will then write the outputs onto the same or new batch file.
func AutoSeedGenJoin(b *batch.Batch, autoSeedOutputs []string, batchDir string, overwrite bool) error {
	seeds := make(map[string]string)
	for _, asOutput := range autoSeedOutputs {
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

		fmt.Println(info, " -> New Seed:", seeds[info.Identifier()])
		err = info.SetSeed(seeds[info.Identifier()])
		if err != nil {
			return err
		}
	}

	var outPath string
	if overwrite {
		outPath = filepath.Join(TempDir, b.Name+batch.BatchFileExtension)
	} else {
		outPath = filepath.Join(TempDir, b.Name+"-autogen"+batch.BatchFileExtension)
	}

	err := b.WriteTo(outPath)
	if err != nil {
		return fmt.Errorf("error writing autoseed batch outputs: %w", err)
	}

	err = moveFile(outPath, filepath.Join(batchDir, filepath.Base(outPath)), true)
	if err != nil {
		return fmt.Errorf("error writing autoseed batch file: %w", err)
	}

	return nil
}

// autoSeedGeneration uses spacek40 to return a list of candidate seeds for a given batch row/
func autoSeedGeneration(bI *batch.BInfo, minLength, maxLength, seedNum int) ([]string, error) {
	outBaseName := outputBaseName(bI)
	rawLogosInputSvg := filepath.Join(TempDir, outBaseName+".svg")

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-longer=" + lengthCutoff,
		"-outname=" + rawLogosInputSvg,
		bI.BakFile(),
		bI.SigFile(),
		strconv.Itoa(minLength),
		strconv.Itoa(maxLength),
		localMaxCutoff,
	}

	out, err := runSpacek40Cmd(args)
	if err != nil {
		return nil, fmt.Errorf("error running cmd 1 autoseed: %w", err)
	}

	cmd1OutputPath := filepath.Join(TempDir, bI.Identifier()+".spacek40AutoSeedGenerator")
	err = recordOutput(out, cmd1OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 1 autoseed output: %w", err)
	}

	fmt.Println("Step 1 done")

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
	})
	if err != nil {
		return nil, fmt.Errorf("error running cmd 2 autoseed output: %w", err)
	}

	cmd2OutputName := strings.Join([]string{
		outBaseName,
		"current_local_max_seeds.tmp",
	}, "_")

	cmd2OutputPath := filepath.Join(TempDir, cmd2OutputName)
	err = recordOutput(out, cmd2OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 2 autoseed output: %w", err)
	}
	fmt.Println("Step 2 Done")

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

		seed := record[seedFields]
		seed = strings.Replace(seed, "n", "N", -1)
		seeds = append(seeds, seed)
	}

	return seeds, nil
}
