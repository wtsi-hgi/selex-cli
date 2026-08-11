package output

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/spacek40"
	"slices"
	"strconv"
	"strings"

	"github.com/beevik/etree"
)

type ToPhp struct {
	sk40     *spacek40.Spacek40
	batchRow *batch.BInfo
	phpRoot  string
}

func NewPHP(sk40 *spacek40.Spacek40, batchRow *batch.BInfo, phpRoot string) *ToPhp {
	return &ToPhp{
		sk40:     sk40,
		batchRow: batchRow,
		phpRoot:  phpRoot,
	}
}

// IntegrateToPHPRoot() will crop the files created by a spacek40 command and row and then move the to where the php server expects them.
func (p *ToPhp) IntegrateToPHPRoot() error {
	outFiles := p.sk40.OutputFiles()
	logoIdx := slices.IndexFunc(outFiles, func(s string) bool { return strings.HasSuffix(s, "_sig.seq_logo.svg") })
	logoFile := outFiles[logoIdx]

	shortPfmLogoIdx := slices.IndexFunc(outFiles, func(s string) bool { return strings.HasSuffix(s, "_short.pfm.png") })
	shortPfmLogoFile := outFiles[shortPfmLogoIdx]

	shortPfmIdx := slices.IndexFunc(outFiles, func(s string) bool { return strings.HasSuffix(s, "_short.pfm") })
	shortPfmFile := outFiles[shortPfmIdx]

	files := []string{}

	oneHitLogo, err := pruneSvg(
		logoFile,
		"group4",
		"1600",
		"100",
		filepath.Join(
			p.phpRoot,
			strings.Join([]string{
				BaseFileName(p.batchRow),
				"one",
				"hit",
			}, "_"),
		),
	)
	if err != nil {
		return err
	}
	files = append(files, oneHitLogo)

	dinucFile, err := pruneSvg(
		logoFile,
		"group_Dinucleotide_dependencies",
		"700",
		"525",
		filepath.Join(
			p.phpRoot,
			strings.Join([]string{
				BaseFileName(p.batchRow),
				"dinucdep",
				"sub",
				"s",
			}, "_"),
		),
	)
	if err != nil {
		return err
	}
	files = append(files, dinucFile)

	for _, file := range files {
		f, err := convertToPng(file)
		if err != nil {
			return err
		}

		switch {
		case strings.HasSuffix(f, "one_hit.png"):
			err = moveFile(f, filepath.Join(p.phpRoot, "png", "onehit", filepath.Base(f)))
			if err != nil {
				return err
			}
		case strings.HasSuffix(f, "dinucdep_sub_s.png"):
			err = moveFile(f, filepath.Join(p.phpRoot, "thum", "dinucdep_sub", filepath.Base(f)))
			if err != nil {
				return err
			}
		}
	}

	err = moveFile(logoFile, filepath.Join(
		p.phpRoot,
		"svg",
		"svg",
		BaseFileName(p.batchRow)+".svg",
	))
	if err != nil {
		return err
	}

	err = moveFile(shortPfmLogoFile, filepath.Join(p.phpRoot, "png", "shortpfm", filepath.Base(shortPfmLogoFile)))
	if err != nil {
		return err
	}

	err = moveFile(shortPfmFile, filepath.Join(p.phpRoot, "pfm", "shortspacek", filepath.Base(shortPfmFile)))
	if err != nil {
		return err
	}

	admRiverLakeIdx := slices.IndexFunc(outFiles, func(s string) bool { return strings.HasSuffix(s, "_sig.seq_ADM_riverlake_logo.svg") })
	admRiverLakeFile := outFiles[admRiverLakeIdx]
	err = moveFile(admRiverLakeFile, filepath.Join(p.phpRoot, "png", "ADM_riverlake", BaseFileName(p.batchRow)+"_ADM_riverlake_logo.svg"))
	if err != nil {
		return err
	}

	return nil
}

// pruneSvg removes all elements of the svg save for the one passed through svgGroup and crops it to the width
// and height provided and places the file on the destPath.
func pruneSvg(sourcePath, svgGroup, width, height, destPath string) (string, error) {
	destPath = destPath + ".svg"
	svg := etree.NewDocument()
	err := svg.ReadFromFile(sourcePath)
	if err != nil {
		return "", err
	}

	root := svg.Root()
	root.SelectAttr("width").Value = width
	root.SelectAttr("height").Value = height
	for _, elem := range root.ChildElements() {
		id := elem.SelectAttrValue("id", "nil")
		if id != svgGroup {
			root.RemoveChild(elem)
			continue
		}

		minTranslate := 10000.0
		for _, groupChildren := range elem.ChildElements() {
			groupChildren.SelectAttrValue("x", "10000")
			x, err := strconv.ParseFloat(groupChildren.SelectAttrValue("x", "100000"), 32)
			if err != nil {
				return "", err
			}
			minTranslate = min(minTranslate, x)
		}
		elem.SelectAttr("transform").Value = "translate(-" + fmt.Sprintf("%f", minTranslate) + ",0" + ")"
	}

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		_ = os.WriteFile(filepath.Join(destPath), []byte{}, 0777)
	} else {
		err := os.Remove(destPath)
		if err != nil {
			return "", err
		}
	}

	output, err := svg.WriteToBytes()

	err = os.WriteFile(destPath, output, 0777)

	return destPath, nil
}

// convertToPng converts the srcPath file into a png using imagemagick
func convertToPng(srcPath string) (string, error) {
	fName := filepath.Base(srcPath)
	extPos := strings.LastIndexByte(fName, '.')
	basename := fName[:extPos]

	destPath := filepath.Join(filepath.Dir(srcPath), basename+".png")
	cmd := exec.Command("convert", srcPath, destPath)

	_, err := cmd.Output()
	if err != nil {
		return "", err
	}

	err = os.Remove(srcPath)
	if err != nil {
		return "", err
	}

	return destPath, nil
}

func moveFile(sourcePath, destPath string) error {
	inputFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer inputFile.Close()

	outputFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer outputFile.Close()

	_, err = io.Copy(outputFile, inputFile)
	if err != nil {
		return err
	}

	inputFile.Close()
	err = os.Remove(sourcePath)
	if err != nil {
		return err
	}
	return nil
}

func BaseFileName(batchRow *batch.BInfo) string {
	return strings.Join([]string{
		batchRow.Barcode,
		batchRow.Batch,
		batchRow.Seed,
		"m" + strconv.Itoa(batchRow.Mul),
		"c" + batchRow.Cycle,
	}, "_")
}
