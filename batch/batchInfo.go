package batch

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type BInfo struct {
	batchNum string
	Name     string
	IType    string
	Barcode  string
	Batch    string
	Seed     string
	Mul      int
	Cycle    string
	Feature1 string
	Feature2 string
	Feature3 string

	SignalCycle     string
	BackgroundCycle string
	Unique          bool
}

func UnmarshalBInfo(data []byte) (*BInfo, error) {
	info := new(BInfo)
	err := json.Unmarshal(data, &info)
	if err != nil {
		return nil, err
	}

	return info, nil
}

func (bI *BInfo) Marshal() ([]byte, error) {
	return json.Marshal(bI)
}

func (bI *BInfo) SetCycle(cycle string) error {
	sigCycle, bakCycle, unique, err := parseCycle(cycle)
	if err != nil {
		return err
	}

	bI.Cycle = cycle
	bI.SignalCycle = *sigCycle
	bI.BackgroundCycle = *bakCycle
	bI.Unique = *unique

	return nil
}

func (bI *BInfo) SetSeed(seed string) error {
	match, err := regexp.MatchString("[ACGTUN]", seed)
	if err != nil {
		return err
	}
	if !match {
		return errors.New("invalid seed: " + seed)
	}
	bI.Seed = seed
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

func (bI *BInfo) KmerStrSize() string {
	r, err := regexp.Compile(`(\d\d)N`)
	if err != nil {
		panic(err)
	}

	kLen := r.FindStringSubmatch(bI.Barcode)[1]
	return kLen
}

// Identifier returns a row identifier in the format: bI.Barcode_bI.Batch_bI.Seed_bI.Mul_bI.Cycle
func (bI *BInfo) Identifier() string {
	return strings.Join([]string{
		bI.Barcode,
		bI.Batch,
		bI.Seed,
		"m" + strconv.Itoa(bI.Mul),
		"c" + bI.Cycle,
	}, "_")
}

// SimpleIdentifier returns a row identifier in the format: bI.Barcode + bI.Batch + bI.Cycle
func (bI *BInfo) SimpleIdentifier() string {
	return strings.Join([]string{
		bI.Barcode,
		bI.Batch,
		bI.Cycle,
	}, "")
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
	return strings.Join([]string{
		"BATCH RECORD:",
		bI.Name,
		bI.IType,
		bI.Barcode,
		bI.Batch,
		bI.Seed,
		strconv.Itoa(bI.Mul),
		bI.Cycle,
		bI.Feature1,
	}, " ")
}

func (bI *BInfo) sigBasePath() string {
	return filepath.Join(SequencesDir, bI.Barcode+bI.Batch+bI.SignalCycle)
}

func (bI *BInfo) bakBasePath() string {
	fileName := bI.Barcode + bI.Batch + bI.BackgroundCycle
	if bI.BackgroundCycle == "0" {
		fileName = bI.Barcode + "0"
	}
	return filepath.Join(SequencesDir, fileName)
}

func (bI *BInfo) SigFile() string {
	switch {
	case bI.Unique:
		return bI.SigUniquePath()
	case !bI.Unique:
		return bI.SigPath()
	}
	return ""
}

func (bI *BInfo) BakFile() string {
	switch {
	case bI.Unique:
		return bI.BakUniquePath()
	case !bI.Unique:
		return bI.BakPath()
	}
	return ""
}

func (bI *BInfo) SigCycle() int {
	c, _ := strconv.Atoi(bI.SignalCycle)
	return c
}

func (bI *BInfo) BakCycle() int {
	c, _ := strconv.Atoi(bI.BackgroundCycle)
	return c
}

func (bI *BInfo) CycleIterations() []string {
	var cycles []string

	for sigC := bI.SigCycle(); sigC > 0; sigC-- {
		for bakC := bI.BakCycle(); bakC >= 0; bakC-- {
			if bakC >= sigC {
				continue
			}
			cycles = append(cycles, strconv.Itoa(sigC)+"b"+strconv.Itoa(bakC))
			cycles = append(cycles, strconv.Itoa(sigC)+"b"+strconv.Itoa(bakC)+"u")
		}
	}

	return cycles
}

func (bI *BInfo) toRecord() []string {
	return []string{
		bI.Name,
		bI.IType,
		bI.Barcode,
		bI.Batch,
		bI.Seed,
		strconv.Itoa(bI.Mul),
		bI.Cycle,
		bI.Feature1,
	}
}

func (bI *BInfo) WriteTo(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(strings.Join(bI.toRecord(), "\t"))
	return err
}
