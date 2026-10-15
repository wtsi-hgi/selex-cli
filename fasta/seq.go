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
	seq          string
	bufferSeq    string
	fastaMinLen  int
	fastaMaxLen  int
	seqLen       int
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
	f.bufferSeq += f.fullSequence

	if f.fullSequence == "" {
		return false
	}

	if len(f.fullSequence) < f.fastaMinLen {
		f.fullSequence = padSequence(f.fullSequence, f.fastaMinLen)
	}

	if len(f.fullSequence) > f.fastaMaxLen {
		f.Next()
	}

	return true
}

func (f *Filterer) NextSeq() bool {
	if len(f.bufferSeq) == 0 {
		run := f.Next()
		if !run {
			return false
		}
	}

	if len(f.bufferSeq) < f.seqLen {
		f.seq = padSequence(f.bufferSeq, f.seqLen)
		f.bufferSeq = ""
	} else {
		f.seq = f.bufferSeq[0:f.seqLen]
		f.bufferSeq = f.bufferSeq[f.seqLen:]
	}

	return true
}

func (f *Filterer) FullSequence() string {
	return f.fullSequence
}

func (f *Filterer) Seq() string {
	return f.seq
}

func PrepForSpaceK40(fdr io.Reader, minLen, maxLen, seqLen int) *Filterer {
	fr := &Filterer{
		scanner:     bufio.NewScanner(fdr),
		fastaMinLen: minLen,
		fastaMaxLen: maxLen,
		seqLen:      seqLen,
	}
	fr.scanner.Scan()

	return fr
}

func padSequence(seq string, length int) string {
	choices := []string{"A", "T", "C", "G"}
	for len(seq) < length {
		seq += choices[rand.Intn(len(choices))]
	}
	return seq
}
