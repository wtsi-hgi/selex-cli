package utils

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
)

func ReadGuideFile(guidePath, baseName string) [][]string {
	path := filepath.Join(guidePath, baseName+".txt")
	file, _ := os.Open(path)
	defer file.Close()

	reader := bufio.NewReader(file)
	tmp := ""
	line := make([]string, 0)
	guideMap := make([][]string, 0)
	for {
		r, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		char := string(r)

		switch char {
		case "\n":
			if len(tmp) > 0 {
				line = append(line, tmp)
				tmp = ""
			}
			guideMap = append(guideMap, line)
			line = make([]string, 0)
		case " ":
			if len(tmp) > 0 {
				line = append(line, tmp)
				tmp = ""
			}
			continue
		case "\t":
			if len(tmp) > 0 {
				line = append(line, tmp)
				tmp = ""
			}
			continue
		default:
			tmp = tmp + char
		}
	}

	return guideMap

}
