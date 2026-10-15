package fasta

import (
	"bufio"
	"io"
	"strings"
)

type Filterer struct {
	header  string
	seq     string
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

	return true
}

func (f *Filterer) Sequence() string {
	return f.seq
}

func PrepForSpaceK40(fdr io.Reader, minLen int, maxLen int) *Filterer {
	fr := &Filterer{
		scanner: bufio.NewScanner(fdr),
	}
	fr.scanner.Scan()

	return fr
}
