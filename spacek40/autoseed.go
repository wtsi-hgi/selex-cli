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
	"github.com/kr/fs"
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

// AutoSeed runs the sequence of actions to find possible seeds and then generate the logos file detailing each one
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
		return fmt.Errorf("invalid ouput mode: %v", OutputMode)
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
			return fmt.Errorf("error running spacek40 on found seed autoseed output: %v", err)
		}

		inputLogosSvg := etree.NewDocument()
		err = inputLogosSvg.ReadFromFile(rawLogosInputSvg)
		if err != nil {
			return fmt.Errorf("error reading logos svg output: %v", err)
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
		return fmt.Errorf("could not create autoseed output svg file: %v", err)
	}
	defer file.Close()

	data, err := outputSvg.WriteToBytes()
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg data: %v", err)
	}

	_, err = file.Write(data)
	if err != nil {
		return fmt.Errorf("could not write autoseed output svg file: %v", err)
	}

	err = moveFile(svgPath, destPath, true)
	if err != nil {
		return fmt.Errorf("error writing autoseed output svg file: %v", err)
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

func AutoSeedGen(bI *batch.BInfo, tmpPath string) error {
	seeds, err := autoSeedGeneration(bI, minSeedLen, maxSeedLen, 1)
	if err != nil {
		return err
	}

	err = recordOutput(seeds[0], filepath.Join(tmpPath, bI.Identifier()+".autoGenSeed"))
	if err != nil {
		return err
	}

	return nil
}

func AutoSeedJoin(batch *batch.Batch, path string) error {
	var files []string
	w := fs.Walk(path)
	for w.Step() {
		f, err := os.Stat(w.Path())
		if err != nil {
			return fmt.Errorf("failed to check path: %v", err)
		}
		if f.Mode().IsDir() {
			continue
		}
		files = append(files, w.Path())
	}

	seeds := make(map[string]string)
	for _, f := range files {
		id := filepath.Base(strings.Split(f, ".")[0])

		seed, err := os.ReadFile(f)
		if err != nil {
			return fmt.Errorf("failed to read autogen file: %v", err)
		}

		seeds[id] = string(seed)
	}

	err := os.RemoveAll(path)
	if err != nil {
		return fmt.Errorf("failed to delete autogen tmp dir %v", err)
	}

	for batch.Rows() {
		info, err := batch.Info()
		if err != nil {
			return err
		}

		fmt.Println(info, " -> New Seed:", seeds[info.Identifier()])
		err = info.SetSeed(seeds[info.Identifier()])
		if err != nil {
			return err
		}
	}

	return nil
}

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
		return nil, fmt.Errorf("error running cmd 1 autoseed: %v", err)
	}

	cmd1OutputPath := filepath.Join(TempDir, bI.Identifier()+".spacek40AutoSeedGenerator")
	err = recordOutput(out, cmd1OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 1 autoseed output: %v", err)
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
		return nil, fmt.Errorf("error running cmd 2 autoseed output: %v", err)
	}

	cmd2OutputName := strings.Join([]string{
		outBaseName,
		"current_local_max_seeds.tmp",
	}, "_")

	cmd2OutputPath := filepath.Join(TempDir, cmd2OutputName)
	err = recordOutput(out, cmd2OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error writing cmd 2 autoseed output: %v", err)
	}
	fmt.Println("Step 2 Done")

	file, err := os.Open(cmd2OutputPath)
	if err != nil {
		return nil, fmt.Errorf("error opening cmd 2 autoseed output: %v", err)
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
			return nil, fmt.Errorf("error reading seed record autoseed: %v", err)
		}

		seed := record[seedFields]
		seed = strings.Replace(seed, "n", "N", -1)
		seeds = append(seeds, seed)
	}

	return seeds, nil
}
