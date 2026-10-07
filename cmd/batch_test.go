package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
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

		Convey("I can run the batch command with TestOne and wr adds the right commands", func() {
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

func runCliWrapper(args ...string) pipeResult {
	log.SetOutput(io.Discard)
	pr, pw, err := os.Pipe()
	So(err, ShouldBeNil)
	defer pr.Close()

	client.PretendSubmissions = fmt.Sprintf("%d", pw.Fd())
	defer func() { client.PretendSubmissions = "" }()

	ch := make(chan pipeResult, 1)

	go func() {
		var jobs []*jobqueue.Job
		var decErr error
		dec := json.NewDecoder(pr)
		for {
			var j []*jobqueue.Job
			decErr = dec.Decode(&j)
			if errors.Is(decErr, io.EOF) {
				decErr = nil
				break
			} else if decErr != nil {
				break
			}

			jobs = append(jobs, j...)
		}
		ch <- pipeResult{jobs: jobs, err: decErr}
	}()

	_ = runCli(args...)
	pw.Close()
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
