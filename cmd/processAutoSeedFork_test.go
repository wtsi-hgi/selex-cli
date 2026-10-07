package cmd

import (
	"os"
	"path/filepath"
	"selex-cli/internal"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAutoSeedFork(t *testing.T) {
	Convey("Given a batch-file, sequence dir, dest dir", t, func() {
		testId := "TestOne"
		bI, seqDir := internal.InitTestFiles(t, testId)

		batchDir := t.TempDir()
		_destDir := t.TempDir()

		t.Setenv("SELEX_BATCH_DIR", batchDir)
		t.Setenv("SELEX_SEQ_DIR", seqDir)
		t.Setenv("SELEX_PHP_ROOT", _destDir)

		err := internal.CreateBatchFile(filepath.Join(batchDir, testId+".txt"))
		So(err, ShouldBeNil)

		Convey("I can run the autoseedgen command with TestOne and wr adds the right commands", func() {
			r, err := bI.Marshal()
			So(err, ShouldBeNil)

			cmd := []string{
				"processAutoSeed",
				"--row",
				r,
				"--outputMode",
				"php",
				"--cutoff",
				"200",
				"--outputDir",
				_destDir,
				"--cycle",
				bI.Cycle,
				"--id",
				testId,
			}
			j := runCliWrapper(cmd...)

			gwd, err := os.Getwd()

			for _, path := range []string{
				"TGCGGG20NGA_AC_TGCTTTCTAGGAATTMM_m2_c4.spacek40AutoSeedGenerator",
				"TGCGGG20NGAAC4_sig.seq_1_10_10_0.35_-_50_current_local_max_seeds.tmp",
			} {
				path = filepath.Join(gwd, path)
				So(internal.CheckFileExists(path), ShouldBeTrue)
				_ = os.Remove(path)
			}

			So(j, ShouldNotBeNil)
			So(j.err, ShouldBeNil)
			So(j.jobs, ShouldHaveLength, 101)

			for idx, wrJob := range j.jobs {
				switch idx {
				case 100:
					So(wrJob.RepGroup, ShouldEqual, "5-selex-cli-autoSeedJoin-TestOne BATCH RECORD: BCL6B DBD TGCGGG20NGA AC TGCTTTCTAGGAATTMM 2 4 C2H2")
					So(wrJob.ReqGroup, ShouldEqual, "5-selex-cli-autoSeedJoin")
				default:
					So(wrJob.RepGroup, ShouldEqual, "4-selex-cli-autoSeedStep-TestOne BATCH RECORD: BCL6B DBD TGCGGG20NGA AC TGCTTTCTAGGAATTMM 2 4 C2H2")
					So(wrJob.ReqGroup, ShouldEqual, "4-selex-cli-autoSeedStep")
				}
			}

		})
	})
}
