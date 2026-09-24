package internal

import (
	"bytes"
	"embed"
	_ "embed"
	"fmt"
	"io/fs"
	"path/filepath"
	"selex-cli/batch"
	"strings"

	. "github.com/smartystreets/goconvey/convey"
)

//go:embed outputs
var outputsDir embed.FS

//go:embed batch-files
var batchFilesDir embed.FS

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
	data, err := batchFilesDir.ReadFile(filepath.Join("batch-files", testId+".txt"))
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

func compareFiles(file1, file2 string, startTrim, endTrim int) {
	Convey("Given two file outputs", func() {
		lines1, lines2 := strings.Split(file1, "\n"), strings.Split(file2, "\n")
		So(len(lines1), ShouldEqual, len(lines2))

		for i := range lines1 {
			if i < startTrim || i > endTrim {
				continue
			}
			So(lines1[i], ShouldEqual, lines2[i])
		}

	})
}
