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

	guide, err := NewGuide(path)
	if err != nil {
		return nil, err
	}

	err = guide.ParseHeader()
	if err != nil {
		return nil, err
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
	file         *os.File
	reader       *csv.Reader
	motifIdx     int
	currentRow   []string
	err          error
}

// NewGuide creates a new Guide instance with default values.
func NewGuide(guidePath string) (*Guide, error) {
	file, err := os.Open(guidePath)
	if err != nil {
		return nil, err
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.Comma = '\t'

	return &Guide{
		MotifColumns: 1,
		table:        make([][]string, 0),
		file:         file,
		reader:       reader,
		motifIdx:     -1,
	}, nil
}

func (g *Guide) ParseHeader() error {
	g.Rows()
	g.calculateMotifColumns()

	if g.currentRow[0] == "GROUP" {
		g.headerParsed = true
		return nil
	}

	return nil
}

func (g *Guide) Rows() bool {
	record, err := g.reader.Read()
	if g.headerParsed {
		for err == nil && record[0] == "GROUP" {
			record, err = g.reader.Read()
		}
	}
	g.currentRow = record
	g.motifIdx = -1

	if err == io.EOF {
		return false
	} else if err != nil {
		g.err = err
	}
	return true
}

func (g *Guide) Motifs() bool {
	g.motifIdx++
	return g.motifIdx != g.MotifColumns
}

type gInfo struct {
	Name    string
	IType   string
	Barcode string
	Batch   string
	Seed    string
	Mul     string
	Cycle   string
	F1      string
	F2      string
	F3      string
}

func (g *Guide) Info() *gInfo {
	offset := g.motifIdx * 7

	var f1, f2, f3 string
	if len(g.currentRow) > 7+offset {
		f1 = g.currentRow[7+offset]
	}
	if len(g.currentRow) > 8+offset {
		f2 = g.currentRow[8+offset]
	}
	if len(g.currentRow) > 9+offset {
		f3 = g.currentRow[9+offset]
	}

	return &gInfo{
		Name:    g.currentRow[0+offset],
		IType:   g.currentRow[1+offset],
		Barcode: g.currentRow[2+offset],
		Batch:   g.currentRow[3+offset],
		Seed:    g.currentRow[4+offset],
		Mul:     g.currentRow[5+offset],
		Cycle:   g.currentRow[6+offset],
		F1:      f1,
		F2:      f2,
		F3:      f3,
	}
}

// calculateMotifColumns determines number of motif columns.
func (g *Guide) calculateMotifColumns() {
	if g.headerParsed {
		return
	}

	if g.currentRow[0] == "GROUP" {
		return
	}

	if len(g.currentRow) >= 20 {
		g.MotifColumns = 2
	} else if len(g.currentRow) >= 30 {
		g.MotifColumns = 3
	}
}

func (g *Guide) Close() {
	g.file.Close()
}
