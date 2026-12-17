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
	"slices"
	"strconv"
	"strings"

	"github.com/beevik/etree"
	"github.com/dgryski/go-onlinestats"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
)

func (sk40 *Client) PrePlotProcessing(bI *batch.BInfo) error {
	log.Println("PrePlotProcessing begin")
	outputPath := filepath.Join(sk40.TempDir, bI.Identifier())

	out, err := runCmd([]string{
		"spacek40",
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

	err = sk40.recordOutput(out, outputPath+sk40PfmPreload1)
	if err != nil {
		return err
	}

	nOut := strings.Builder{}
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "\tic\t") {
			nOut.WriteString(line + "\n")
		}
	}
	out = nOut.String()

	err = sk40.recordOutput(out, outputPath+parsedPfmPreload1)
	if err != nil {
		return err
	}

	out, err = runCmd([]string{
		"spacek40",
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

	err = sk40.recordOutput(out, outputPath+sk40PfmPreload2)
	if err != nil {
		return err
	}

	var sortedOut []string
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "sig") && !strings.Contains(line, "GAP LENGTHS") {
			if len(strings.Split(line, "\t")) < 4 {
				continue
			}
			sortedOut = append(sortedOut, line)
		}
	}

	slices.SortStableFunc(sortedOut, func(a, b string) int {
		aInt, err := strconv.Atoi(strings.Split(a, "\t")[3])
		if err != nil {
			panic(err)
		}
		bInt, err := strconv.Atoi(strings.Split(b, "\t")[3])
		if err != nil {
			panic(err)
		}

		return aInt - bInt
	})

	out = strings.Join(sortedOut[len(sortedOut)-20:], "\n")

	os.WriteFile(filepath.Join("/home/ubuntu/selex-revenge/test", filepath.Base(outputPath+parsedPfmPreload2)), []byte(out), 0644)

	err = sk40.recordOutput(out, outputPath+parsedPfmPreload2)
	if err != nil {
		return err
	}

	return nil
}

func (sk40 *Client) ExpectObservedPlot(bI *batch.BInfo, kmerSize int, jmeme bool) error {
	var cutoff = 100
	switch {
	case kmerSize == 10:
		cutoff = 100
	case kmerSize < 10:
		cutoff = 10000
	}
	outPath := filepath.Join(sk40.TempDir, bI.Identifier()+"."+strconv.Itoa(kmerSize))

	var shortPfm string
	switch {
	case jmeme:
		pfm, err := sk40.jmemeEmPfm(bI)
		if err != nil {
			return err
		}
		shortPfm = pfm
	case jmeme == false:
		shortPfm = sk40.findFileBySuffix(trimmedPfm)
	}

	args := []string{
		"spacek40",
		"-" + bI.KmerStrSize() + "N",
		"-kmer",
		"-nogaps",
		"-outname=" + outPath + kmerSpace,
		bI.BakFile(),
		bI.SigFile(),
		strconv.Itoa(kmerSize),
		strconv.Itoa(kmerSize),
		strconv.Itoa(cutoff),
		shortPfm,
	}

	out, err := runCmd(args, sk40.TempDir)
	//if err != nil {
	//	return fmt.Errorf("error running kmerSpace command: %w", err)
	//}

	nOut := strings.Builder{}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "::") {
			nOut.WriteString(line + "\n")
		}
	}
	out = nOut.String()

	err = sk40.recordOutput(out, outPath+"."+strconv.Itoa(kmerSize)+kmerSpaceFiltered)
	if err != nil {
		return err
	}

	x, y, err := sk40.parseKmerOutput(kmerSize)
	if err != nil {
		return err
	}

	err = sk40.expObsScatterPlotChart(bI.Identifier(), strconv.Itoa(kmerSize), jmeme, x, y)
	if err != nil {
		return err
	}

	var yExp []float64
	for _, yVal := range y {
		yExp = append(yExp, math.Exp(yVal))
	}

	corText := "NA"
	rho, p := onlinestats.Spearman(x, yExp)
	log.Println("Rho:", rho, "P:", p, "CorText:", corText)
	corText = strconv.FormatFloat(rho, 'f', 4, 64)

	outFile := sk40.findFileBySuffix(strconv.Itoa(kmerSize) + expObsKmerPlot)
	var destPath string

	var kSizeFolder string
	var kSizeSuffix string
	k := strconv.Itoa(kmerSize)
	switch {
	case jmeme:
		kSizeFolder = k + "em"
		kSizeSuffix = "_em_" + k
	case jmeme == false:
		kSizeFolder = k
		kSizeSuffix = "_" + k
	}

	switch {
	case sk40.OutputMode == Directory:
		destPath = filepath.Join(sk40.RootDir, bI.Identifier()+kSizeSuffix+".png")
	case sk40.OutputMode == Php:
		graphPath := filepath.Join("png", kSizeFolder, bI.Identifier()+kSizeSuffix+".png")
		thumbPath := filepath.Join(sk40.RootDir, "thum", kSizeFolder, bI.Identifier()+kSizeSuffix+"_s.svg")

		err = createThumbnailSubtext(corText, path.Join("/php", "data", graphPath), thumbPath)
		if err != nil {
			return err
		}

		destPath = filepath.Join(sk40.RootDir, graphPath)
	}

	err = sk40.moveFile(outFile, destPath)
	if err != nil {
		return err
	}

	return nil
}

