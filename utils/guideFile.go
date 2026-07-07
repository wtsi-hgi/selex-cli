package utils

import (
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
)

func ReadGuideFile(guidePath, baseName string) [][]string {
	path := filepath.Join(guidePath, baseName+".txt")
	file, _ := os.Open(path)
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t' // Set the delimiter to tab

	guideMap := make([][]string, 0)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		guideMap = append(guideMap, record)
	}

	return guideMap
}
