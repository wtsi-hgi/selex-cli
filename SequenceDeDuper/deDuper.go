package SequenceDeDuper

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"selex-cli/batch"
)

var seqLine = regexp.MustCompile(`^([ACGT]+)\s*$`)
var blankLine = regexp.MustCompile(`^\s*$`)

type Stats struct {
	Lines int // total sequence lines processed
	Dupes int // number of duplicate sequence lines removed
}

func RemoveDuplicates(sourceFile, destFile string) (Stats, error) {
	var stats Stats

	in, err := os.Open(sourceFile)
	if err != nil {
		return stats, fmt.Errorf("could not open %s: %w", sourceFile, err)
	}
	defer in.Close()

	out, err := os.Create(destFile)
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
				if _, err := fmt.Fprintln(writer, seq); err != nil {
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

	return stats, nil
}

func CreateUniques(row *batch.BInfo) error {
	if _, err := os.Stat(row.SigUniquePath()); os.IsNotExist(err) {
		_, err := RemoveDuplicates(row.SigPath(), row.SigUniquePath())
		if err != nil {
			return err
		}
	}
	if _, err := os.Stat(row.BakUniquePath()); os.IsNotExist(err) {
		_, err := RemoveDuplicates(row.BakPath(), row.BakUniquePath())
		if err != nil {
			return err
		}
	}
	return nil
}

func CreateUnique(origin, dest string) error {
	if _, err := os.Stat(dest); os.IsNotExist(err) {
		_, err := RemoveDuplicates(origin, dest)
		if err != nil {
			return err
		}
	}
	return nil
}
