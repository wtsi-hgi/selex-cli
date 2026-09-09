package spacek40

import (
	"fmt"
	"path/filepath"
	"selex-cli/batch"
)

// KmerSpace runs the sequence of actions to generate the KmerSpace logos of a given row.
func KmerSpace(bI *batch.BInfo, overwrite bool) error {
	outputPath := filepath.Join(TempDir, bI.SimpleIdentifier()+"_sig.seq_Kmer_summary10to10.svg")

	var destPath string
	switch OutputMode {
	case Directory:
		destPath = filepath.Join(RootDir, filepath.Base(outputPath))
	case Php:
		destPath = filepath.Join(RootDir, "svg", "kmerspace10", filepath.Base(outputPath))
	default:
		return fmt.Errorf("invalid output mode: %w", OutputMode)
	}

	if fileExists(destPath) && !overwrite {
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
		return fmt.Errorf("error running kmerspace command: %w", err)
	}

	outputFiles = append(outputFiles, outputPath)

	err = moveFile(outputPath, destPath, true)
	if err != nil {
		return err
	}

	return nil

}