func createThumbnailSubtext(subtext, graphPath, thumbPath string) error {
	rootElem := etree.NewElement("svg")
	rootElem.CreateAttr("xmlns", "http://www.w3.org/2000/svg")
	svg := etree.NewDocumentWithRoot(rootElem)
	img := etree.NewElement("image")
	img.CreateAttr("width", "100%")
	img.CreateAttr("height", "100%")
	img.CreateAttr("href", graphPath)
	txt := etree.NewElement("text")
	txt.CreateAttr("dx", "35%")
	txt.CreateAttr("dy", "100%")
	txt.CreateAttr("style", "font-size:20vw;")
	txt.CreateAttr("stroke", "white")
	txt.CreateAttr("stroke-width", "5")
	txt.CreateAttr("fill", "black")
	txt.CreateAttr("paint-order", "stroke")
	txt.SetText(subtext)
	svg.Root().AddChild(img)
	svg.Root().AddChild(txt)

	err := svg.WriteToFile(thumbPath)
	if err != nil {
		return err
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

	if _, err := r.Read(); err != nil {
		if err == io.EOF {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	maxRows := int(math.Pow(4, float64(kmerSize)))

	for range maxRows {
		record, err := r.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, nil, err
		}

		if len(record) < 4 {
			continue
		}

		xR, err := strconv.ParseFloat(record[2], 64)
		if err != nil {
			continue
		}
		yR, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			continue
		}

		if math.IsNaN(xR) || math.IsInf(xR, 0) || math.IsNaN(yR) || math.IsInf(yR, 0) {
			continue
		}

		if xR <= 0 {
			continue
		}

		x = append(x, xR)
		y = append(y, yR)
	}

	return x, y, nil
}

func (sk40 *Client) jmemeEmPfm(bI *batch.BInfo) (string, error) {
	tPfm, err := sk40.parseTpfmJmeme(bI)
	if err != nil {
		return "", fmt.Errorf("error parsing trimmed pfm: %w", err)
	}

	out, err := runCmd([]string{
		"jmeme_em",
		bI.SigFile(),
		tPfm,
		"0.5",
		"0.0003",
		"--prior",
		"dirichlet",
	}, sk40.TempDir)

	nOut := strings.Builder{}
	record := 0
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "meme_em") || record == 1 {
			record++
			continue
		}

		if 2 <= record && record <= 5 {
			nOut.WriteString(line + "\n")
			record++
		}
	}
	out = nOut.String()

	pfmPath := tPfm + ".meme_em"

	err = sk40.recordOutput(out, pfmPath)
	if err != nil {
		return "", err
	}

	return pfmPath, nil
}

func (sk40 *Client) parseTpfmJmeme(bI *batch.BInfo) (string, error) {
	pfmPath := sk40.findFileBySuffix(trimmedPfm)

	f, err := os.Open(pfmPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	c := csv.NewReader(f)
	c.Comma = '\t'
	c.FieldsPerRecord = -1

	pfmMatrix, err := c.ReadAll()
	if err != nil {
		return "", err
	}

	var resMatrix = make([][]string, len(pfmMatrix))

	for col := range pfmMatrix[0] {
		var rowSum float64
		for row := range pfmMatrix {
			val, err := strconv.ParseFloat(pfmMatrix[row][col], 64)
			if err != nil {
				return "", err
			}
			if val <= 0 {
				pfmMatrix[row][col] = "0"
			}
			rowSum += val
		}

		for row := range pfmMatrix {
			val, err := strconv.ParseFloat(pfmMatrix[row][col], 64)
			if err != nil {
				return "", err
			}
			if rowSum == 0 {
				val = 0
			} else {
				val = val / rowSum
			}
			resMatrix[row] = append(resMatrix[row], strconv.FormatFloat(val, 'f', -1, 64))
		}
	}

	resMatrix = slices.Insert(resMatrix, 0, []string{"4x" + strconv.Itoa(len(bI.Seed))})

	for _, row := range resMatrix {
		log.Println(row)
	}

	const jmemePfmExtension = ".jmeme_em_pfm"

	f2, err := os.Create(pfmPath + jmemePfmExtension)
	if err != nil {
		return "", err
	}
	defer f2.Close()
	c2 := csv.NewWriter(f2)
	c2.Comma = '\t'

	err = c2.WriteAll(resMatrix)
	if err != nil {
		return "", err
	}

	sk40.outputFiles = append(sk40.outputFiles, pfmPath+jmemePfmExtension)

	return pfmPath + jmemePfmExtension, nil
}

func (sk40 *Client) expObsScatterPlotChart(identifier, size string, jmeme bool, x, y []float64) error {
	p := plot.New()
	p.X.Scale = plot.LogScale{}
	p.X.Tick.Marker = plot.LogTicks{Prec: -1}

	p.Title.Text = fmt.Sprintf("%s expected vs observed %s-mer count", identifier, size)

	if jmeme {
		p.Title.Text += " jmeme"
	}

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
