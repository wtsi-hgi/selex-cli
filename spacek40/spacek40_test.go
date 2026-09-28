package spacek40

import (
	"selex-cli/batch"
	"selex-cli/internal"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFullLogosKmerSpace(t *testing.T) {
	t.Parallel()
	Convey("Given a TestOne batch file with one bI row", t, func() {
		bI := initTest(t)
		Convey("In PHP mode", func() {
			initSp40Output(t, Php)
			runTestFullLogos(bI)
			runTestKmerSpace(bI)
		})
		Convey("In Dir mode", func() {
			initSp40Output(t, Directory)
			runTestFullLogos(bI)
			runTestKmerSpace(bI)
		})
	})
}

func TestAutoSeed(t *testing.T) {
	t.Parallel()
	Convey("Given a TestOne batch file with one bI row", t, func() {
		bI := initTest(t)
		Convey("In PHP mode", func() {
			initSp40Output(t, Php)
			runTestAutoSeed(bI)
		})
		Convey("In Dir mode", func() {
			initSp40Output(t, Directory)
			runTestAutoSeed(bI)
		})
	})
}

func initTest(t *testing.T) (bI *batch.BInfo) {
	seqTmpDir := t.TempDir()
	batch.SequencesDir = seqTmpDir

	r, err := internal.GetTestBatchFile("TestOne")
	So(err, ShouldBeNil)
	So(r, ShouldNotBeEmpty)

	bI = r[0i]

	err = internal.CreateSequenceFile(bI.BakFile())
	So(err, ShouldBeNil)
	err = internal.CreateSequenceFile(bI.SigFile())
	So(err, ShouldBeNil)

	return
}

func initSp40Output(t *testing.T, mode outMode) {
	RootDir = t.TempDir()
	TempDir = t.TempDir()
	if mode == Php {
		internal.CreatePHPOutputDirStructure(RootDir)
	}
	OutputMode = mode
}

func runTestFullLogos(bI *batch.BInfo) {
	Convey("I can run Full logos", func() {
		err := FullLogosCmd(bI, 200)
		So(err, ShouldBeNil)
	})
}

func runTestKmerSpace(bI *batch.BInfo) {
	Convey("I can run Kmer Space", func() {
		err := KmerSpace(bI, false)
		So(err, ShouldBeNil)
	})
}

func runTestAutoSeed(bI *batch.BInfo) {
	Convey("I can run AutoSeeds Fork step", func() {
		seeds, err := AutoSeedGenFork(bI, false)
		So(err, ShouldBeNil)
		So(seeds, ShouldNotBeEmpty)
		So(seeds, ShouldContain, "TGCTTTCTAG")
		So(seeds, ShouldHaveLength, 100)
	})
}
