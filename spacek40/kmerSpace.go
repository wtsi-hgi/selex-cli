package spacek40

import (
	"fmt"
	"path/filepath"
	"selex-cli/batch"
)

// KmerSpace runs the sequence of actions to generate the KmerSpace logos of a given row
func KmerSpace(bI *batch.BInfo) error {
	outputPath := filepath.Join(rootDir, bI.SimpleIdentifier()+"_sig.seq_Kmer_summary10to10.svg")

	if !fileExists(bI.BakFile()) || !fileExists(bI.SigFile()) {
		return nil
	}

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-o=" + outputPath,
		bI.BakFile(),
		bI.SigFile(),
		"10",
		"10",
		"50000",
	}

	_, err := runSpacek40Cmd(args)
	if err != nil {
		return fmt.Errorf("Error running kmerspace command: %v", err)
	}

	outputFiles = append(outputFiles, outputPath)

	if outMode == php {
		err = moveFile(outputPath, filepath.Join(rootDir, "svg", "kmerspace10", filepath.Base(outputPath)), true)
		if err != nil {
			return err
		}
	}

	return nil

}
