package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/internal"
	"strconv"
	"strings"
	"testing"

	"github.com/VertebrateResequencing/wr/client"
	"github.com/VertebrateResequencing/wr/jobqueue"
	. "github.com/smartystreets/goconvey/convey"
)

type pipeResult struct {
	jobs []*jobqueue.Job
	err  error
}

func TestBatch(t *testing.T) {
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

		Convey("I can run the batch command with TestOne", func() {
			j := runCliWrapper("batch", "--name", "TestOne")
			So(j, ShouldNotBeNil)
			So(j.err, ShouldBeNil)
			So(j.jobs, ShouldHaveLength, 1)

			cmd := []string{
				"selex-cli",
				"processWell",
				"--row",
				strconv.Quote("{\"Name\":\"BCL6B\",\"IType\":\"DBD\",\"Barcode\":\"TGCGGG20NGA\",\"Batch\":\"AC\",\"Seed\":\"TGCTTTCTAGGAATTMM\",\"Mul\":2,\"Cycle\":\"4\",\"Feature1\":\"C2H2\",\"Feature2\":\"monomeric\",\"Feature3\":\"\",\"SignalCycle\":\"4\",\"BackgroundCycle\":\"3\",\"Unique\":false}"),
				"--outputMode",
				"php",
				"--outputDir",
				strconv.Quote(_destDir),
				"--cutoff",
				"200",
				"--id",
				strconv.Quote(testId),
			}

			So(j.jobs[0].Cmd, ShouldEqual, strings.Join(cmd, " "))
		})
	})
}

func TestProcessWell(t *testing.T) {
	Convey("Given an info row", t, func() {
		testId := "TestOne"
		r, err := internal.GetTestBatchFile(testId)
		So(err, ShouldBeNil)
		So(r, ShouldNotBeEmpty)
		bI := r[0i]
		_, err = bI.Marshal()
		So(err, ShouldBeNil)
		Convey("I can generet the commands for kmerSpace and autoSeed", func() {
			var tests = map[string][]string{
				"Test1": {"php", "/test/tmp1", "200", "true"},
				"Test2": {"php", "/test/tmp2", "199", "false"},
				"Test3": {"dir", "/test/tmp3", "198", "true"},
				"Test4": {"dir", "/test/tmp4", "197", "false"},
			}

			for k, v := range tests {
				Convey("I can test with "+k+" values", func() {
					oMode, oDir := v[0], v[1]
					cutoff, _ := strconv.Atoi(v[2])
					overwrite, _ := strconv.ParseBool(v[3])
					asCmds, ksCmds, err := generateKsAsCmds(bI, oMode, oDir, testId, cutoff, overwrite)
					So(err, ShouldBeNil)

					So(asCmds, ShouldNotBeEmpty)
					So(asCmds, ShouldHaveLength, 20)
					So(asCmds, ShouldEqual, genAsCmds(bI, oMode, oDir, v[2], v[3], testId, "autoseed"))
					So(ksCmds, ShouldNotBeEmpty)
					So(ksCmds, ShouldHaveLength, 20)
					So(ksCmds, ShouldEqual, genAsCmds(bI, oMode, oDir, v[2], v[3], testId, "kmerspace"))

				})
			}

		})
	})
}

func genAsCmds(bI *batch.BInfo, oMode, oDir, cutoff, overwrite, id, cmdType string) (cmds []string) {
	i, err := bI.Marshal()
	So(err, ShouldBeNil)
	for _, c := range bI.CycleIterations() {
		var cmd []string

		switch cmdType {
		case "autoseed":
			cmd = []string{
				"selex-cli",
				"processAutoSeed",
			}
		case "kmerspace":
			cmd = []string{
				"selex-cli",
				"processKs",
			}
		}

		cmd = append(cmd, []string{
			"--row",
			strconv.Quote(i),
			"--outputMode",
			oMode,
			"--outputDir",
			strconv.Quote(oDir),
			"--cutoff",
			cutoff,
			"--cycle",
			c,
		}...)

		switch cmdType {
		case "autoseed":
			cmd = append(cmd, []string{
				"--id",
				id,
			}...)
		}

		over, err := strconv.ParseBool(overwrite)
		So(err, ShouldBeNil)
		if over {
			cmd = append(cmd, "--overwrite")
		}

		cmds = append(cmds, strings.Join(cmd, " "))
	}

	return cmds
}

func runCliWrapper(args ...string) pipeResult {
	pr, pw, err := os.Pipe()
	So(err, ShouldBeNil)
	defer pr.Close()
	defer pw.Close()

	client.PretendSubmissions = fmt.Sprintf("%d", pw.Fd())
	defer func() { client.PretendSubmissions = "" }()

	ch := make(chan pipeResult, 1)

	go func() {
		var jobs []*jobqueue.Job

		decErr := json.NewDecoder(pr).Decode(&jobs)
		ch <- pipeResult{jobs: jobs, err: decErr}
	}()

	_ = runCli(args...)

	result := <-ch
	return result
}

func runCli(args ...string) string {
	buf := new(bytes.Buffer)
	rootCmd.SetIn(buf)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	err := rootCmd.Execute()
	So(err, ShouldBeNil)
	return buf.String()
}
