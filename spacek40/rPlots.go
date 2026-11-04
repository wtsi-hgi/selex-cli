package spacek40

import (
	"fmt"
	"image/color"
	"log"
	"path/filepath"
	"selex-cli/batch"
	"strconv"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

func (sk40 *Client) PrePlotProcessing(bI *batch.BInfo) error {
	log.Println("PrePlotProcessing begin")
	outputPath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier())

	// Get output of space Done previously to get spacek40output #1
	// "spacek40 --f -dinuc -m=", current_MULTINOMIAL, " ", seqlength_option, "", background_seq_file, signal_seq_file, current_SEED, current_CUTOFF

	// Get spacek40 -c cmd #2
	// "spacek40 -s -c", seqlength_option, background_seq_file, signal_seq_file, "10 10 5"

	const (
		sk40COut  = ".sk40SCOut"
		dinucGOut = ".dinucGrepOut"
		kmerCount = ".kmercount_outfile"
	)

	out, err := runSpacek40Cmd([]string{
		"-s",
		"-c",
		"-" + bI.KmerStrSize() + "N",
		"-outname=" + outputPath,
		bI.BakFile(),
		bI.SigFile(),
		"10",
		"10",
		"5",
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outputPath+sk40COut)
	if err != nil {
		return err
	}

	// Process sk40 output
	// grep sig | sort -n -k4 | tail -n20 >", kmercount_outfile)

	out, err = runCmd([]string{
		"grep",
		"sig",
		outputPath + sk40COut,
		"|",
		"sort",
		"-r",
		"-n",
		"-k4",
		"|",
		"tail",
		"-n",
		"20",
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outputPath+kmerCount)
	if err != nil {
		return err
	}

	out, err = runGrepCmd([]string{
		"-P",
		"\\tic\\t",
		sk40.findFileBySuffix(spacek40output),
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outputPath+dinucGOut)
	if err != nil {
		return err
	}

	// Trim PFM Path
	// shortPfm := sk40.findFileBySuffix("_short.pfm")

	err = sk40.kmerScatterPlots(bI, 10)
	if err != nil {
		return err
	}

	// expected observed six mer
	// expected observed eight mer
	// expected observed ten mer

	for _, f := range sk40.outputFiles {
		err = sk40.moveFile(f, filepath.Join(sk40.TempDir, "full_logos", filepath.Base(f)), true)
		if err != nil {
			return err
		}
	}

	return nil
}

func (sk40 *Client) ExpectObservedPlot(bI *batch.BInfo, kmerSize int) error {
	var cutoff int
	switch {
	case kmerSize == 10:
		cutoff = 100
	case kmerSize < 10:
		cutoff = 10000
	}
	outPath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier()+".kmerSpace"+strconv.Itoa(kmerSize))

	shortPfm := sk40.findFileBySuffix(trimmedPfm)

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-kmer",
		//"-nogaps",
		"-outname=" + outPath,
		bI.BakFile(),
		bI.SigFile(),
		strconv.Itoa(kmerSize),
		strconv.Itoa(kmerSize),
		strconv.Itoa(cutoff),
		shortPfm,
	}

	out, err := runSpacek40Cmd(args, sk40.TempDir)
	if err != nil {
		return fmt.Errorf("error running kmerSpace command: %w", err)
	}

	sk40.outputFiles = append(sk40.outputFiles, outPath)

	err = sk40.recordOutput(out, outPath)
	if err != nil {
		return err
	}

	out, err = runGrepCmd([]string{
		"::",
		outPath,
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outPath+".kmerSpaceFiltered"+strconv.Itoa(kmerSize))
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) ScatterPlotChart(bI *batch.BInfo) error {
	p := plot.New()

	xys := make(plotter.XYs, 10)
	for i := range 10 {
		xys[i].X = float64(i)
		xys[i].Y = float64(i)
	}

	s, err := plotter.NewScatter(xys)
	if err != nil {
		return err
	}

	s.Shape = draw.CircleGlyph{}
	s.GlyphStyle.Color = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	s.GlyphStyle.Radius = vg.Points(1)

	p.Add(s)

	f := bI.Identifier() + ".TEST.png"
	err = p.Save(500, 500, f)
	if err != nil {
		return err
	}

	err = sk40.moveFile(f, filepath.Join(sk40.TempDir, "full_logos", filepath.Base(f)), true)
	if err != nil {
		return err
	}
	return nil
}
