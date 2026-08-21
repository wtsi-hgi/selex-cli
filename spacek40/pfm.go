package spacek40

import (
	"encoding/csv"
	"io"
	"os"
	"strconv"
)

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
			return err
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
			return err
		}
	}
	writer.Flush()
	if err == io.EOF {
		return nil
	}
	return err
}
