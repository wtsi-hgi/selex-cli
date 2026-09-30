package spacek40

import (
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
		Convey("I can run full logos + PFM in PHP mode", func() {
			initSp40Output(t, Php)
			runTestFullLogos(bI, testId)
			runTestPfm(bI, testId)
		})
		Convey("I can run full logos + PFM in Dir mode", func() {
			initSp40Output(t, Directory)
			runTestFullLogos(bI, testId)
			runTestPfm(bI, testId)
		})
	})
}

func TestKmerSpace(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI := initTest(t, testId)
		Convey("I can run kmer space in PHP mode", func() {
			initSp40Output(t, Php)
			runTestKmerSpace(bI, testId)
		})
		Convey("I can run kmer space in Dir mode", func() {
			initSp40Output(t, Directory)
			runTestKmerSpace(bI, testId)
		})
	})
}

func TestAutoSeed(t *testing.T) {
	Convey("Given a TestOne batch file with one bI row", t, func() {
		testId := "TestOne"
		bI := initTest(t, testId)
		Convey("I can run autoseed in PHP mode", func() {
			initSp40Output(t, Php)
			runTestAutoSeed(bI, testId)
		})
		Convey("I can run autoseed in Dir mode", func() {
			initSp40Output(t, Directory)
			runTestAutoSeed(bI, testId)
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

	initSequenceFiles(bI)

	return
}

func initSequenceFiles(bI *batch.BInfo) {
	err := internal.CreateSequenceFile(bI.BakFile())
	So(err, ShouldBeNil)
	err = internal.CreateSequenceFile(bI.SigFile())
	So(err, ShouldBeNil)
}

func initSp40Output(t *testing.T, mode outMode) {
	RootDir = t.TempDir()
	TempDir = t.TempDir()
	outputFiles = []string{}
	if mode == Php {
		internal.CreatePHPOutputDirStructure(RootDir)
	}
	OutputMode = mode
}

func runTestFullLogos(bI *batch.BInfo, testId string) {
	err := FullLogosCmd(bI, 200)
	So(err, ShouldBeNil)

	paths := fullLogosTestOutputs(bI)

	for _, p := range paths {
		So(fileExists(p), ShouldBeTrue)

		var oMode string
		switch OutputMode {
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

func runTestPfm(bI *batch.BInfo, testId string) {
	err := PFM(bI)
	So(err, ShouldBeNil)

	pfmFile := bI.Identifier() + "_short.pfm"
	pfmPngfile := bI.Identifier() + "_short.pfm.png"
	var oMode string
	switch OutputMode {
	case Directory:
		oMode = "dir"
		pfmFile = filepath.Join(RootDir, pfmFile)
		pfmPngfile = filepath.Join(RootDir, pfmPngfile)
	case Php:
		oMode = "php"
		pfmFile = filepath.Join(RootDir, "pfm", "shortspacek", pfmFile)
		pfmPngfile = filepath.Join(RootDir, "png", "shortpfm", pfmPngfile)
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

func fullLogosTestOutputs(bI *batch.BInfo) (paths []string) {
	fnames := []string{
		"_one_hit.svg",
		"_dinucdep_sub_s.svg",
		".svg",
		"_ADM_riverlake_logo.svg",
	}

	for i, f := range fnames {
		switch OutputMode {
		case Directory:
			paths = append(paths, filepath.Join(RootDir, bI.Identifier()+f))
		case Php:
			switch i {
			case 0:
				paths = append(paths, filepath.Join(
					RootDir,
					"png",
					"onehit",
					bI.Identifier()+f,
				))
			case 1:
				paths = append(paths, filepath.Join(
					RootDir,
					"thum",
					"dinucdep_sub",
					bI.Identifier()+f,
				))
			case 2:
				paths = append(paths, filepath.Join(
					RootDir,
					"svg",
					"svg",
					bI.Identifier()+f,
				))
			case 3:
				paths = append(paths, filepath.Join(
					RootDir,
					"png",
					"ADM_riverlake",
					bI.Identifier()+f,
				))
			}
		}
	}

	return
}

func runTestKmerSpace(bI *batch.BInfo, testId string) {
	for _, c := range bI.CycleIterations() {
		err := bI.SetCycle(c)
		So(err, ShouldBeNil)
		initSequenceFiles(bI)
		err = KmerSpace(bI, false)
		So(err, ShouldBeNil)

		p := bI.SimpleIdentifier() + "_sig.seq_Kmer_summary10to10.svg"

		var oMode string
		switch OutputMode {
		case Directory:
			p = filepath.Join(RootDir, p)
			oMode = "dir"
		case Php:
			p = filepath.Join(RootDir, "svg", "kmerspace10", p)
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

	}
}

func runTestAutoSeed(bI *batch.BInfo, testId string) {
	seeds, err := AutoSeedGenFork(bI, false)
	So(err, ShouldBeNil)
	So(seeds, ShouldNotBeEmpty)
	So(seeds, ShouldContain, "TGCTTTCTAG")

	for _, c := range bI.CycleIterations() {
		err = bI.SetCycle(c)
		So(err, ShouldBeNil)
		initSequenceFiles(bI)
		seeds, err = AutoSeedGenFork(bI, false)
		So(err, ShouldBeNil)

		origDest := RootDir
		tmpDir, err := CreateTmpDir()
		So(err, ShouldBeNil)
		RootDir = tmpDir

		for i, s := range seeds {
			err = bI.SetSeed(s)
			So(err, ShouldBeNil)
			err = AutoSeedStep(bI, strconv.Itoa(i))
			So(err, ShouldBeNil)
		}

		RootDir = origDest
		err = AutoSeedJoin(bI, tmpDir)
		So(err, ShouldBeNil)

		p := ""
		oMode := ""
		switch OutputMode {
		case Directory:
			p = filepath.Join(RootDir, outputBaseName(bI)+".svg")
			oMode = "dir"
		case Php:
			p = filepath.Join(RootDir, "svg", "totalauto_logos", outputBaseName(bI)+"_logos.svg")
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
	}
}
