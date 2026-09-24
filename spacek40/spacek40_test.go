package spacek40

import (
	"selex-cli/batch"
	"selex-cli/internal"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestFullLogos(t *testing.T) {
	t.Parallel()
	Convey("Given a TestOne batch file with one bI row", t, func() {
		bI := initTest(t)
		Convey("In PHP mode", func() {
			initSp40Output(t, Php)
			runFullLogos(bI)
		})
		Convey("In Dir mode", func() {
			initSp40Output(t, Directory)
			runFullLogos(bI)
		})
	})
}

func TestKmerspace(t *testing.T) {
	t.Parallel()
	Convey("Given a TestOne batch file with one bI row", t, func() {
		bI := initTest(t)
		Convey("In PHP mode", func() {
			initSp40Output(t, Php)
			runKmerSpace(bI)
		})
		Convey("In Dir mode", func() {
			initSp40Output(t, Directory)
			runKmerSpace(bI)
		})
	})
}

func TestAutoSeed(t *testing.T) {
	t.Parallel()
	Convey("Given a TestOne batch file with one bI row", t, func() {
		bI := initTest(t)
		Convey("In PHP mode", func() {
			initSp40Output(t, Php)
			runAutoSeed(bI)
		})
		Convey("In Dir mode", func() {
			initSp40Output(t, Directory)
			runAutoSeed(bI)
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
	if mode == Php {
		internal.CreatePHPOutputDirStructure(RootDir)
	}
	OutputMode = mode
}

func runFullLogos(bI *batch.BInfo) {
	err := FullLogosCmd(bI, 200)
	So(err, ShouldBeNil)
}

func runKmerSpace(bI *batch.BInfo) {
	err := KmerSpace(bI, false)
	So(err, ShouldBeNil)
}

func runAutoSeed(bI *batch.BInfo) {
	seeds, err := AutoSeedGenFork(bI, false)
	So(err, ShouldBeNil)
	So(seeds, ShouldNotBeEmpty)
	So(seeds, ShouldContain, "TGCTTTCTAG")
	So(seeds, ShouldHaveLength, 100)
}
