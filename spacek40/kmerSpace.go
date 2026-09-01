package spacek40

import (
	"fmt"
	"path/filepath"
	"selex-cli/batch"
)

// KmerSpace runs the sequence of actions to generate the KmerSpace logos of a given row
func KmerSpace(bI *batch.BInfo) error {
	outputPath := filepath.Join(TempDir, bI.SimpleIdentifier()+"_sig.seq_Kmer_summary10to10.svg")

	var destPath string
	switch outputMode {
	case directory:
		destPath = filepath.Join(rootDir, filepath.Base(outputPath))
	case php:
		destPath = filepath.Join(rootDir, "svg", "kmerspace10", filepath.Base(outputPath))
	default:
		return fmt.Errorf("invalid output mode: %v", outputMode)
	}

	if fileExists(destPath) {
		return nil
	}

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-outname=" + outputPath,
		bI.BakFile(),
		bI.SigFile(),
		"10",
		"10",
		"50000",
	}

	_, err := runSpacek40Cmd(args)
	if err != nil {
		return fmt.Errorf("error running kmerspace command: %v", err)
	}

	outputFiles = append(outputFiles, outputPath)

	err = moveFile(outputPath, destPath, true)
	if err != nil {
		return err
	}

	return nil

}
