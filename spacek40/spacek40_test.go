package spacek40

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/internal"
	"strconv"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFullLogos(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI, _ := internal.InitTestFiles(t, testId)
		Convey("I can run full logos in PHP mode", func() {
			sk40 := initSp40Output(t, Php)
			runTestFullLogos(bI, sk40, testId)
			Convey("I can then run PFM", func() {
				runTestPfm(bI, sk40, testId)
				Convey("I can generate preload PFM", func() {
					runTestPrePlotProcessing(bI, sk40, testId)
					Convey("I can generate the middle graph plots", func() {
						runTestExpectedObservedPlot(bI, sk40, testId)
						runTestTotalDinucPlot(bI, sk40, testId)
						runTestKmerHeatmapPlot(bI, sk40, testId)
					})
				})
			})
		})
		Convey("I can run full logos in Dir mode", func() {
			sk40 := initSp40Output(t, Directory)
			runTestFullLogos(bI, sk40, testId)
			Convey("I can then run PFM", func() {
				runTestPfm(bI, sk40, testId)
				Convey("I can generate preload PFM", func() {
					runTestPrePlotProcessing(bI, sk40, testId)
					Convey("I can generate the middle graph plots", func() {
						runTestExpectedObservedPlot(bI, sk40, testId)
						runTestTotalDinucPlot(bI, sk40, testId)
						runTestKmerHeatmapPlot(bI, sk40, testId)
					})
				})
			})
		})
	})
}

func TestKmerSpace(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI, _ := internal.InitTestFiles(t, testId)
		Convey("I can run kmer space in PHP mode", func() {
			sk40 := initSp40Output(t, Php)
			runTestKmerSpace(bI, sk40, testId)
		})
		Convey("I can run kmer space in Dir mode", func() {
			sk40 := initSp40Output(t, Directory)
			runTestKmerSpace(bI, sk40, testId)
		})
	})
}

func TestAutoSeed(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI, _ := internal.InitTestFiles(t, testId)
		Convey("I can run autoseed in PHP mode", func() {
			sk40 := initSp40Output(t, Php)
			runTestAutoSeed(bI, sk40, testId)
		})
		Convey("I can run autoseed in Dir mode", func() {
			sk40 := initSp40Output(t, Directory)
			runTestAutoSeed(bI, sk40, testId)
		})
	})
}

func TestTempDir(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		_, _ = internal.InitTestFiles(t, testId)
		Convey("I can create a Temp dir in PHP mode", func() {
			sk40 := initSp40Output(t, Php)
			runTempDirTests(t, sk40)
		})
		Convey("I can create a Temp dir in Dir mode", func() {
			sk40 := initSp40Output(t, Directory)
			runTempDirTests(t, sk40)
		})
	})
}

func initSp40Output(t *testing.T, mode OutMode) *Client {
	log.SetOutput(io.Discard)
	sk40 := New(mode, t.TempDir(), t.TempDir())
	if mode == Php {
		internal.CreatePHPOutputDirStructure(sk40.RootDir)
	}
	return sk40
}

func runTestFullLogos(bI *batch.BInfo, sk40 *Client, testId string) {
	_, err := sk40.FullLogosCmd(bI, 200)
	So(err, ShouldBeNil)

	paths := fullLogosTestOutputs(bI, sk40)

	for _, p := range paths {
		So(fileExists(p), ShouldBeTrue)

		var oMode string
		switch sk40.OutputMode {
		case Directory:
			oMode = "dir"
		case Php:
			oMode = "php"
		}

		f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(p)))
		So(err, ShouldBeNil)

		f2, err := os.ReadFile(p)
		So(err, ShouldBeNil)

		var equalLen, equalContent bool
		switch {
		case strings.HasSuffix(p, "ADM_riverlake_logo.svg"):
			equalLen, equalContent = internal.CompareFiles(string(f1), string(f2), 10, 5)
		default:
			equalLen, equalContent = internal.CompareFiles(string(f1), string(f2), 10, 0)
		}

		So(equalLen, ShouldBeTrue)
		So(equalContent, ShouldBeTrue)

	}
}

func runTestPfm(bI *batch.BInfo, sk40 *Client, testId string) {
	err := sk40.PFM(bI)
	So(err, ShouldBeNil)

	pfmFile := bI.Identifier() + trimmedPfm
	pfmPngfile := bI.Identifier() + trimmedPfmLogo
	var oMode string
	switch sk40.OutputMode {
	case Directory:
		oMode = "dir"
		pfmFile = filepath.Join(sk40.RootDir, pfmFile)
		pfmPngfile = filepath.Join(sk40.RootDir, pfmPngfile)
	case Php:
		oMode = "php"
		pfmFile = filepath.Join(sk40.RootDir, "pfm", "shortspacek", pfmFile)
		pfmPngfile = filepath.Join(sk40.RootDir, "png", "shortpfm", pfmPngfile)
	}

	for _, p := range []string{pfmFile} {
		So(fileExists(p), ShouldBeTrue)

		f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(p)))
		So(err, ShouldBeNil)

		f2, err := os.ReadFile(p)
		So(err, ShouldBeNil)

		equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 10, 0)

		So(equalLen, ShouldBeTrue)
		So(equalContent, ShouldBeTrue)
	}

}

