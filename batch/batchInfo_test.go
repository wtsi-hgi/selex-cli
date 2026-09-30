package batch_test

import (
	"selex-cli/batch"
	"selex-cli/internal"
	"strconv"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestCycleIterations(t *testing.T) {
	Convey("Given a collection of batch file", t, func() {
		bFs, _ := internal.GetAllBatchFiles()

		for i, rows := range bFs {
			Convey("I can get the cycle iterations of batch file "+strconv.Itoa(i), func() {
				var bI *batch.BInfo
				switch {
				case i == 0 || i == 1:
					bI = rows[0]
					cycles := bI.CycleIterations()
					So(cycles, ShouldHaveLength, 20)
					So(cycles, ShouldEqual, []string{
						"4b3",
						"4b3u",
						"4b2",
						"4b2u",
						"4b1",
						"4b1u",
						"4b0",
						"4b0u",
						"3b2",
						"3b2u",
						"3b1",
						"3b1u",
						"3b0",
						"3b0u",
						"2b1",
						"2b1u",
						"2b0",
						"2b0u",
						"1b0",
						"1b0u",
					})
				}
			})
		}
	})
}
