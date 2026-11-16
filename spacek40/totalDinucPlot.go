package spacek40

import (
	"encoding/csv"
	"image/color"
	"io"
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

func (sk40 *Client) TotalDinucPlotter(bI *batch.BInfo) error {
	x, y, err := sk40.parseDinucOutput()
	if err != nil {
		return err
	}

	p := plot.New()

	xys := make(plotter.XYs, len(x))
	for i := range len(x) {
		xys[i].X = x[i]
		xys[i].Y = y[i]
	}

	sc, err := plotter.NewScatter(xys)
	if err != nil {
		return err
	}

	sc.Shape = draw.CircleGlyph{}
	sc.GlyphStyle.Color = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	sc.GlyphStyle.Radius = vg.Points(2)

	p.Add(sc)

	plotDest := filepath.Join(sk40.TempDir, "totalDinucPlot.png")
	err = p.Save(1000, 1000, plotDest)
	if err != nil {
		return err
	}

	var dest string
	switch sk40.OutputMode {
	case Directory:
		dest = filepath.Join(sk40.TempDir, "plot.png")
	case Php:
		dest = filepath.Join(sk40.RootDir, "png", "dinuc", bI.Identifier()+".dinuc.png")
		err = sk40.copyFile(plotDest, filepath.Join(sk40.RootDir, "thum", "dinuc", bI.Identifier()+".dinuc_s.png"))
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
	dinucFile := sk40.findFileBySuffix(dinucGOut)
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
