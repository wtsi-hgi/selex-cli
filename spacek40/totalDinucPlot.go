package spacek40

import (
	"encoding/csv"
	"image/color"
	"io"
	"log"
	"math"
	"os"
	"path"
	"path/filepath"
	"selex-cli/batch"
	"strconv"

	"github.com/dgryski/go-onlinestats"
	"github.com/pickeringtech/go-collections/stats"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

func (sk40 *Client) TotalDinucPlotter(bI *batch.BInfo) error {
	x, y, err := sk40.parseDinucOutput()
	if err != nil {
		return err
	}

	p := plot.New()

	fit, fitOk := stats.LinearRegression(x, y)

	xys := make(plotter.XYs, len(x))
	xysLine := make(plotter.XYs, 2)
	var minX float64 = 100000
	var maxX float64 = 0
	for i := range len(x) {
		xys[i].X = x[i]
		xys[i].Y = y[i]

		minX = math.Min(minX, x[i])
		maxX = math.Max(maxX, x[i])
	}

	xysLine[0].X = minX
	xysLine[0].Y = fit.Predict(minX)

	xysLine[1].X = maxX
	xysLine[1].Y = fit.Predict(maxX)

	sc, err := plotter.NewScatter(xys)
	if err != nil {
		return err
	}

	sc.Shape = draw.CircleGlyph{}
	sc.GlyphStyle.Color = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	sc.GlyphStyle.Radius = vg.Points(2)

	p.Add(sc)

	if fitOk {
		l, err := plotter.NewLine(xysLine)
		if err != nil {
			return err
		}
		l.LineStyle.Width = vg.Points(2)
		l.LineStyle.Color = color.RGBA{G: 255, A: 255}

		p.Add(l)
	}

	plotDest := filepath.Join(sk40.TempDir, "totalDinucPlot.svg")
	err = p.Save(1000, 1000, plotDest)
	if err != nil {
		return err
	}

	corText := "NA"
	rho, pVal := onlinestats.Spearman(x, y)
	log.Println("Rho:", rho, "P:", pVal, "CorText:", corText)
	corText = strconv.FormatFloat(rho, 'f', 4, 64)

	var dest string
	switch sk40.OutputMode {
	case Directory:
		dest = filepath.Join(sk40.RootDir, bI.Identifier()+".dinuc.svg")
	case Php:
		dest = filepath.Join(sk40.RootDir, "png", "dinuc", bI.Identifier()+".dinuc.svg")
		thumbPath := filepath.Join(sk40.RootDir, "thum", "dinuc", bI.Identifier()+".dinuc_s.svg")

		err = createThumbnailSubtext(corText, path.Join("/php", "data", "png", "dinuc", filepath.Base(dest)), thumbPath)
		if err != nil {
			return err
		}
	}

	err = sk40.moveFile(plotDest, dest)
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) parseDinucOutput() ([]float64, []float64, error) {
	dinucFile := sk40.findFileBySuffix(parsedPfmPreload1)
	f, err := os.Open(dinucFile)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = -1

	var observed []float64 // x
	var expected []float64 // y

	for {
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, err
		}

		x, err := strconv.ParseFloat(record[8], 64)
		if err != nil || x == 0 {
			x = 0.1
		}
		y, err := strconv.ParseFloat(record[10], 64)
		if err != nil || y == 0 {
			y = 0.1
		}

		x = math.Log(x)
		y = math.Log(y)

		observed = append(observed, x)
		expected = append(expected, y)

	}

	return observed, expected, nil
}
