package fasta

import (
	"math/rand"
	"os"
	"strings"
)

func fastaToSeq(inFilePath, outFilePath string, lineLength int) error {
	inFileData, err := os.ReadFile(inFilePath)
	if err != nil {
		return err
	}

	outf, err := os.Create(outFilePath)
	if err != nil {
		return err
	}
	defer outf.Close()

	inFile := strings.SplitSeq(string(inFileData), "\n")

	writeToFile := func(seq string) error {
		for n := range len(seq) {
			n = n * lineLength
			seqLine := seq[n : n+lineLength]
			_, err = outf.WriteString(padSequence(seqLine, lineLength) + "\n")
			if err != nil {
				return err
			}
		}
		return nil
	}

	var currSeq string
	for line := range inFile {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, ">") {
			err = writeToFile(currSeq)
			if err != nil {
				return err
			}
			currSeq = ""
		} else {
			currSeq += strings.ToUpper(line)
		}
	}

	if currSeq != "" {
		err = writeToFile(currSeq)
		if err != nil {
			return err
		}
	}

	return nil
}

func padSequence(sequence string, length int) string {
	if len(sequence) < length {
		choices := []string{"A", "T", "C", "G"}
		for len(sequence) < length {
			sequence += choices[rand.Intn(len(choices))]
		}
	}
	return sequence
}
