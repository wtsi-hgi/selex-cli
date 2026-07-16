package guide

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const guideExtension = ".txt"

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

type Parser struct {
	guideDir string
}

func New(guideDir string) (*Parser, error) {
	if _, err := os.Stat(guideDir); err != nil {
		return nil, err
	}

	return &Parser{guideDir: guideDir}, nil
}

type Guide struct {
	MotifColumns int
	table        [][]string
}

func (p *Parser) Parse(name string) (*Guide, error) {
	path := filepath.Join(p.guideDir, name+guideExtension)
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'

	guide := &Guide{}
	guide.table = make([][]string, 0)

	cols := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		guide.table = append(guide.table, record)
		if !strings.HasPrefix(record[0], "GROUP") {
			if cols == 0 {
				cols = len(record) // Length of header
			} else if len(record) > cols {
				return nil, fmt.Errorf("Column count mismatch")
			}
		}
	}

	// Determine number of motif columns
	guide.MotifColumns = 1
	if !strings.HasPrefix(guide.table[0][0], "GROUP") {
		if len(guide.table[0]) >= 20 {
			guide.MotifColumns = 2
		}
		if len(guide.table[0]) >= 30 {
			guide.MotifColumns = 3
		}
	}

	return guide, nil
}
