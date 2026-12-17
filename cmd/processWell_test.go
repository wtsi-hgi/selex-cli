package cmd

import (
	"selex-cli/batch"
	"selex-cli/internal"
	"strconv"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestProcessWell(t *testing.T) {
	Convey("Given an info row", t, func() {
		testId := "TestOne"
		r, err := internal.GetTestBatchFile(testId)
		So(err, ShouldBeNil)
		So(r, ShouldNotBeEmpty)
		bI := r[0i]
		_, err = bI.Marshal()
		So(err, ShouldBeNil)
		Convey("I can generate the commands for kmerSpace and autoSeed", func() {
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
					asCmds, ksCmds, pfmPath, err := generateChildCmds(bI, "testPath", oMode, oDir, testId, cutoff, overwrite)
					So(err, ShouldBeNil)

					So(asCmds, ShouldNotBeEmpty)
					So(asCmds, ShouldHaveLength, 20)
					So(asCmds, ShouldEqual, genPwCmds(bI, oMode, oDir, v[2], v[3], testId, "autoseed"))
					So(ksCmds, ShouldNotBeEmpty)
					So(ksCmds, ShouldHaveLength, 20)
					So(ksCmds, ShouldEqual, genPwCmds(bI, oMode, oDir, v[2], v[3], testId, "kmerspace"))
					So(pfmPath, ShouldNotBeEmpty)

				})
			}

		})
	})
}

func genPwCmds(bI *batch.BInfo, oMode, oDir, cutoff, overwrite, id, cmdType string) (cmds []string) {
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
				strconv.Quote(id),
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
