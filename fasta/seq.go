package fasta

import (
	"bufio"
	"io"
	"math/rand"
	"strings"
)

type Filterer struct {
	header       string
	fullSequence string
	fastaMinLen  int
	fastaMaxLen  int
	scanner      *bufio.Scanner
}

func (f *Filterer) Next() bool {
	f.header = f.scanner.Text()
	f.fullSequence = ""

	for f.scanner.Scan() {
		if strings.HasPrefix(f.scanner.Text(), ">") {
			break
		}
		f.fullSequence += f.scanner.Text()
	}

	if f.fullSequence == "" {
		return false
	}

	if len(f.fullSequence) < f.fastaMinLen {
		f.fullSequence = padSequence(f.fullSequence, f.fastaMinLen)
	}

	if len(f.fullSequence) > f.fastaMaxLen {
		return f.Next()
	}

	return true
}

func (f *Filterer) FullSequence() string {
	return f.fullSequence
}

func PrepForSpaceK40(fdr io.Reader, minLen, maxLen int) *Filterer {
	fr := &Filterer{
		scanner:     bufio.NewScanner(fdr),
		fastaMinLen: minLen,
		fastaMaxLen: maxLen,
	}
	fr.scanner.Scan()

	return fr
}

func SpaceK40Seqs(sequence string, length int) (seqs []string) {
	for minBound := 0; minBound < len(sequence); minBound += length {
		maxBound := minBound + length

		if maxBound > len(sequence) {
			seqs = append(seqs, padSequence(sequence[minBound:], length))
		} else {
			seqs = append(seqs, sequence[minBound:maxBound])
		}
	}
	return
}

func (f *Filterer) WriteSeqs(w io.Writer, length int) error {
	for f.Next() {
		seqs := SpaceK40Seqs(f.fullSequence, length)
		for _, seq := range seqs {
			_, err := w.Write([]byte(seq + "\n"))
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func padSequence(seq string, length int) string {
	choices := []string{"A", "T", "C", "G"}
	for len(seq) < length {
		seq += choices[rand.Intn(len(choices))]
	}
	return seq
}
