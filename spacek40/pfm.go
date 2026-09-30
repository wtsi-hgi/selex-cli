package spacek40

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"strconv"
)

// PFM runs the sequence of actions to generate the PFM, trim it and then generate the logos of it
func PFM(bI *batch.BInfo) error {
	basePath := filepath.Join(TempDir, "pfm", bI.Identifier())
	err := os.MkdirAll(filepath.Dir(basePath), os.ModePerm)
	if err != nil {
		return err
	}

	args := []string{
		"One.Hit......[ACGTU]",
		findFileBySuffix(".spacek40output"),
	}

	stdout, err := runGrepCmd(args)
	if err != nil {
		return err
	}

	pfmPath := basePath + ".pfm"
	err = recordOutput(stdout, pfmPath)
	if err != nil {
		return err
	}

	shortPfmPath := basePath + "_short.pfm"
	err = TrimPfm(pfmPath, shortPfmPath, bI.Seed)
	if err != nil {
		return fmt.Errorf("could not trim pfm file: %w", err)
	}

	args = []string{
		"--logo",
		"-path",
		"-noname",
		"-nocall",
		"-outname=" + basePath,
		shortPfmPath,
	}

	_, err = runSpacek40Cmd(args)
	if err != nil {
		return err
	}

	outputFiles = append(outputFiles, pfmPath, shortPfmPath, shortPfmPath+".png")

	err = pfmHandleOutput()
	if err != nil {
		return err
	}

	return nil
}

// TrimPfm reads the pfm from the initial path and trims it according to the length of the provided seed.
// The output is then saved to the shortPfmPath
func TrimPfm(pfmPath, shortPfmPath, seed string) error {
	pfmFile, err := os.Open(pfmPath)
	if err != nil {
		return err
	}
	defer pfmFile.Close()

	shortPfmFile, err := os.Create(shortPfmPath)
	if err != nil {
		return err
	}
	defer shortPfmFile.Close()

	reader := csv.NewReader(pfmFile)
	reader.FieldsPerRecord = -1
	reader.Comma = '\t'

	writer := csv.NewWriter(shortPfmFile)
	writer.Comma = '\t'
	for {
		record, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("could not read pfm file: %w", err)
		}
		record = record[12 : 12+len(seed)]

		for idx, col := range record {
			if col == "-nan" {
				record[idx] = strconv.Itoa(0)
				continue
			}
			parsed, err := strconv.Atoi(col)
			if err != nil {
				return err
			}
			if parsed < 0 {
				record[idx] = strconv.Itoa(0)
			}
		}
		err = writer.Write(record)
		if err != nil {
			return fmt.Errorf("could not write to pfm file: %w", err)
		}
	}
	writer.Flush()
	if err == io.EOF {
		return nil
	}
	return err
}

// pfmToPhp moves the pfm files to the Php file structure
func pfmHandleOutput() error {
	shortPfmLogo := findFileBySuffix("_short.pfm.png")
	shortPfmFile := findFileBySuffix("_short.pfm")

	var shortPfmLogoDest string
	var shortPfmFileDest string
	switch OutputMode {
	case Directory:
		shortPfmLogoDest = filepath.Join(RootDir, filepath.Base(shortPfmLogo))
		shortPfmFileDest = filepath.Join(RootDir, filepath.Base(shortPfmFile))
	case Php:
		shortPfmLogoDest = filepath.Join(RootDir, "png", "shortpfm", filepath.Base(shortPfmLogo))
		shortPfmFileDest = filepath.Join(RootDir, "pfm", "shortspacek", filepath.Base(shortPfmFile))
	}

	err := moveFile(shortPfmLogo, shortPfmLogoDest, true)
	if err != nil {
		return fmt.Errorf("could not move pfm output to output dir: %w", err)
	}

	err = moveFile(shortPfmFile, shortPfmFileDest, true)
	if err != nil {
		return fmt.Errorf("could not move pfm output to output dir: %w", err)
	}
	return nil
}
