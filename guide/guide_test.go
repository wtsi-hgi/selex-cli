package guide

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGuideParsing(t *testing.T) {
	Convey("Given a guide directory and file", t, func() {
		guideDir := t.TempDir()

		Convey("You can make a New Parser", func() {
			_, err := New("/non-existant")
			So(err, ShouldNotBeNil)

			p, err := New(guideDir)
			So(err, ShouldBeNil)

			Convey("which can parse a guide file that has GROUP and has 10 columns", func() {
				name := "nameA"
				guideFilePath := filepath.Join(guideDir, name+guideExtension)
				os.WriteFile(guideFilePath, []byte(`GROUP                                                                   
BCL6B   DBD     TGCGGG20NGA     AC      TGCTTTCTAGGAATTMM       2       4       C2H2    monomeric       
CTCF    Full    TAGCGA20NGCT    AJ      NGCGCCMYCTAGYGGTN       2       4       C2H2    monomeric       
EGR1    DBD     TCTCTT20NGA     Y       NMCGCCCMCGCANN  2       2       C2H2    monomeric
`), 0777) //Test4AllHuman

				g, err := p.Parse(name)
				So(err, ShouldBeNil)
				So(g, ShouldNotBeNil)
				So(g.MotifColumns, ShouldEqual, 1)
			})

			Convey("which can parse a guide file that has 2 GROUP lines and has 10 columns", func() {
				name := "nameB"
				guideFilePath := filepath.Join(guideDir, name+guideExtension)
				os.WriteFile(guideFilePath, []byte(`GROUP
GROUP   bHLH    Max
HsMAX   DBD     TGACCT20NGA     Y       NNCACGTGNN      1       2
HsMAX   DBD     TGACCT20NGA     Y       CACGTGNNNNNCACGTG       1       3
DmMax_bHLH      Full    TGCAAG20NAAC    KA      ANCACGTGNT      1       6
`), 0777) //man_ciona_fly

				g, err := p.Parse(name)
				So(err, ShouldBeNil)
				So(g, ShouldNotBeNil)
				So(g.MotifColumns, ShouldEqual, 1)
			})

			Convey("which can parse a guide file that does not have GROUP and has 10 columns", func() {
				name := "nameC"
				guideFilePath := filepath.Join(guideDir, name+guideExtension)
				os.WriteFile(guideFilePath, []byte(`HGNC	Length	Barcode	Batch	Seed	Mul	Cyc	DOMAIN
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	3b0	lig147
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0	lig147
`), 0777) // Tushars Test

				g, err := p.Parse(name)
				So(err, ShouldBeNil)
				So(g, ShouldNotBeNil)
				So(g.MotifColumns, ShouldEqual, 1)
			})

			Convey("which can parse a guide file that has GROUP and 20 columns", func() {
				name := "nameC"
				guideFilePath := filepath.Join(guideDir, name+guideExtension)
				os.WriteFile(guideFilePath, []byte(`GROUP	type	Barcode	Batch	Inplantedseed	Multinomialmismatchallowed	cycle	pos	signal	comment	Cp_cyc1	Cp_cyc2	Cp_cyc3	Cp_cyc4.problem.	mean200	TF	info_c1_100k_6	info_c2_100k_6	info_c3_100k_6	info_c4_100k_6	c4_peakH10_2	c3_peakH10_2	test	class	family	SigClustering	use	order
NU	Full	Trulig200v1S40N	.FJ4.4.CAP2.A01.TF1.NPAS4.c	AAA	1	4b0	A1	no		15.2525162	12.57419729	10.96632396	7.645640585	12.93101248	NPAS4	0.01796	0.00457	2e-04	0.02544	8.37	5.268	1	1.2 Basic helix-loop-helix (bHLH)	1.2.5 PAS domain	0	0	2
NU	Full	Trulig200v1S40N	.FJ4.4.CAP2.A02.TF97.MAFA.c	NWWWNTGCTGACN	1	4b0	A2	middle		14.77228003	14.61931354	12.84270648	NA	14.07810001	MAFA	0.01301	0.00481	0.00027	0.02821	1.549	-2.857	1	1.1 Basic leucine zipper (bZIP)	1.1.3 Maf-related	0	0	2
NU	Full	Trulig200v1S40N	.FJ4.4.CAP2.A03.TF2.ZGLP1.c	AA	1	4b0	A3	weak		10.48656113	6.973266748	6.89463812	6.59206056	8.118155334	ZGLP1	0.00681	0.01012	0.0111	0.02052	1.469	0.356	1	2.2 Other C4 zinc finger-type	2.2.1 GATA-type zinc fingers	0	0	2
NU	Full	Trulig200v1S40N	.FJ4.4.CAP2.A04.TF98.RAX.c	YTAATTAN	1	4b0	A4	middle		5.945037846	5.363604907	5.665984001	NA	5.658208918	RAX	0.00683	0.00813	0.01512	0.03118	0.959	0.667	1	3.1 Homeo domain	3.1.3 Paired-related HD	1	1	2
`), 0777)

				g, err := p.Parse(name)
				So(err, ShouldBeNil)
				So(g, ShouldNotBeNil)
				So(g.MotifColumns, ShouldEqual, 1)
			}) // FJ4.4CAP2_lig200_curate_v1.txt

			Convey("which can't parse a non-existant guide file", func() {
				_, err := p.Parse("non-existant")
				So(err, ShouldNotBeNil)
			})

			Convey("which can't parse an invalid guide file", func() {
				name := "nameD"
				guideFilePath := filepath.Join(guideDir, name+guideExtension)
				os.WriteFile(guideFilePath, []byte(`HGNC	Length	Barcode	Batch	Seed	Mul	
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	3b0	
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0	
`), 0777) // Tushars Test without last column and mismatched header and values

				_, err := p.Parse(name)
				So(err, ShouldNotBeNil)
			})
		})
	})
}