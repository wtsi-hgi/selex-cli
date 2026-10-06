package spacek40

import (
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
		bI := initTest(t, testId)
		Convey("I can run full logos in PHP mode", func() {
			sk40 := initSp40Output(t, Php)
			runTestFullLogos(bI, sk40, testId)
			Convey("I can then run PFM", func() {
				runTestPfm(bI, sk40, testId)
			})
		})
		Convey("I can run full logos in Dir mode", func() {
			sk40 := initSp40Output(t, Directory)
			runTestFullLogos(bI, sk40, testId)
			Convey("I can then run PFM", func() {
				runTestPfm(bI, sk40, testId)
			})
		})
	})
}

func TestKmerSpace(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI := initTest(t, testId)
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
		bI := initTest(t, testId)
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
		_ = initTest(t, testId)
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

func initTest(t *testing.T, testId string) (bI *batch.BInfo) {
	seqTmpDir := t.TempDir()
	batch.SequencesDir = seqTmpDir

	r, err := internal.GetTestBatchFile(testId)
	So(err, ShouldBeNil)
	So(r, ShouldNotBeEmpty)
	bI = r[0i]

	sk40Path := t.TempDir()
	err = internal.CreateSk40MockExec(sk40Path, testId)
	So(err, ShouldBeNil)

	val := os.Getenv("PATH")
	err = os.Setenv("PATH", sk40Path+":"+val)
	So(err, ShouldBeNil)

	initSequenceFiles(bI)

	return
}

func initSequenceFiles(bI *batch.BInfo) {
	err := internal.CreateSequenceFile(bI.BakFile())
	So(err, ShouldBeNil)
	err = internal.CreateSequenceFile(bI.SigFile())
	So(err, ShouldBeNil)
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
	err := sk40.FullLogosCmd(bI, 200)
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

		f1, err := internal.GetTestFileContents(testId, oMode, filepath.Base(p))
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

	pfmFile := bI.Identifier() + "_short.pfm"
	pfmPngfile := bI.Identifier() + "_short.pfm.png"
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

		f1, err := internal.GetTestFileContents(testId, oMode, filepath.Base(p))
		So(err, ShouldBeNil)

		f2, err := os.ReadFile(p)
		So(err, ShouldBeNil)

		equalLen, equalContent := internal.CompareFiles(string(f1), string(f2), 10, 0)

		So(equalLen, ShouldBeTrue)
		So(equalContent, ShouldBeTrue)
	}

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
			initSequenceFiles(bI)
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

			f1, err := internal.GetTestFileContents(testId, oMode, filepath.Base(p))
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
			initSequenceFiles(bI)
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

			f1, err := internal.GetTestFileContents(testId, oMode, filepath.Base(p))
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
	})

}
