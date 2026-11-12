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
	"gonum.org/v1/plot/palette/moreland"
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

	var yExp []float64
	for _, yVal := range y {
		yExp = append(yExp, math.Exp(yVal))
	}

	corText := "NA"
	rho, p := onlinestats.Spearman(x, yExp)
	fmt.Println("Rho:", rho, "P:", p, "CorText:", corText)
	corText = strconv.FormatFloat(rho, 'E', -1, 64)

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
		//txt.SetText(corText)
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

type grid [][]float64

func (g grid) Dims() (c, r int)   { return len(g[0]), len(g) }
func (g grid) Z(c, r int) float64 { return g[r][c] }
func (g grid) X(c int) float64    { return float64(c) }
func (g grid) Y(r int) float64    { return float64(r) }

type customPalette []color.Color

func (p customPalette) Colors() []color.Color { return p }

func (sk40 *Client) KmerHeatmap(bI *batch.BInfo) error {
	infile := sk40.findFileBySuffix(kmerCount)

	f, err := os.Open(infile)
	if err != nil {
		return nil
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = -1

	cmap := moreland.SmoothGreenRed() // continuous colour map
	cmap.SetMin(0)
	var maxVal float64

	var matrix grid
	for {
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		width := len(record)
		var row []float64
		var rMax float64
		for j := 6; j < width-1; j++ {
			v, err := strconv.ParseFloat(record[j], 64)
			if err != nil {
				return err
			}
			maxVal = max(maxVal, v)
			rMax = max(rMax, v)
			row = append(row, v)
		}

		for i, rVal := range row {
			switch {
			case rMax/2 >= rVal:
				row[i] = 1
			case rMax/2 < rVal:
				row[i] = 0
			}
		}

		if len(row) == 0 {
			continue
		}
		if len(matrix) > 0 && len(row) != len(matrix[0]) {
			return fmt.Errorf("row %d has %d values, expected %d", len(matrix), len(row), len(matrix[0]))
		}

		matrix = append(matrix, row)
	}

	cmap.SetMax(maxVal + 1)

	p := plot.New()

	hm := plotter.NewHeatMap(matrix, customPalette{
		color.RGBA{R: 0, G: 255, B: 0, A: 255},
		color.RGBA{R: 255, G: 0, B: 0, A: 255},
	})
	p.Add(hm)

	plotDir := filepath.Join(sk40.TempDir, bI.Identifier()+".png")
	err = p.Save(1000, 1000, plotDir)
	if err != nil {
		return err
	}

	var destDir string
	switch sk40.OutputMode {
	case Directory:
		destDir = filepath.Join(sk40.RootDir, bI.Identifier()+".10mer_spacing.png")
	case Php:
		destDir = filepath.Join(sk40.RootDir, "png", "10merspace", bI.Identifier()+".10mer_spacing.png")
		err = sk40.copyFile(plotDir, filepath.Join(sk40.RootDir, "thum", "10merspace", bI.Identifier()+".10mer_spacing_s.png"))
		if err != nil {
			return err
		}
	}
	err = sk40.moveFile(plotDir, destDir, true)
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) MoveAll() {
	for _, outputPath := range sk40.outputFiles {
		err := sk40.moveFile(outputPath, filepath.Join("/home/ubuntu/selex-revenge/full_logos", filepath.Base(outputPath)), true)
		if err != nil {
			panic(err)
		}
	}
}