func runTestPrePlotProcessing(bI *batch.BInfo, sk40 *Client, id string) {
	err := sk40.PrePlotProcessing(bI)
	So(err, ShouldBeNil)
}

func runTestExpectedObservedPlot(bI *batch.BInfo, sk40 *Client, testId string) {
	var jmeme bool
	for _, size := range []int{6, 8, 10, 11} {
		if size == 11 {
			size = 10
			jmeme = true
		}

		Convey(fmt.Sprintf("Given a size of %d and a %t jmeme: I can create the expected observed plots", size, jmeme), func() {
			err := sk40.ExpectObservedPlot(bI, size, jmeme)
			So(err, ShouldBeNil)

			var kSizeFolder string
			var kSizeSuffix string
			k := strconv.Itoa(size)
			switch jmeme {
			case true:
				kSizeFolder = k + "em"
				kSizeSuffix = "_em_" + k
			case false:
				kSizeFolder = k
				kSizeSuffix = "_" + k
			}

			var oMode string
			var files = []string{}
			switch sk40.OutputMode {
			case Directory:
				oMode = "dir"
				files = []string{
					filepath.Join(sk40.RootDir, bI.Identifier()+kSizeSuffix+".png"),
				}
			case Php:
				oMode = "php"
				files = []string{
					filepath.Join(sk40.RootDir, "png", kSizeFolder, bI.Identifier()+kSizeSuffix+".png"),
					filepath.Join(sk40.RootDir, "thum", kSizeFolder, bI.Identifier()+kSizeSuffix+"_s.svg"),
				}
			}

			for _, f := range files {
				So(fileExists(f), ShouldBeTrue)

				f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(f)))
				So(err, ShouldBeNil)

				f2, err := os.ReadFile(f)
				So(err, ShouldBeNil)

				equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 0, 0)

				So(equalLen, ShouldBeTrue)
				So(equalContent, ShouldBeTrue)
			}
		})
	}
}

func runTestTotalDinucPlot(bI *batch.BInfo, sk40 *Client, testId string) {
	Convey("I can create the total dinuc plots for "+testId, func() {
		err := sk40.TotalDinucPlotter(bI)
		So(err, ShouldBeNil)

		var oMode string
		var files []string
		switch sk40.OutputMode {
		case Directory:
			oMode = "dir"
			files = append(files, filepath.Join(sk40.RootDir, bI.Identifier()+".dinuc.svg"))
		case Php:
			oMode = "php"
			files = []string{
				filepath.Join(sk40.RootDir, "png", "dinuc", bI.Identifier()+".dinuc.svg"),
				filepath.Join(sk40.RootDir, "thum", "dinuc", bI.Identifier()+".dinuc_s.svg"),
			}
		}

		for _, f := range files {
			So(fileExists(f), ShouldBeTrue)

			f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(f)))
			So(err, ShouldBeNil)

			f2, err := os.ReadFile(f)
			So(err, ShouldBeNil)

			equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 0, 0)

			So(equalLen, ShouldBeTrue)
			So(equalContent, ShouldBeTrue)
		}

	})
}

func runTestKmerHeatmapPlot(bI *batch.BInfo, sk40 *Client, testId string) {
	Convey("I can create the KmerHeatmap plots for: "+testId, func() {
		err := sk40.KmerHeatmapPlotter(bI)
		So(err, ShouldBeNil)

		var oMode string
		var files []string
		switch sk40.OutputMode {
		case Directory:
			oMode = "dir"
			files = []string{
				filepath.Join(sk40.RootDir, bI.Identifier()+kmerHeatmapPlot),
			}
		case Php:
			oMode = "php"
			files = []string{
				filepath.Join(sk40.RootDir, "png", "10merspace", bI.Identifier()+kmerHeatmapPlot),
				filepath.Join(sk40.RootDir, "thum", "10merspace", bI.Identifier()+kmerHeatmapThumb),
			}
		}

		for _, f := range files {
			So(fileExists(f), ShouldBeTrue)

			f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(f)))
			So(err, ShouldBeNil)

			f2, err := os.ReadFile(f)
			So(err, ShouldBeNil)

			equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 0, 0)

			So(equalLen, ShouldBeTrue)
			So(equalContent, ShouldBeTrue)
		}
	})
}

