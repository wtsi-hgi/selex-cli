package spacek40

import (
	"encoding/csv"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"strconv"

	"golang.org/x/image/font"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

type grid [][]float64

func (g grid) Dims() (c, r int)   { return len(g[0]), len(g) }
func (g grid) Z(c, r int) float64 { return g[r][c] }
func (g grid) X(c int) float64    { return float64(c) }
func (g grid) Y(r int) float64    { return float64(r) }

type customPalette []color.Color

func (p customPalette) Colors() []color.Color { return p }

func (sk40 *Client) KmerHeatmapPlotter(bI *batch.BInfo) error {
	matrix, rowLabels, err := sk40.parseKHCountOutput()
	if err != nil {
		return err
	}
	if len(matrix) == 0 {
		return nil
	}

	ticks := make([]plot.Tick, len(rowLabels))
	for i, l := range rowLabels {
		ticks[i] = plot.Tick{Value: matrix.Y(i), Label: l}
	}

	p := plot.New()

	hm := plotter.NewHeatMap(matrix, customPalette{
		color.RGBA{R: 0, G: 255, B: 0, A: 255},
		color.RGBA{R: 255, G: 0, B: 0, A: 255},
	})
	p.Add(hm)

	thumDir := filepath.Join(sk40.TempDir, bI.Identifier()+kmerHeatmapThumb)
	err = p.Save(1000, 1000, thumDir)
	if err != nil {
		return err
	}
	sk40.outputFiles = append(sk40.outputFiles, thumDir)

	p.Y.Tick.Marker = plot.ConstantTicks(ticks)
	p.Y.Tick.Length = 0
	p.Y.LineStyle.Width = 0
	p.Y.Tick.Label.Font.Size = vg.Points(25)
	p.Y.Tick.Label.Font.Weight = font.WeightBold
	p.Y.Padding = 0

	plotDir := filepath.Join(sk40.TempDir, bI.Identifier()+kmerHeatmapPlot)
	err = p.Save(1000, 1000, plotDir)
	if err != nil {
		return err
	}

	sk40.outputFiles = append(sk40.outputFiles, plotDir)

	err = sk40.handleKHOutput()
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) parseKHCountOutput() (grid, []string, error) {
	infile := sk40.findFileBySuffix(parsedPfmPreload2)

	f, err := os.Open(infile)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.FieldsPerRecord = -1

	var maxVal float64

	var matrix grid
	var rowLabels []string
	for {
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, err
		}
		rowLabels = append(rowLabels, record[2])

		width := len(record)
		var row []float64
		var rMax float64
		for j := 6; j < width-1; j++ {
			v, err := strconv.ParseFloat(record[j], 64)
			if err != nil {
				return nil, nil, err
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

		matrix = append(matrix, row)
	}

	return matrix, rowLabels, nil
}

func (sk40 *Client) handleKHOutput() error {
	plotDir := sk40.findFileBySuffix(kmerHeatmapPlot)
	thumDir := sk40.findFileBySuffix(kmerHeatmapThumb)

	var destDir string
	switch sk40.OutputMode {
	case Directory:
		destDir = filepath.Join(sk40.RootDir, filepath.Base(plotDir))
	case Php:
		destDir = filepath.Join(sk40.RootDir, "png", "10merspace", filepath.Base(plotDir))
		err := sk40.moveFile(thumDir, filepath.Join(sk40.RootDir, "thum", "10merspace", filepath.Base(thumDir)))
		if err != nil {
			return err
		}
	}

	err := sk40.moveFile(plotDir, destDir)
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) MoveAll() {
	//TODO Remove
	for _, outputPath := range sk40.outputFiles {
		err := sk40.moveFile(outputPath, filepath.Join("/home/ubuntu/selex-revenge/test", filepath.Base(outputPath)))
		if err != nil {
			panic(err)
		}
	}
}
