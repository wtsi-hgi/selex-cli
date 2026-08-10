package batch

import (
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	BatchFileExtension = ".txt"
	SeqFileSuffix      = "_sig.seq"
	UniqueFileSuffix   = "u" + SeqFileSuffix
)

var SequencesDir = ""

// Parser is responsible for parsing batch files in a given directory.
type Parser struct {
	batchDir string
}

// New creates a new Parser for the given batch directory.
func New(batchDir string) (*Parser, error) {
	if _, err := os.Stat(batchDir); err != nil {
		return nil, err
	}

	return &Parser{batchDir: batchDir}, nil
}

// Parse reads and parses the batch file with the given name, assuming it is
// located in the parser's batch directory and has the .txt extension.
func (p *Parser) Parse(name string) (*Batch, error) {
	path := p.batchPath(name)

	batch, err := NewBatch(path)
	if err != nil {
		return nil, err
	}

	err = batch.ParseHeader()
	if err != nil {
		return nil, err
	}

	return batch, nil
}

// batchPath joins the name given with the batch path stored on the parser.
func (p *Parser) batchPath(name string) string {
	return filepath.Join(p.batchDir, name+BatchFileExtension)
}

// Batch represents the parsed content of a batch file, including the number of
// motif columns and the table data.
type Batch struct {
	MotifColumns int
	table        [][]string
	headerParsed bool
	file         *os.File
	reader       *csv.Reader
	motifIdx     int
	currentRow   []string
	Err          error
}

// NewBatch creates a new Batch instance with default values.
func NewBatch(batchPath string) (*Batch, error) {
	file, err := os.Open(batchPath)
	if err != nil {
		return nil, err
	}

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	reader.Comma = '\t'

	return &Batch{
		MotifColumns: 1,
		table:        make([][]string, 0),
		file:         file,
		reader:       reader,
		motifIdx:     -1,
	}, nil
}

func (b *Batch) ParseHeader() error {
	b.Rows()
	b.calculateMotifColumns()

	if b.currentRow[0] == "GROUP" {
		b.headerParsed = true

		return nil
	}

	return nil
}

// parseCycle returns the corresponding sigCycle and bakCycle.
func parseCycle(cycle string) (*string, *string, *bool, error) {
	var sigCycle, bakCycle string
	var uniqueFlag bool

	if strings.Contains(cycle, "u") {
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

	if uniqueFlag {
		bakCycle = strings.Replace(bakCycle, "u", "", -1)
	}

	return &sigCycle, &bakCycle, &uniqueFlag, nil
}

// Rows advance the currentRow and returns true as long as there are rows to read.
func (b *Batch) Rows() bool {
	record, err := b.reader.Read()
	if b.headerParsed {
		for err == nil && record[0] == "GROUP" {
			record, err = b.reader.Read()
		}
	}

	b.currentRow = record
	b.motifIdx = -1

	if err == io.EOF {
		return false
	} else if err != nil {
		b.Err = err
	}

	return true
}

type BInfo struct {
	Name    string
	IType   string
	Barcode string
	Batch   string
	Seed    string
	Mul     int
	Cycle   string
	F1      string
	F2      string
	F3      string

	SigCycle string
	BakCycle string

	Unique bool
}

// Info parses the current Row.
func (b *Batch) Info() (*BInfo, error) {
	var f1, f2, f3 string
	if len(b.currentRow) > 7 {
		f1 = b.currentRow[7]
	}

	if len(b.currentRow) > 8 {
		f2 = b.currentRow[8]
	}

	if len(b.currentRow) > 9 {
		f3 = b.currentRow[9]
	}

	mul, err := strconv.Atoi(b.currentRow[5])
	if err != nil {
		return nil, err
	}

	info := &BInfo{
		Name:    b.currentRow[0],
		IType:   b.currentRow[1],
		Barcode: b.currentRow[2],
		Batch:   b.currentRow[3],
		Seed:    b.currentRow[4],
		Mul:     mul,
		Cycle:   b.currentRow[6],
		F1:      f1,
		F2:      f2,
		F3:      f3,
	}

	err = info.SetCycle(info.Cycle)
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (bI *BInfo) SetCycle(cycle string) error {
	sigCycle, bakCycle, unique, err := parseCycle(cycle)
	if err != nil {
		return err
	}

	bI.SigCycle = *sigCycle
	bI.BakCycle = *bakCycle
	bI.Unique = *unique

	return nil
}

func (bI *BInfo) KmerSize() (int, error) {

	r, err := regexp.Compile(`(\d\d)N`)
	if err != nil {
		return 0, err
	}

	kLen, err := strconv.Atoi(r.FindStringSubmatch(bI.Barcode)[1])
	if err != nil {
		return 0, err
	}

	return kLen, nil
}

func (bI *BInfo) SigPath() string {
	return bI.sigBasePath() + SeqFileSuffix
}

func (bI *BInfo) BakPath() string {
	return bI.bakBasePath() + SeqFileSuffix
}

func (bI *BInfo) SigUniquePath() string {
	return bI.sigBasePath() + UniqueFileSuffix
}

func (bI *BInfo) BakUniquePath() string {
	return bI.bakBasePath() + UniqueFileSuffix
}

func (b *Batch) Close() {
	b.file.Close()
}

func (bI *BInfo) String() string {
	return strings.Join([]string{"BATCH RECORD:", bI.Barcode, bI.Batch, bI.Cycle}, " ")
}

func (bI *BInfo) sigBasePath() string {
	return filepath.Join(SequencesDir, bI.Barcode+bI.Batch+bI.SigCycle)
}

func (bI *BInfo) bakBasePath() string {
	fileName := bI.Barcode + bI.Batch + bI.BakCycle
	if bI.BakCycle == "0" {
		fileName = bI.Barcode + "0"
	}
	return filepath.Join(SequencesDir, fileName)
}

// calculateMotifColumns determines number of motif columns.
func (b *Batch) calculateMotifColumns() {
	if b.headerParsed {
		return
	}

	if b.currentRow[0] == "GROUP" {
		return
	}

}
