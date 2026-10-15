package fasta

import (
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
			"AGTGAAAGAGTGGATAGCCCACCCCCGTA",
		}

		expectedSeqs := []string{
			"TTGTTTTCTGTTGTTCGCTGAGTCGCAAATCTCGGCCATG",
			"CTCAATTCTAATCGTTTGATAATAGACTCGTGATCGTGGC",
			"CGGTAGAGGGCTTGCATAGCA",
			"GAGAATGACACTACCTTGTAACAATCTTTTCCATGAAACC",
			"GTATATCCCAATACGGGATGGAACAACGTTCCAGCCCGGG",
			"TCCATACCGCGAAATCAGTCAA",
			"AGTGAAAGAGTGGATAGCCCACCCCCGTA",
			"",
			"",
		}

		var fdr io.Reader = strings.NewReader(string(fastaData))

		Convey("You can make a filter that filters and pads to just desired lengths", func() {
			minLen := 101
			maxLen := 110

			filterer := PrepForSpaceK40(fdr, minLen, maxLen)

			Convey("The filter works independently", func() {
				found := 0

				for filterer.Next() {
					seq := filterer.FullSequence()
					switch {
					case found == 2:
						So(strings.HasPrefix(seq, expectedFastaSeqs[found]), ShouldBeTrue)
						So(len(seq), ShouldEqual, minLen)
					default:
						So(seq, ShouldEqual, expectedFastaSeqs[found])
					}
					found++
				}

				So(found, ShouldEqual, len(expectedFastaSeqs))
			})

			Convey("Conversion to seq format works", func() {
				found := 0
				seqLen := 40

				for filterer.Next() {
					seq := filterer.FullSequence()
					seqs := SpaceK40Seqs(seq, seqLen)

					for _, s := range seqs {
						switch {
						case found == 2 || found == 5 || found == 6:
							So(strings.HasPrefix(s, expectedSeqs[found]), ShouldBeTrue)
						case found == 7 || found == 8:
						default:
							So(s, ShouldEqual, expectedSeqs[found])
						}
						found++
					}
				}

				So(found, ShouldEqual, len(expectedSeqs))
			})

			// test a convienience function that does the above for loop and outputs to an io.Writer, for writing the
			// seq file given an input io.Reader in one go.
		})
	})
}
