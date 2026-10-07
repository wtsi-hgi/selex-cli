package seqDeDuper

import (
	"bufio"
	"fmt"
	"log"
	"math/rand"
	"os"
	"regexp"
	"selex-cli/batch"
	"time"
)

var seqLine = regexp.MustCompile(`^([ACGT]+)\s*$`)
var blankLine = regexp.MustCompile(`^\s*$`)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type Stats struct {
	Lines int // total sequence lines processed
	Dupes int // number of duplicate sequence lines removed
}

func RemoveDuplicates(sourceFile, destFile string) (Stats, error) {
	var stats Stats

	log.Println("Removing duplicates of:", sourceFile)

	in, err := os.Open(sourceFile)
	if err != nil {
		return stats, fmt.Errorf("could not open %s: %w", sourceFile, err)
	}
	defer in.Close()

	seededRand := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]byte, 30)
	for i := range b {
		b[i] = charset[seededRand.Intn(len(charset))]
	}

	out, err := os.Create(destFile + string(b))
	if err != nil {
		return stats, fmt.Errorf("could not open new %s: %w", destFile, err)
	}
	defer out.Close()

	writer := bufio.NewWriter(out)

	seenIt := make(map[string]bool)

	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := scanner.Text()

		switch {
		case seqLine.MatchString(line):
			seq := seqLine.FindStringSubmatch(line)[1]
			if !seenIt[seq] {
				if _, err := writer.WriteString(seq + "\n"); err != nil {
					return stats, fmt.Errorf("error writing to %s: %w", destFile, err)
				}
				seenIt[seq] = true
			} else {
				stats.Dupes++
			}
			stats.Lines++

		case blankLine.MatchString(line):
			// garbage line
		}
	}

	if err := scanner.Err(); err != nil {
		return stats, fmt.Errorf("error reading %s: %w", sourceFile, err)
	}

	if err := writer.Flush(); err != nil {
		return stats, fmt.Errorf("error flushing %s: %w", destFile, err)
	}

	err = os.Rename(destFile+string(b), destFile)
	if err != nil {
		return stats, fmt.Errorf("error renaming %s: %w", destFile, err)
	}

	log.Println("Lines read:", stats.Lines, "Duplicates found:", stats.Dupes)

	return stats, nil
}

func CreateUniques(bI *batch.BInfo) error {
	if _, err := os.Stat(bI.SigUniquePath()); os.IsNotExist(err) {
		_, err := RemoveDuplicates(bI.SigPath(), bI.SigUniquePath())
		if err != nil {
			return err
		}
	}
	if _, err := os.Stat(bI.BakUniquePath()); os.IsNotExist(err) {
		_, err := RemoveDuplicates(bI.BakPath(), bI.BakUniquePath())
		if err != nil {
			return err
		}
	}
	return nil
}
