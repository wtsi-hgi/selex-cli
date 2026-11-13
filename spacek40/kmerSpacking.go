package spacek40

import (
	"encoding/csv"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"strconv"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/palette/moreland"
	"gonum.org/v1/plot/plotter"
)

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
