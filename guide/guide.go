package guide

import (
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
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

	guide := NewGuide()

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		err = guide.ParseRow(record)
		if err != nil {
			return nil, err
		}
	}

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
	headerParsed bool
}

// NewGuide creates a new Guide instance with default values.
func NewGuide() *Guide {
	return &Guide{
		MotifColumns: 1,
		table:        make([][]string, 0),
	}
}

func (g *Guide) ParseRow(row []string) error {
	g.calculateMotifColumns(row)

	if row[0] == "GROUP" {
		g.headerParsed = true
		return nil
	}

	g.table = append(g.table, row)

	return nil
}

// calculateMotifColumns determines number of motif columns.
func (g *Guide) calculateMotifColumns(header []string) {
	if g.headerParsed {
		return
	}

	if header[0] == "GROUP" {
		return
	}

	if len(header) >= 20 {
		g.MotifColumns = 2
	} else if len(header) >= 30 {
		g.MotifColumns = 3
	}
}
