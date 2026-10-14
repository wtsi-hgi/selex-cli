package fasta

import (
	"os"
	"strings"
)

func FilterFasta(inFilePath, outFilePath string, minLength, maxLength int) error {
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

	var header string
	var currSeq string
	for line := range inFile {
		if strings.HasPrefix(line, ">") {
			if header != "" && currSeq != "" {
				if len(currSeq) > maxLength {
					currSeq = ""
					header = line
					continue
				}

				if len(currSeq) < minLength {
					currSeq = padSequence(currSeq, minLength-len(currSeq))
				}

				_, err = outf.WriteString(header)
				if err != nil {
					return err
				}
				_, err = outf.WriteString(currSeq)
				if err != nil {
					return err
				}

				currSeq = ""
				header = ""
			}
			header = line
		} else {
			currSeq += line
		}
	}

	_, err = outf.WriteString(header)
	if err != nil {
		return err
	}
	_, err = outf.WriteString(currSeq)
	if err != nil {
		return err
	}

	return nil
}
