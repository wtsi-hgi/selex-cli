package utils

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func ReadGuideFile(guidePath, baseName string) {
	path := filepath.Join(guidePath, baseName+".txt")
	file, _ := os.Open(path)
	defer file.Close()

	reader := bufio.NewReader(file)
	tmp := ""
	line := make([]string, 0)
	lines := make([][]string, 0)
	for {
		r, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		char := string(r)

		switch char {
		case "\n":
			line = append(line, tmp)
			lines = append(lines, line)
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

	fmt.Println(lines)

}
