package fasta

import (
	"fmt"
	"io"
	"path/filepath"
	"selex-cli/internal"
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSeq(t *testing.T) {
	Convey("Given a fasta file with different sequence lengths", t, func() {
		fastaData, _ := internal.GetTestFileContents(filepath.Join("fasta", "NFATC4R1c1.fa"))

		expectedFastaSeqs := []string{
			"TTGTTTTCTGTTGTTCGCTGAGTCGCAAATCTCGGCCATGCTCAATTCTAATCGTTTGATAATAGACTCGTGATCGTGGCCGGTAGAGGGCTTGCATAGCA",
			"GAGAATGACACTACCTTGTAACAATCTTTTCCATGAAACCGTATATCCCAATACGGGATGGAACAACGTTCCAGCCCGGGTCCATACCGCGAAATCAGTCAA",
			"CTTAAACAATACTTTTCCTTACGGCAGACTTATTAAGTGAGAATCGGAATCACTCTTGATCGAACTCGTATCTTGCCAACCGTATAAGCAACTACGATTCA",
			"CAGCTTACTCTCATGGATGTAAGTTGTGTAGTAAACAAAGCTGGTGATCACACTATTAATTGTACGTGCGCAACACGGAGCTGTAAAATGATCTCTTGGGA",
			"AGTGAAAGAGTGGATAGCCCACCCCCGTACCTATTGTCGAGTCTCAGAGGTTAGTGGGTGCATGCCATTCCACTGAATTGACTGTAATTGCAAAACCACTG",
		}
		//expectedSeqs := []string{"...", "..."}
		var fdr io.Reader = strings.NewReader(string(fastaData))

		Convey("You can make a filter that filters and pads to just desired lengths", func() {
			minLen := 101
			maxLen := 110

			filterer := PrepForSpaceK40(fdr, minLen, maxLen)

			Convey("The filter works independently", func() {
				found := 0

				for filterer.Next() {
					seq := filterer.Sequence()
					So(seq, ShouldEqual, expectedFastaSeqs[found])
					fmt.Println(filterer.header)
					fmt.Println(filterer.Sequence())
					found++
				}

				//So(found, ShouldEqual, len(expectedFastaSeqs))
			})

			//Convey("Conversion to seq format works", func() {
			//	lineLen := 40
			//	found := 0
			//
			//	for filterer.Next() {
			//		seq := filterer.Sequence()
			//		final := OutputForSpaceK40(seq, lineLen)
			//		So(final, ShouldEqual, expectedSeqs[found])
			//		found++
			//	}
			//
			//	So(found, ShouldEqual, len(expectedSeqs))
			//})

			// test a convienience function that does the above for loop and outputs to an io.Writer, for writing the
			// seq file given an input io.Reader in one go.
		})
	})
}
