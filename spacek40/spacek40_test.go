package spacek40

import (
	"selex-cli/internal"
	"testing"
)

func TestSpacek40(t *testing.T) {
	internal.GetTestFileContents("TestOne", "TGCGGG20NGA_AC_TGCTTTCTAGGAATTMM_m2_c4_short.pfm")
}
