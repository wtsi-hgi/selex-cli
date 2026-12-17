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
func (sk40 *Client) PFM(bI *batch.BInfo) error {
	basePath := filepath.Join(sk40.TempDir, "pfm", bI.Identifier())
	err := os.MkdirAll(filepath.Dir(basePath), os.ModePerm)
	if err != nil {
		return err
	}

	args := []string{
		"grep",
		"One.Hit......[ACGTU]",
		sk40.findFileBySuffix(spacek40output),
	}

	stdout, err := runCmd(args, sk40.TempDir)
	if err != nil {
		return err
	}

	pfmPath := basePath + ".pfm"
	err = sk40.recordOutput(stdout, pfmPath)
	if err != nil {
		return err
	}

	shortPfmPath := basePath + trimmedPfm
	err = sk40.trimPfm(pfmPath, shortPfmPath, bI.Seed)
	if err != nil {
		return fmt.Errorf("could not trim pfm file: %w", err)
	}

	args = []string{
		"spacek40",
		"--logo",
		"-path",
		"-noname",
		"-nocall",
		"-outname=" + basePath,
		shortPfmPath,
	}

	_, err = runCmd(args, sk40.TempDir)
	if err != nil {
		return err
	}

	sk40.outputFiles = append(sk40.outputFiles, pfmPath, shortPfmPath, shortPfmPath+".png")

	err = sk40.pfmHandleOutput()
	if err != nil {
		return err
	}

	return nil
}

// trimPfm reads the pfm from the initial path and trims it according to the length of the provided seed.
// The output is then saved to the shortPfmPath
func (sk40 *Client) trimPfm(pfmPath, shortPfmPath, seed string) error {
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
		if len(record) < 12 || len(record) < len(seed)+12 {
			return fmt.Errorf("invalid pfm file. Not enough columns for given seed")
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
	if writer.Error() != nil {
		return fmt.Errorf("could not write to pfm file: %w", writer.Error())
	}
	if err == io.EOF {
		return nil
	}
	return err
}

// pfmToPhp moves the pfm files to the Php file structure
func (sk40 *Client) pfmHandleOutput() error {
	shortPfmLogo := sk40.findFileBySuffix(trimmedPfmLogo)
	shortPfmFile := sk40.findFileBySuffix(trimmedPfm)

	var shortPfmLogoDest string
	var shortPfmFileDest string
	switch sk40.OutputMode {
	case Directory:
		shortPfmLogoDest = filepath.Join(sk40.RootDir, filepath.Base(shortPfmLogo))
		shortPfmFileDest = filepath.Join(sk40.RootDir, filepath.Base(shortPfmFile))
	case Php:
		shortPfmLogoDest = filepath.Join(sk40.RootDir, "png", "shortpfm", filepath.Base(shortPfmLogo))
		shortPfmFileDest = filepath.Join(sk40.RootDir, "pfm", "shortspacek", filepath.Base(shortPfmFile))
	}

	err := sk40.moveFile(shortPfmLogo, shortPfmLogoDest)
	if err != nil {
		return fmt.Errorf("could not move pfm output to output dir: %w", err)
	}

	err = sk40.moveFile(shortPfmFile, shortPfmFileDest)
	if err != nil {
		return fmt.Errorf("could not move pfm output to output dir: %w", err)
	}
	return nil
}
