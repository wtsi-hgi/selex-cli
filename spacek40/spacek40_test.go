package spacek40

import (
	"os"
	"path/filepath"
	"selex-cli/batch"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSpacek40(t *testing.T) {
	Convey("Given a batch directory and batch file", t, func() {
		batchDir := t.TempDir()
		p, err := batch.New(batchDir)
		So(err, ShouldBeNil)
		name := "name"
		batchFilePath := filepath.Join(batchDir, name+batch.BatchFileExtension)
		_ = os.WriteFile(batchFilePath, []byte(`HGNC	Length	Barcode	Batch	Seed	Mul	Cyc	DOMAIN
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	3b0	lig147
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0	lig147
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0u	lig147
`), 0777) // Tushars Test

		b, err := p.Parse(name)
		So(err, ShouldBeNil)
		defer b.Close()

		Convey("You can make a plain spacek40 command", func() {
			sk40, err := NewEmpty("sp40", "")
			So(sk40, ShouldNotBeNil)
			So(err, ShouldBeNil)
			So(sk40.Command(), ShouldEqual, "spacek40 | tee sp40.spacek40output")

			Convey("You can toggle the mono flag", func() {
				So(sk40.mono, ShouldBeFalse)
				sk40.toggleMono()
				So(sk40.mono, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -mono | tee sp40.spacek40output")
			})

			Convey("You can toggle f flag", func() {
				So(sk40.f, ShouldBeFalse)
				sk40.toggleF()
				So(sk40.f, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 --f | tee sp40.spacek40output")
			})

			Convey("You can toggle the nocall flag", func() {
				So(sk40.nocall, ShouldBeFalse)
				sk40.toggleNocall()
				So(sk40.nocall, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -nocall | tee sp40.spacek40output")
			})

			Convey("You can toggle the rna flag", func() {
				So(sk40.rna, ShouldBeFalse)
				sk40.toggleRna()
				So(sk40.rna, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -rna | tee sp40.spacek40output")
			})

			Convey("You can toggle the dinuc flag", func() {
				So(sk40.dinuc, ShouldBeFalse)
				sk40.toggleDinuc()
				So(sk40.dinuc, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -dinuc | tee sp40.spacek40output")
			})

			Convey("You can toggle the logo flag", func() {
				So(sk40.logo, ShouldBeFalse)
				sk40.toggleLogo()
				So(sk40.logo, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 --logo | tee sp40.spacek40output")
			})

			Convey("You can toggle the path flag", func() {
				So(sk40.path, ShouldBeFalse)
				sk40.togglePath()
				So(sk40.path, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -path | tee sp40.spacek40output")
			})

			Convey("You can toggle the noName flag", func() {
				So(sk40.noName, ShouldBeFalse)
				sk40.toggleNoName()
				So(sk40.noName, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -noname | tee sp40.spacek40output")
			})

			Convey("You can toggle the kmer flag", func() {
				So(sk40.kmer, ShouldBeFalse)
				sk40.toggleKmer()
				So(sk40.kmer, ShouldBeTrue)
				So(sk40.Command(), ShouldEqual, "spacek40 -kmer | tee sp40.spacek40output")
			})

			Convey("You can set the random length flag to a value", func() {
				So(sk40.randomLength, ShouldBeNil)
				sk40.setRandomLength(20)
				So(*sk40.randomLength, ShouldEqual, 20)
				So(sk40.Command(), ShouldEqual, "spacek40 -20N | tee sp40.spacek40output")
			})

			Convey("You can set the lim flag to a value", func() {
				So(sk40.lim, ShouldBeEmpty)
				sk40.setLim("R")
				So(sk40.lim, ShouldEqual, "R")
				So(sk40.Command(), ShouldEqual, "spacek40 -lim=R | tee sp40.spacek40output")
				sk40.setLim("F")
				So(sk40.lim, ShouldEqual, "F")
				So(sk40.Command(), ShouldEqual, "spacek40 -lim=F | tee sp40.spacek40output")
			})

			Convey("You can set the length cutoff", func() {
				So(sk40.lengthCutoff, ShouldBeNil)
				sk40.setLengthCutoff(0.35)
				So(*sk40.lengthCutoff, ShouldEqual, 0.35)
				So(sk40.Command(), ShouldEqual, "spacek40 --longer=0.35 | tee sp40.spacek40output")
			})

			Convey("You can set iupca cutoff", func() {
				So(sk40.iupacCutoff, ShouldBeNil)
				sk40.setIupcaCutoff(0.5)
				So(*sk40.iupacCutoff, ShouldEqual, 0.5)
				So(sk40.Command(), ShouldEqual, "spacek40 -iupca=0.5 | tee sp40.spacek40output")
			})

			Convey("You can set min seed length", func() {
				So(sk40.minSeedLength, ShouldBeNil)
				sk40.setMinSeedLength(8)
				So(*sk40.minSeedLength, ShouldEqual, 8)
				So(sk40.Command(), ShouldEqual, "spacek40 8 | tee sp40.spacek40output")
			})

			Convey("You can set max seed length", func() {
				So(sk40.maxSeedLength, ShouldBeNil)
				sk40.setMaxSeedLength(10)
				So(*sk40.maxSeedLength, ShouldEqual, 10)
				So(sk40.Command(), ShouldEqual, "spacek40 10 | tee sp40.spacek40output")
			})

			Convey("You can set local max cutoff", func() {
				So(sk40.localMaxCutoff, ShouldBeNil)
				sk40.setLocalMaxCutoff(50)
				So(*sk40.localMaxCutoff, ShouldEqual, 50)
				So(sk40.Command(), ShouldEqual, "spacek40 50 | tee sp40.spacek40output")
			})

			Convey("You can set the seed flag", func() {
				So(sk40.seed, ShouldBeEmpty)
				sk40.setSeed("TTT")
				So(sk40.seed, ShouldEqual, "TTT")
				So(sk40.Command(), ShouldEqual, "spacek40 TTT | tee sp40.spacek40output")
			})

			Convey("You can set the kmer Start and End options", func() {
				So(sk40.kmerStart, ShouldBeNil)
				So(sk40.kmerEnd, ShouldBeNil)
				sk40.setKmerRange(8, 10)
				So(*sk40.kmerStart, ShouldEqual, 8)
				So(*sk40.kmerEnd, ShouldEqual, 10)
				So(sk40.Command(), ShouldEqual, "spacek40 8 10 | tee sp40.spacek40output")
			})

			Convey("You can set a sig file as input", func() {
				sigFile := "sigFile"
				sk40.setSigFile(sigFile)
				So(sk40.sigFile, ShouldEqual, sigFile)
				So(sk40.Command(), ShouldEqual, "spacek40 "+sigFile+" | tee sp40.spacek40output")
			})

			Convey("You can set a bak file as input", func() {
				bakfile := "bakFile"
				sk40.setBakFile(bakfile)
				So(sk40.bakFile, ShouldEqual, bakfile)
				So(sk40.Command(), ShouldEqual, "spacek40 "+bakfile+" | tee sp40.spacek40output")
			})

			Convey("You can set the cutoff", func() {
				So(sk40.cutoff, ShouldBeNil)
				sk40.setCutoff(100)
				So(*sk40.cutoff, ShouldEqual, 100)
				So(sk40.Command(), ShouldEqual, "spacek40 100 | tee sp40.spacek40output")
			})

			Convey("You can set the output path", func() {
				So(sk40.output, ShouldBeEmpty)
				sk40.setOutput("output")
				So(sk40.output, ShouldEqual, "output")
				So(sk40.Command(), ShouldEqual, "spacek40 -o=output | tee sp40.spacek40output")
			})

			Convey("You can set the multinomial", func() {
				So(sk40.multiNomial, ShouldBeNil)
				sk40.setMultiNomial(6)
				So(*sk40.multiNomial, ShouldEqual, 6)
				So(sk40.Command(), ShouldEqual, "spacek40 -m=6 | tee sp40.spacek40output")
			})

		})

		Convey("You can make a logo command given a specific row", func() {

			rowNums := 0

			for b.Rows() {
				info, err := b.Info()
				So(err, ShouldBeNil)
				cutoff := 100
				sk40, err := NewBase(*info, cutoff, "sp40", "")
				So(sk40, ShouldNotBeNil)
				So(err, ShouldBeNil)
				So(sk40.commandType, ShouldEqual, Base)
				switch rowNums {
				case 0:
					So(sk40.Command(), ShouldEqual, "spacek40 --f -dinuc -nocall -m=1 -40N 40NALX3N0_sig.seq 40NALX3NNCAP3_sig.seq TAATTG 100 | tee sp40.spacek40output")
					So(sk40.OutputFiles(), ShouldEqual, []string{
						"40NALX3NNCAP3_sig.seq_ADM_background_corrected_riverlake_logo.svg",
						"40NALX3NNCAP3_sig.seq_ADM_logo.svg",
						"40NALX3NNCAP3_sig.seq_ADM_riverlake_logo.svg",
						"40NALX3NNCAP3_sig.seq_logo.svg",
					})
				case 1:
					So(sk40.Command(), ShouldEqual, "spacek40 --f -dinuc -nocall -m=1 -40N 40NALX3N0_sig.seq 40NALX3NNCAP4_sig.seq TAATTG 100 | tee sp40.spacek40output")
					So(sk40.OutputFiles(), ShouldEqual, []string{
						"40NALX3NNCAP4_sig.seq_ADM_background_corrected_riverlake_logo.svg",
						"40NALX3NNCAP4_sig.seq_ADM_logo.svg",
						"40NALX3NNCAP4_sig.seq_ADM_riverlake_logo.svg",
						"40NALX3NNCAP4_sig.seq_logo.svg",
					})
				case 2:
					So(sk40.Command(), ShouldEqual, "spacek40 --f -dinuc -nocall -m=1 -40N 40NALX3N0u_sig.seq 40NALX3NNCAP4u_sig.seq TAATTG 100 | tee sp40.spacek40output")
					So(sk40.OutputFiles(), ShouldEqual, []string{
						"40NALX3NNCAP4u_sig.seq_ADM_background_corrected_riverlake_logo.svg",
						"40NALX3NNCAP4u_sig.seq_ADM_logo.svg",
						"40NALX3NNCAP4u_sig.seq_ADM_riverlake_logo.svg",
						"40NALX3NNCAP4u_sig.seq_logo.svg",
					})
				}

				rowNums++
			}
		})
	})
}
