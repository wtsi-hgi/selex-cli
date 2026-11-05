package spacek40

import (
	"encoding/csv"
	"fmt"
	"image/color"
	"io"
	"log"
	"math"
	"os"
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

	// expected observed six mer
	// expected observed eight mer
	// expected observed ten mer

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
	outPath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier()+"."+strconv.Itoa(kmerSize))

	shortPfm := sk40.findFileBySuffix(trimmedPfm)

	args := []string{
		"-" + bI.KmerStrSize() + "N",
		"-kmer",
		//"-nogaps",
		"-outname=" + outPath + kmerSpace,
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

	sk40.outputFiles = append(sk40.outputFiles, outPath+kmerSpace)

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

	err = sk40.recordOutput(out, outPath+"."+strconv.Itoa(kmerSize)+kmerSpaceFiltered)
	if err != nil {
		return err
	}

	x, y, err := sk40.parseKmerOutput(kmerSize)
	if err != nil {
		return err
	}

	err = sk40.scatterPlotChart(bI.Identifier(), strconv.Itoa(kmerSize), x, y)
	if err != nil {
		return err
	}

	//for _, f := range sk40.outputFiles {
	//	err = sk40.moveFile(f, filepath.Join(sk40.TempDir, "full_logos", filepath.Base(f)), true)
	//	if err != nil {
	//		return err
	//	}
	//}

	outFile := sk40.findFileBySuffix(strconv.Itoa(kmerSize) + expObsKmerPlot)
	switch {
	case sk40.OutputMode == Directory:
		destFile := filepath.Join(sk40.RootDir, filepath.Base(outFile))
		err = sk40.moveFile(outFile, destFile, true)
		if err != nil {
			return err
		}
	case sk40.OutputMode == Php:
		kSize := strconv.Itoa(kmerSize)
		destFile := filepath.Join(sk40.RootDir, "thum", kSize, bI.Identifier()+"_"+kSize+"_s.png")
		err = sk40.moveFile(outFile, destFile, true)
		if err != nil {
			return err
		}
		err = sk40.copyFile(destFile, filepath.Join(sk40.RootDir, "png", kSize, bI.Identifier()+"_"+kSize+".png"))
		if err != nil {
			return err
		}
	}

	return nil
}

func (sk40 *Client) parseKmerOutput(kmerSize int) ([]float64, []float64, error) {
	outPath := sk40.findFileBySuffix(strconv.Itoa(kmerSize) + kmerSpaceFiltered)
	f, err := os.Open(outPath)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = -1

	var x []float64
	var y []float64

	maxCount := math.Pow(4, float64(kmerSize))

	var count float64 = 0
	for count <= maxCount {
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, err
		}

		xR, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			continue
		}
		yR, err := strconv.ParseFloat(record[4], 64)
		if err != nil {
			continue
		}

		if xR <= 0 || yR <= 0 {
			continue
		}

		x = append(x, xR)
		y = append(y, yR)
		count++
	}

	return x, y, nil
}

func (sk40 *Client) scatterPlotChart(identifier, size string, x, y []float64) error {
	p := plot.New()
	p.X.Scale = plot.LogScale{}
	p.X.Tick.Marker = plot.LogTicks{Prec: -1}

	p.Title.Text = fmt.Sprintf("%s expected vs observed %s-mer count", identifier, size)

	p.X.Label.Text = fmt.Sprintf("observed %s-mer count", size)
	p.Y.Label.Text = fmt.Sprintf("%s-mer score", size)

	xys := make(plotter.XYs, len(x))
	for i := range len(x) {
		xys[i].X = x[i]
		xys[i].Y = y[i]
	}

	s, err := plotter.NewScatter(xys)
	if err != nil {
		return err
	}

	s.Shape = draw.CircleGlyph{}
	s.GlyphStyle.Color = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	s.GlyphStyle.Radius = vg.Points(1)

	p.Add(s)

	outputPath := filepath.Join(sk40.TempDir, identifier+"."+size+expObsKmerPlot)

	err = p.Save(500, 500, outputPath)
	if err != nil {
		return err
	}

	sk40.outputFiles = append(sk40.outputFiles, outputPath)

	return nil
}
