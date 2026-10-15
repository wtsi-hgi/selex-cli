package fasta

import (
	"bufio"
	"io"
	"math/rand"
	"strings"
)

type Filterer struct {
	header  string
	seq     string
	minLen  int
	maxLen  int
	scanner *bufio.Scanner
}

func (f *Filterer) Next() bool {
	f.header = f.scanner.Text()
	f.seq = ""

	for f.scanner.Scan() {
		if strings.HasPrefix(f.scanner.Text(), ">") {
			break
		}
		f.seq += f.scanner.Text()
	}

	if f.seq == "" {
		return false
	}

	if len(f.seq) < f.minLen {
		f.padSequence()
	}

	if len(f.seq) > f.maxLen {
		f.Next()
	}

	return true
}

func (f *Filterer) Sequence() string {
	return f.seq
}

func PrepForSpaceK40(fdr io.Reader, minLen int, maxLen int) *Filterer {
	fr := &Filterer{
		scanner: bufio.NewScanner(fdr),
		minLen:  minLen,
		maxLen:  maxLen,
	}
	fr.scanner.Scan()

	return fr
}

func (f *Filterer) padSequence() {
	choices := []string{"A", "T", "C", "G"}
	for len(f.seq) < f.minLen {
		f.seq += choices[rand.Intn(len(choices))]
	}
}
