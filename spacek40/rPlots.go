package spacek40

import (
	"encoding/csv"
	"fmt"
	"image/color"
	"io"
	"log"
	"math"
	"os"
	"path"
	"path/filepath"
	"selex-cli/batch"
	"strconv"

	"github.com/beevik/etree"
	"github.com/dgryski/go-onlinestats"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

func (sk40 *Client) PrePlotProcessing(bI *batch.BInfo) error {
	log.Println("PrePlotProcessing begin")
	outputPath := filepath.Join(sk40.TempDir, "full_logos", bI.Identifier())

	out, err := runSpacek40Cmd([]string{
		"--f",
		"-dinuc",
		"-m=" + strconv.Itoa(bI.Mul),
		"-" + bI.KmerStrSize() + "N",
		"-outname=" + outputPath + ".svg",
		bI.BakFile(),
		bI.SigFile(),
		bI.Seed,
		"500",
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outputPath+sk40OutDinuc)
	if err != nil {
		return err
	}

	out, err = runSpacek40Cmd([]string{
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

	err = sk40.recordOutput(out, outputPath+sk40SCOut)
	if err != nil {
		return err
	}

	out, err = runCmd([]string{
		"grep",
		"sig",
		outputPath + sk40SCOut,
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
		sk40.findFileBySuffix(sk40OutDinuc),
	}, sk40.TempDir)
	if err != nil {
		return err
	}

	err = sk40.recordOutput(out, outputPath+dinucGOut)
	if err != nil {
		return err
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

	corText := "NA"
	if res := spearmanTest(x, y); res != nil {
		corText = strconv.FormatFloat(res.Rho, 'E', -1, 64)
	}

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
		thumbPath := filepath.Join(sk40.RootDir, "thum", kSize, bI.Identifier()+"_"+kSize+"_s.svg")

		graphPath := filepath.Join("png", kSize, bI.Identifier()+"_"+kSize+".png")
		err = sk40.moveFile(outFile, filepath.Join(sk40.RootDir, graphPath), true)
		if err != nil {
			return err
		}

		rootElem := etree.NewElement("svg")
		rootElem.CreateAttr("xmlns", "http://www.w3.org/2000/svg")
		svg := etree.NewDocumentWithRoot(rootElem)
		img := etree.NewElement("image")
		img.CreateAttr("width", "100%")
		img.CreateAttr("height", "100%")
		img.CreateAttr("href", path.Join("/php", "data", graphPath))
		txt := etree.NewElement("text")
		txt.CreateAttr("dx", "20%")
		txt.CreateAttr("dy", "100%")
		txt.CreateAttr("style", "font-size:40vw")
		txt.SetText(corText)
		svg.Root().AddChild(img)
		svg.Root().AddChild(txt)

		err = svg.WriteToFile(thumbPath)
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
	for count < maxCount {
		count++
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, err
		}

		xR, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			continue
		}
		yR, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			continue
		}

		if xR <= 0 || yR <= 0 {
			continue
		}

		x = append(x, xR)
		y = append(y, yR)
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
	s.GlyphStyle.Radius = vg.Points(2)

	p.Add(s)

	outputPath := filepath.Join(sk40.TempDir, identifier+"."+size+expObsKmerPlot)

	err = p.Save(500, 500, outputPath)
	if err != nil {
		return err
	}

	sk40.outputFiles = append(sk40.outputFiles, outputPath)

	return nil
}

type spearmanResult struct {
	Rho    float64
	PValue float64
}

// spearmanTest mirrors R's
// tryCatch(cor.test(x, exp(yLog), method = "spearman"), error = function(e) NULL).
// It returns nil wherever R would error. The p-value is two-sided and uses the
// t-distribution approximation (R uses an exact p only for small n without ties).
func spearmanTest(x, yLog []float64) *spearmanResult {
	if len(x) != len(yLog) {
		return nil // R: 'x' and 'y' must have the same length
	}
	// R drops incomplete pairs.
	xs := make([]float64, 0, len(x))
	ys := make([]float64, 0, len(x))
	for i := range x {
		y := math.Exp(yLog[i])
		if math.IsNaN(x[i]) || math.IsNaN(y) {
			continue
		}
		xs = append(xs, x[i])
		ys = append(ys, y)
	}
	if len(xs) < 3 {
		return nil // R: not enough finite observations
	}
	rho, p := onlinestats.Spearman(xs, ys)
	if math.IsNaN(rho) {
		return nil // e.g. a constant vector
	}
	if math.Abs(rho) >= 1 {
		p = 0 // onlinestats leaves p unset for a perfect correlation
	}
	return &spearmanResult{Rho: rho, PValue: p}
}
