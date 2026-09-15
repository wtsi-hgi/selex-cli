package wr

import (
	"os"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestWR(t *testing.T) {
	Convey("We can get a WR client instance with a timeout", t, func() {

		d, err := os.Getwd()
		So(err, ShouldBeNil)
		wr, err := New(time.Second*5, d)
		So(err, ShouldBeNil)
		So(wr, ShouldNotBeNil)
		So(wr, ShouldHaveSameTypeAs, &Wr{})

		wr.SetJobRerun(true)
		So(wr.jobOptions.RerunCompleted, ShouldNotBeNil)
		So(wr.jobOptions.RerunCompleted, ShouldBeTrue)

		Convey("Where the command completes and wait for it to complete", func() {
			err = wr.Execute([]string{"echo '1'"}, "1", "test", nil)
			So(err, ShouldBeNil)

			err := wr.ExecuteAndWait([]string{"echo '2'"}, "1", "test", nil)
			So(err, ShouldBeNil)

			Convey("Where I can retrieve the commands output", func() {
				outs, err := wr.GetGroupStdout("1", "test")
				So(err, ShouldBeNil)
				So(outs, ShouldNotBeEmpty)
				So(len(outs), ShouldEqual, 2)
				So(outs[0], ShouldBeIn, []string{"1", "2"})
				So(outs[1], ShouldBeIn, []string{"1", "2"})
			})

		})

		Convey("Where the command fails", func() {
			err := wr.ExecuteAndWait([]string{"echo '1' && false"}, "2", "test", nil)
			So(err, ShouldNotBeNil)

			err = wr.Execute([]string{"echo '1' && false"}, "2", "test", nil)
			So(err, ShouldBeNil)

			Convey("I can retrive the stdout", func() {
				outs, err := wr.GetGroupStdout("2", "test")
				So(err, ShouldBeNil)
				So(outs[0], ShouldEqual, "1")
			})
		})

		Convey("We can close the package", func() {
			err := wr.Close()
			So(err, ShouldBeNil)
		})

	})

}
