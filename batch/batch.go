package batch

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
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

	b, err := NewBatch(path)
	if err != nil {
		return nil, err
	}

	err = b.loadFromFile(path)
	if err != nil {
		return nil, err
	}

	err = b.ParseHeader()
	if err != nil {
		return nil, err
	}

	return b, nil
}

// batchPath joins the name given with the batch path stored on the parser.
func (p *Parser) batchPath(name string) string {
	return filepath.Join(p.batchDir, name+BatchFileExtension)
}

// Batch represents the parsed content of a batch file, including the number of
// motif columns and the table data.
type Batch struct {
	Name         string
	table        []*BInfo
	headerParsed bool
	file         *os.File
	reader       *csv.Reader
	currentRow   []string
	headerRow    []string
	currRowNum   int
	Err          error
}

// NewBatch creates a new Batch instance with default values.
func NewBatch(batchPath string) (*Batch, error) {
	b := &Batch{
		Name: filepath.Base(batchPath[:len(batchPath)-len(BatchFileExtension)]),
	}

	return b, nil
}

func (b *Batch) ParseHeader() error {
	b.Rows()

	b.headerRow = b.currentRow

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
	b.currRowNum += 1

	if err == io.EOF {
		return false
	} else if err != nil {
		b.Err = err
	}

	return true
}

// Info parses the current Row.
func (b *Batch) Info() (*BInfo, error) {
	if b.currRowNum == -1 {
		return nil, errors.New("can't read row at -1. Have you run batch.Rows()?")
	}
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

	if len(b.currentRow) < 6 {
		return nil, errors.New("malformed batch file. expected at least 6 columns")
	}

	mul, err := strconv.Atoi(b.currentRow[5])
	if err != nil {
		return nil, fmt.Errorf("error parsing batch file on line %d. Invalid mul value: %w", b.currRowNum, err)
	}

	info := &BInfo{
		batchNum: strconv.Itoa(b.currRowNum),
		Name:     b.currentRow[0],
		IType:    b.currentRow[1],
		Barcode:  b.currentRow[2],
		Batch:    b.currentRow[3],
		Seed:     b.currentRow[4],
		Mul:      mul,
		Cycle:    b.currentRow[6],
		Feature1: f1,
		Feature2: f2,
		Feature3: f3,
	}

	err = info.SetCycle(info.Cycle)
	if err != nil {
		return nil, fmt.Errorf("error parsing batch file on line %d. Invalid cycle value: %w", b.currRowNum, err)
	}

	b.table = append(b.table, info)

	return info, nil
}

func (b *Batch) String() string {
	return fmt.Sprint(b.headerRow) + "\n" + fmt.Sprint(b.table)
}

func (b *Batch) WriteTo(path string) error {
	log.Println(b.headerRow)
	for _, info := range b.table {
		log.Println(info.batchNum, info.toRecord())
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	writer.Comma = '\t'

	err = writer.Write(b.headerRow)
	if err != nil {
		return err
	}

	for _, info := range b.table {
		err = writer.Write(info.toRecord())
		if err != nil {
			return err
		}
	}

	writer.Flush()
	return nil
}

func (b *Batch) loadFromFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	b.file = file

	err = b.LoadReader(file)
	return err
}

func (b *Batch) LoadReader(reader io.Reader) error {
	r := csv.NewReader(reader)
	r.FieldsPerRecord = -1
	r.Comma = '\t'

	b.reader = r
	b.currRowNum = -1
	b.table = make([]*BInfo, 0)

	return nil
}

func (b *Batch) Close() {
	if b.file != nil {
		b.file.Close()
	}
}
