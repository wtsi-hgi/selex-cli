package cmd

import (
	"path/filepath"
	"selex-cli/internal"
	"strconv"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestAutoSeedGen(t *testing.T) {
	Convey("Given a batch-file, sequence dir, dest dir", t, func() {
		batchDir := t.TempDir()
		seqDir := t.TempDir()
		_destDir := t.TempDir()

		t.Setenv("SELEX_BATCH_DIR", batchDir)
		t.Setenv("SELEX_SEQ_DIR", seqDir)
		t.Setenv("SELEX_PHP_ROOT", _destDir)

		testId := "TestOne"
		err := internal.CreateBatchFile(filepath.Join(batchDir, testId+".txt"))
		So(err, ShouldBeNil)

		Convey("I can run the autoseedgen command with TestOne and wr adds the right commands", func() {
			j := runCliWrapper("autoseedgen", "--name", "TestOne")
			So(j, ShouldNotBeNil)
			So(j.err, ShouldBeNil)
			So(j.jobs, ShouldHaveLength, 3)

			for c := range 3 {
				Convey("I can generate cmd "+strconv.Itoa(c+1), func() {
					switch c {
					case 0:
						cmd := []string{
							"selex-cli",
							"processAutoGenStep",
							"--row",
							strconv.Quote("{\"Name\":\"BCL6B\",\"IType\":\"DBD\",\"Barcode\":\"TGCGGG20NGA\",\"Batch\":\"AC\",\"Seed\":\"TGCTTTCTAGGAATTMM\",\"Mul\":2,\"Cycle\":\"4\",\"Feature1\":\"C2H2\",\"Feature2\":\"monomeric\",\"Feature3\":\"\",\"SignalCycle\":\"4\",\"BackgroundCycle\":\"3\",\"Unique\":false}"),
							"--outputMode",
							"php",
							"--outputDir",
							strconv.Quote(_destDir),
						}

						So(j.jobs[c].Cmd, ShouldEqual, strings.Join(cmd, " "))
					case 1:
						cmd := []string{
							"selex-cli",
							"processAutoGenJoin",
							"--name",
							strconv.Quote(testId),
							"--outputMode",
							"php",
							"--outputDir",
							strconv.Quote(_destDir),
						}

						So(j.jobs[c].Cmd, ShouldEqual, strings.Join(cmd, " "))
					case 3:
						cmd := []string{
							"selex-cli",
							"batch",
							"--name",
							strconv.Quote(testId),
							"--outputMode",
							"php",
							"--outputDir",
							strconv.Quote(_destDir),
						}

						So(j.jobs[c].Cmd, ShouldEqual, strings.Join(cmd, " "))
					}
				})
			}

		})
	})
}
