package guide

import (
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	GuideFileExtension = ".txt"
	SeqFileSuffix      = "_sig.seq"
	UniqueFileSuffix   = "u" + SeqFileSuffix
)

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
	return filepath.Join(p.guideDir, name+GuideFileExtension)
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
	Err          error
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

// parseCycle returns the corresponding sigCycle and bakCycle.
func parseCycle(cycle string) (*string, *string, *bool, error) {
	var sigCycle, bakCycle string
	var uniqueFlag bool

	if strings.Contains(cycle, "u") {
		cycle = strings.Replace(cycle, "u", "", -1)
		uniqueFlag = true
	}

	if strings.Contains(cycle, "b") {
		cycleTmp := strings.Split(cycle, "b")
		sigCycle = cycleTmp[0]
		bakCycle = cycleTmp[1]
	} else {
		sigCycle = cycle

		intCycle, err := strconv.Atoi(cycle)
		if err != nil {
			return nil, nil, nil, err
		}

		bakCycle = strconv.Itoa(intCycle - 1)
	}

	return &sigCycle, &bakCycle, &uniqueFlag, nil
}

// Rows advance the currentRow and returns true as long as there are rows to read.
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
		g.Err = err
	}

	return true
}

// Motifs returns true as long as there's available motifs on a row.
func (g *Guide) Motifs() bool {
	g.motifIdx++

	return g.motifIdx != g.MotifColumns
}

type GInfo struct {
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

	sigCycle string
	bakCycle string

	unique bool
}

// Info parses the current Row.
func (g *Guide) Info() (*GInfo, error) {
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

	info := &GInfo{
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

	err := info.SetCycle(info.Cycle)
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (gI *GInfo) SetCycle(cycle string) error {
	sigCycle, bakCycle, unique, err := parseCycle(cycle)
	if err != nil {
		return err
	}

	gI.sigCycle = *sigCycle
	gI.bakCycle = *bakCycle
	gI.unique = *unique

	return nil
}

func (gI *GInfo) SigPath() string {
	return gI.Barcode + gI.Batch + gI.sigCycle + SeqFileSuffix
}

func (gI *GInfo) BakPath() string {
	if gI.bakCycle == "0" {
		return gI.Barcode + SeqFileSuffix
	}
	return gI.Barcode + gI.Batch + gI.bakCycle + SeqFileSuffix
}

func (gI *GInfo) SigUniquePath() string {
	return gI.Barcode + gI.Batch + gI.sigCycle + UniqueFileSuffix
}

func (gI *GInfo) BakUniquePath() string {
	if gI.bakCycle == "0" {
		return gI.Barcode + UniqueFileSuffix
	}
	return gI.Barcode + gI.Batch + gI.bakCycle + UniqueFileSuffix
}

func (g *Guide) Close() {
	g.file.Close()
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
