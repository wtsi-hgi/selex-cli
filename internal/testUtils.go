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
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

//go:embed outputs
var outputsDir embed.FS

//go:embed batch-files
var batchDir embed.FS

//go:embed sequence-files
var seqDir embed.FS

//go:embed exec/spacek40
var sk40Exec string

func GetTestFileContents(batchId, outputMode, fileName string) ([]byte, error) {
	foundFile := getFiles(batchId, outputMode)[fileName]

	if foundFile == nil {
		return nil, fmt.Errorf("file %s not found", fileName)
	}

	return foundFile, nil
}

func getFiles(batchId, outputMode string) map[string][]byte {
	files := make(map[string][]byte)
	path := filepath.Join("outputs", batchId, outputMode)

	var walkTree func(rootDir string, obj fs.DirEntry)
	walkTree = func(rootDir string, obj fs.DirEntry) {
		if !obj.IsDir() {
			file, _ := outputsDir.ReadFile(filepath.Join(rootDir, obj.Name()))
			files[filepath.Base(obj.Name())] = file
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

	return files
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

// CompareFiles compares the content strings of file1 and file2 while optionally trimming the start and end of the file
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

func CreateSk40MockExec(dir, testId string) error {
	f, err := os.Create(filepath.Join(dir, "spacek40"))
	if err != nil {
		return err
	}
	defer f.Close()

	err = os.Chmod(filepath.Join(dir, "spacek40"), 0o700)
	if err != nil {
		return err
	}

	_, err = f.WriteString(sk40Exec)
	if err != nil {
		return err
	}

	files := getFiles(testId, "dir")
	for k, file := range files {
		f, err = os.Create(filepath.Join(dir, k))
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = f.Write(file)
		if err != nil {
			return err
		}
	}

	return nil
}

func InitTestFiles(t *testing.T, testId string) (bI *batch.BInfo, seqDir string) {
	seqTmpDir := t.TempDir()
	batch.SequencesDir = seqTmpDir

	r, err := GetTestBatchFile(testId)
	So(err, ShouldBeNil)
	So(r, ShouldNotBeEmpty)
	bI = r[0i]

	sk40Path := t.TempDir()
	err = CreateSk40MockExec(sk40Path, testId)
	So(err, ShouldBeNil)

	val := os.Getenv("PATH")
	err = os.Setenv("PATH", sk40Path+":"+val)
	So(err, ShouldBeNil)

	InitSequenceFiles(bI)

	return bI, seqTmpDir
}

func InitSequenceFiles(bI *batch.BInfo) {
	err := CreateSequenceFile(bI.BakFile())
	So(err, ShouldBeNil)
	err = CreateSequenceFile(bI.SigFile())
	So(err, ShouldBeNil)
}

func CheckFileExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}
	return true
}
