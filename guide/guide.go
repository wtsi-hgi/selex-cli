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

// Parser is responsible for parsing guide files in a given directory.
type Parser struct {
	guideDir string
}

// New creates a new Parser for the given guide directory.
func New(guideDir string) (*Parser, error) {
	if _, err := os.Stat(guideDir); err != nil {
		return nil, err
	}

	return &Parser{guideDir: guideDir}, nil
}

// Parse reads and parses the guide file with the given name, assuming it is
// located in the parser's guide directory and has the .txt extension.
func (p *Parser) Parse(name string) (*Guide, error) {
	path := p.guidePath(name)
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

	guide.calculateMotifColumns()

	return guide, nil
}

// guidePath joins the name given with the guide path stored on the parser.
func (p *Parser) guidePath(name string) string {
	return filepath.Join(p.guideDir, name+guideExtension)
}

// Guide represents the parsed content of a guide file, including the number of
// motif columns and the table data.
type Guide struct {
	MotifColumns int
	table        [][]string
}

// calculateMotifColumns determines number of motif columns.
func (g *Guide) calculateMotifColumns() {
	g.MotifColumns = 1
	if !strings.HasPrefix(g.table[0][0], "GROUP") {
		if len(g.table[0]) >= 20 {
			g.MotifColumns = 2
		}
		if len(g.table[0]) >= 30 {
			g.MotifColumns = 3
		}
	}
}
