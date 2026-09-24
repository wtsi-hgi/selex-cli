package spacek40

import (
	"fmt"
	"selex-cli/internal"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSpacek40(t *testing.T) {
	Convey("Given a TestOne batch file", t, func() {
		r, err := internal.GetTestBatchFile("TestOne")
		So(err, ShouldBeNil)
		So(r, ShouldNotBeEmpty)

		fmt.Println(r)

	})
}