func fullLogosTestOutputs(bI *batch.BInfo, sk40 *Client) (paths []string) {
	fnames := []string{
		"_one_hit.svg",
		"_dinucdep_sub_s.svg",
		".svg",
		"_ADM_riverlake_logo.svg",
	}

	for i, f := range fnames {
		switch sk40.OutputMode {
		case Directory:
			paths = append(paths, filepath.Join(sk40.RootDir, bI.Identifier()+f))
		case Php:
			switch i {
			case 0:
				paths = append(paths, filepath.Join(
					sk40.RootDir,
					"png",
					"onehit",
					bI.Identifier()+f,
				))
			case 1:
				paths = append(paths, filepath.Join(
					sk40.RootDir,
					"thum",
					"dinucdep_sub",
					bI.Identifier()+f,
				))
			case 2:
				paths = append(paths, filepath.Join(
					sk40.RootDir,
					"svg",
					"svg",
					bI.Identifier()+f,
				))
			case 3:
				paths = append(paths, filepath.Join(
					sk40.RootDir,
					"png",
					"ADM_riverlake",
					bI.Identifier()+f,
				))
			}
		}
	}

	return
}

func runTestKmerSpace(bI *batch.BInfo, sk40 *Client, testId string) {
	for _, c := range bI.CycleIterations() {
		Convey("with cycle: "+c, func() {
			err := bI.SetCycle(c)
			So(err, ShouldBeNil)
			internal.InitSequenceFiles(bI)
			err = sk40.KmerSpace(bI, false)
			So(err, ShouldBeNil)

			p := bI.SimpleIdentifier() + "_sig.seq_Kmer_summary10to10.svg"

			var oMode string
			switch sk40.OutputMode {
			case Directory:
				p = filepath.Join(sk40.RootDir, p)
				oMode = "dir"
			case Php:
				p = filepath.Join(sk40.RootDir, "svg", "kmerspace10", p)
				oMode = "php"
			}

			So(fileExists(p), ShouldBeTrue)

			f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(p)))
			So(err, ShouldBeNil)

			f2, err := os.ReadFile(p)
			So(err, ShouldBeNil)

			equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 10, 0)

			So(equalLen, ShouldBeTrue)
			So(equalContent, ShouldBeTrue)
		})
	}
}

func runTestAutoSeed(bI *batch.BInfo, sk40 *Client, testId string) {
	seeds, err := sk40.AutoSeedGenFork(bI, false)
	So(err, ShouldBeNil)
	So(seeds, ShouldNotBeEmpty)
	So(seeds, ShouldContain, "TGCTTTCTAG")

	for _, c := range bI.CycleIterations() {
		Convey("with cycle: "+c, func() {
			err = bI.SetCycle(c)
			So(err, ShouldBeNil)
			internal.InitSequenceFiles(bI)
			seeds, err = sk40.AutoSeedGenFork(bI, false)
			So(err, ShouldBeNil)

			origDest := sk40.RootDir
			tmpDir, err := sk40.CreateTmpDir()
			So(err, ShouldBeNil)
			sk40.RootDir = tmpDir

			for i, s := range seeds {
				err = bI.SetSeed(s)
				So(err, ShouldBeNil)
				err = sk40.AutoSeedStep(bI, strconv.Itoa(i))
				So(err, ShouldBeNil)
			}

			sk40.RootDir = origDest
			err = sk40.AutoSeedJoin(bI, tmpDir)
			So(err, ShouldBeNil)

			p := ""
			oMode := ""
			switch sk40.OutputMode {
			case Directory:
				p = filepath.Join(sk40.RootDir, outputBaseName(bI)+".svg")
				oMode = "dir"
			case Php:
				p = filepath.Join(sk40.RootDir, "svg", "totalauto_logos", outputBaseName(bI)+"_logos.svg")
				oMode = "php"
			}

			So(fileExists(p), ShouldBeTrue)

			f1, err := internal.GetTestFileContents(filepath.Join("outputs", testId, oMode, filepath.Base(p)))
			So(err, ShouldBeNil)

			f2, err := os.ReadFile(p)
			So(err, ShouldBeNil)

			equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 10, 0)

			So(equalLen, ShouldBeTrue)
			So(equalContent, ShouldBeTrue)
		})
	}
}

func runTempDirTests(t *testing.T, sk40 *Client) {
	path, err := sk40.CreateTmpDir()
	So(err, ShouldBeNil)
	So(filepath.Dir(path), ShouldEqual, sk40.RootDir)
	So(fileExists(path), ShouldBeTrue)

	Convey("I can delete the dir", func() {
		err = DeleteTmpDir(path)
		So(err, ShouldBeNil)
		So(fileExists(path), ShouldBeFalse)
	})

	Convey("I can't delete directories that don't follow the expected naming scheme", func() {
		p2 := t.TempDir()
		err = DeleteTmpDir(p2)
		So(err, ShouldNotBeNil)

		err = os.Mkdir(filepath.Join(p2, "test_dir"), os.ModePerm)
		So(err, ShouldBeNil)
		err = DeleteTmpDir(p2)
		So(err, ShouldNotBeNil)
	})

}
