package wr

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestWR(t *testing.T) {
	Convey("We can get a WR client instance with a timeout", t, func() {

		wr, err := New(time.Second*5, ".")
		So(err, ShouldBeNil)
		So(wr, ShouldNotBeNil)
		So(wr, ShouldHaveSameTypeAs, &Wr{})

		Convey("Where the command completes and wait for it to complete", func() {
			err := wr.ExecuteAndWait([]string{"echo '1'"}, "", "", nil)
			So(err, ShouldBeNil)
		})

		Convey("Where the command fails", func() {
			err := wr.ExecuteAndWait([]string{"echo '1' && false"}, "", "", nil)
			So(err, ShouldNotBeNil)
		})

		Convey("We can close the package", func() {
			err := wr.Close()
			So(err, ShouldBeNil)
		})

	})

}
