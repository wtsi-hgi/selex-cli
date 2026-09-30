package internal

import (
	"bytes"
	"embed"
	_ "embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"strings"
)

//go:embed outputs
var outputsDir embed.FS

//go:embed batch-files
var batchDir embed.FS

//go:embed sequence-files
var seqDir embed.FS

func GetTestFileContents(batchId, outputMode, fileName string) ([]byte, error) {
	var foundFile []byte
	path := filepath.Join("outputs", batchId, outputMode)

	var walkTree func(rootDir string, obj fs.DirEntry)
	walkTree = func(rootDir string, obj fs.DirEntry) {
		if foundFile != nil {
			return
		}
		if !obj.IsDir() {
			if obj.Name() == fileName {
				foundFile, _ = outputsDir.ReadFile(filepath.Join(rootDir, obj.Name()))
			}
			return
		}

		pathSelf := filepath.Join(rootDir, obj.Name())
		f, _ := outputsDir.ReadDir(pathSelf)
		for _, file := range f {
			walkTree(pathSelf, file)
		}
	}

	paths, _ := outputsDir.ReadDir(path)
	for _, file := range paths {
		walkTree(path, file)
	}

	if foundFile == nil {
		return nil, fmt.Errorf("file %s not found", fileName)
	}

	return foundFile, nil
}

func GetTestBatchFile(testId string) (rows []*batch.BInfo, err error) {
	data, err := batchDir.ReadFile(filepath.Join("batch-files", testId+".txt"))
	if err != nil {
		return nil, err
	}

	b, err := batch.NewBatch(testId + ".txt")
	if err != nil {
		return nil, err
	}
	err = b.LoadReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	err = b.ParseHeader()
	if err != nil {
		return nil, err
	}

	for b.Rows() {
		info, err := b.Info()
		if err != nil {
			return nil, err
		}
		rows = append(rows, info)
	}
	return
}

func GetAllBatchFiles() (rows [][]*batch.BInfo, err error) {
	batchFiles := []string{"TestOne", "TestOne-autogen"}

	for _, bF := range batchFiles {
		bFRows, err := GetTestBatchFile(bF)
		if err != nil {
			return nil, err
		}
		rows = append(rows, bFRows)
	}
	return rows, nil
}

func CreateSequenceFile(path string) (err error) {
	seqPath := filepath.Join("sequence-files", filepath.Base(path))
	data, err := seqDir.ReadFile(seqPath)
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	if err != nil {
		return err
	}

	return
}

func CreateBatchFile(path string) error {
	batchPath := filepath.Join("batch-files", filepath.Base(path))
	data, err := batchDir.ReadFile(batchPath)
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(data)
	if err != nil {
		return err
	}

	return nil
}

func CreatePHPOutputDirStructure(path string) {
	dirs := []string{
		"text",
		"text/spacek_log",
		"text/tenmer",
		"text/comp8f_r2",
		"text/comp6nf_r2",
		"text/runner_log",
		"text/comp10",
		"text/runner_http",
		"text/comp8nf_r2",
		"text/comp6",
		"text/comp10nf_r2",
		"text/dinuc",
		"text/grp_comp6",
		"text/comp10f_r2",
		"text/comp8",
		"text/grp_comp8",
		"text/grp_comp10",
		"text/comp6f_r2",
		"text/totalautomodel_log",
		"svg",
		"svg/svg",
		"svg/ADM_riverlake",
		"svg/onehit",
		"svg/logo",
		"svg/onehit_exp",
		"svg/ADM_riverlake_bg_correct",
		"svg/automodel",
		"svg/ADM",
		"svg/seq_qual",
		"svg/shortempfm",
		"svg/kmerspace10",
		"svg/shortpfm",
		"svg/totalautomodel",
		"svg/xyplot6m",
		"svg/totalauto_logos",
		"svg/xyplot8mg",
		"svg/adv",
		"svg/tam_refinedmodel",
		"svg/totalauto_logo",
		"svg/kmerspace",
		"svg/dinucdep",
		"svg/xyplot10m",
		"svg/xyplot10mg",
		"svg/dinucdep_sub",
		"svg/xyplot6mg",
		"svg/xyplot8m",
		"sequence",
		"r_script",
		"sequence_fastq",
		"png",
		"png/8",
		"png/10merspace",
		"png/ADM_riverlake",
		"png/onehit",
		"png/onehit_exp",
		"png/ADM_riverlake_bg_correct",
		"png/6",
		"png/shortempfm",
		"png/shortpfm",
		"png/10em",
		"png/dinuc",
		"png/grp_comp6",
		"png/dinucdep",
		"png/grp_comp8",
		"png/dinuc_sub",
		"png/grp_comp10",
		"png/dinucdep_sub",
		"png/10",
		"resource",
		"pfm",
		"pfm/tam_longmodel",
		"pfm/ADM_riverlake",
		"pfm/eminput",
		"pfm/tam_refinedmodel",
		"pfm/spacek",
		"pfm/tam_shortmodel",
		"pfm/shortspacek",
		"pfm/em",
		"sequence_info",
		"thum",
		"thum/8",
		"thum/10merspace",
		"thum/6",
		"thum/10em",
		"thum/dinuc",
		"thum/dinucdep",
		"thum/dinuc_sub",
		"thum/dinucdep_sub",
		"thum/10",
	}
	for _, p := range dirs {
		p = filepath.Join(path, p)
		err := os.MkdirAll(p, os.ModePerm)
		if err != nil {
			panic(err)
		}
	}
}

func CompareFiles(file1, file2 string, startTrim, endTrim int) (equalLen, equalContent bool) {
	lines1, lines2 := strings.Split(file1, "\n"), strings.Split(file2, "\n")
	equalLen = len(lines1) == len(lines2)

	for i := range lines1 {
		if i < startTrim || i > (len(lines1)-endTrim) {
			continue
		}
		if lines1[i] != lines2[i] {
			equalContent = false
			return
		}
	}

	equalContent = true
	return
}
