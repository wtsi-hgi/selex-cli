package internal

import (
	"embed"
	_ "embed"
	"io/fs"
	"path/filepath"
	"strings"

	. "github.com/smartystreets/goconvey/convey"
)

//go:embed outputs
var dir embed.FS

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
				foundFile, _ = dir.ReadFile(filepath.Join(rootDir, obj.Name()))
			}
			return
		}

		pathSelf := filepath.Join(rootDir, obj.Name())
		f, _ := dir.ReadDir(pathSelf)
		for _, file := range f {
			walkTree(pathSelf, file)
		}
	}

	paths, _ := dir.ReadDir(path)
	for _, file := range paths {
		walkTree(path, file)
	}

	return nil, nil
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
