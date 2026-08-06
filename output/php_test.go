package output

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestPHP(t *testing.T) {
	Convey("Given two directories", t, func() {
		dir1 := t.TempDir()
		dir2 := t.TempDir()

		Convey("We can move files between them", func() {
			_ = os.WriteFile(filepath.Join(dir1, "nameA"), []byte("nameA"), 0777)
			fileSrc, err := os.Stat(filepath.Join(dir1, "nameA"))
			So(err, ShouldBeNil)
			So(fileSrc, ShouldNotBeNil)

			fileDst, err := os.Stat(filepath.Join(dir2, "nameA"))
			So(fileDst, ShouldBeNil)
			So(err, ShouldNotBeNil)

			err = moveFile(filepath.Join(dir1, "nameA"), filepath.Join(dir2, "nameA"))
			fileSrc, err = os.Stat(filepath.Join(dir1, "nameA"))
			So(err, ShouldNotBeNil)
			So(fileSrc, ShouldBeNil)

			fileDst, err = os.Stat(filepath.Join(dir2, "nameA"))
			So(fileDst, ShouldNotBeNil)
			So(err, ShouldBeNil)

		})
	})

	Convey("Given an SVG file", t, func() {
		srcDir := t.TempDir()
		content, err := os.ReadFile("testSrc.svg")
		So(err, ShouldBeNil)
		_ = os.WriteFile(filepath.Join(srcDir, "nameA"), content, 0777)
		destDir := t.TempDir()

		Convey("You can prune the svg to a give size and a specific svgGroup in a new dir", func() {
			svg, err := pruneSvg(
				filepath.Join(srcDir, "nameA"),
				"group4",
				"1600",
				"100",
				filepath.Join(destDir, "nameB"),
			)
			So(err, ShouldBeNil)
			So(svg, ShouldNotBeNil)
			So(svg, ShouldEqual, filepath.Join(destDir, "nameB.svg"))
			newContent, err := os.ReadFile(filepath.Join(destDir, "nameB.svg"))
			correctResult, _ := os.ReadFile("testDst.svg")
			So(newContent, ShouldEqual, correctResult)
		})

	})
}
