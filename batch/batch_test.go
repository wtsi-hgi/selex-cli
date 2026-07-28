package batch

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestBatchParsing(t *testing.T) {
	Convey("Given a batch directory and file", t, func() {
		batchDir := t.TempDir()

		Convey("You can make a New Parser", func() {
			_, err := New("/non-existent")
			So(err, ShouldNotBeNil)

			p, err := New(batchDir)
			So(err, ShouldBeNil)

			Convey("which can parse a batch file that has GROUP and has 10 columns", func() {
				name := "nameA"
				batchFilePath := filepath.Join(batchDir, name+BatchFileExtension)
				_ = os.WriteFile(batchFilePath, []byte(`GROUP									
BCL6B	DBD	TGCGGG20NGA	AC	TGCTTTCTAGGAATTMM	2	4	C2H2	monomeric	
CTCF	Full	TAGCGA20NGCT	AJ	NGCGCCMYCTAGYGGTN	2	4	C2H2	monomeric	
EGR1	DBD	TCTCTT20NGA	Y	NMCGCCCMCGCANN	2	2	C2H2	monomeric	
`), 0777) //Test4AllHuman

				b, err := p.Parse(name)
				So(err, ShouldBeNil)
				defer b.Close()
				So(b, ShouldNotBeNil)
				So(b.MotifColumns, ShouldEqual, 1)

				rowNum := 0

				var infoRows []*BInfo

				for b.Rows() {
					for b.Motifs() {
						So(b.Err, ShouldBeNil)

						info, err := b.Info()
						So(err, ShouldBeNil)
						So(info, ShouldNotBeNil)

						kLen, err := info.KmerSize()
						So(err, ShouldBeNil)

						switch rowNum {
						case 0:
							So(info.Name, ShouldEqual, "BCL6B")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "TGCGGG20NGA")
							So(info.Batch, ShouldEqual, "AC")
							So(info.Seed, ShouldEqual, "TGCTTTCTAGGAATTMM")
							So(info.Mul, ShouldEqual, 2)
							So(info.Cycle, ShouldEqual, "4")
							So(info.F1, ShouldEqual, "C2H2")
							So(info.F2, ShouldEqual, "monomeric")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "3")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TGCGGG20NGAAC4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TGCGGG20NGAAC4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TGCGGG20NGAAC3"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TGCGGG20NGAAC3"+UniqueFileSuffix)
						case 1:
							So(info.Name, ShouldEqual, "CTCF")
							So(info.IType, ShouldEqual, "Full")
							So(info.Barcode, ShouldEqual, "TAGCGA20NGCT")
							So(info.Batch, ShouldEqual, "AJ")
							So(info.Seed, ShouldEqual, "NGCGCCMYCTAGYGGTN")
							So(info.Mul, ShouldEqual, 2)
							So(info.Cycle, ShouldEqual, "4")
							So(info.F1, ShouldEqual, "C2H2")
							So(info.F2, ShouldEqual, "monomeric")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "3")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TAGCGA20NGCTAJ4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TAGCGA20NGCTAJ4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TAGCGA20NGCTAJ3"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TAGCGA20NGCTAJ3"+UniqueFileSuffix)
						case 2:
							So(info.Name, ShouldEqual, "EGR1")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "TCTCTT20NGA")
							So(info.Batch, ShouldEqual, "Y")
							So(info.Seed, ShouldEqual, "NMCGCCCMCGCANN")
							So(info.Mul, ShouldEqual, 2)
							So(info.Cycle, ShouldEqual, "2")
							So(info.F1, ShouldEqual, "C2H2")
							So(info.F2, ShouldEqual, "monomeric")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "2")
							So(info.bakCycle, ShouldEqual, "1")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TCTCTT20NGAY2"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TCTCTT20NGAY2"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TCTCTT20NGAY1"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TCTCTT20NGAY1"+UniqueFileSuffix)

						}

						infoRows = append(infoRows, info)

						rowNum++
					}
				}

				Convey("You can override the sigCycle and bakCycle", func() {

					rowsBarcodeBatch := []string{"TGCGGG20NGAAC", "TAGCGA20NGCTAJ", "TCTCTT20NGAY"}

					for rIdx, infoRow := range infoRows {
						for idx, cycle := range []string{"7b3", "6b3", "5b3", "4", "5b3u"} {
							err := infoRow.SetCycle(cycle)
							So(err, ShouldBeNil)

							switch idx {
							case 0:
								So(infoRow.sigCycle, ShouldEqual, "7")
								So(infoRow.bakCycle, ShouldEqual, "3")
								So(infoRow.unique, ShouldBeFalse)

								So(infoRow.SigPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"7"+SeqFileSuffix)
								So(infoRow.SigUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"7"+UniqueFileSuffix)
								So(infoRow.BakPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+SeqFileSuffix)
								So(infoRow.BakUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+UniqueFileSuffix)
							case 1:
								So(infoRow.sigCycle, ShouldEqual, "6")
								So(infoRow.bakCycle, ShouldEqual, "3")
								So(infoRow.unique, ShouldBeFalse)

								So(infoRow.SigPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"6"+SeqFileSuffix)
								So(infoRow.SigUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"6"+UniqueFileSuffix)
								So(infoRow.BakPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+SeqFileSuffix)
								So(infoRow.BakUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+UniqueFileSuffix)
							case 2:
								So(infoRow.sigCycle, ShouldEqual, "5")
								So(infoRow.bakCycle, ShouldEqual, "3")
								So(infoRow.unique, ShouldBeFalse)

								So(infoRow.SigPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"5"+SeqFileSuffix)
								So(infoRow.SigUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"5"+UniqueFileSuffix)
								So(infoRow.BakPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+SeqFileSuffix)
								So(infoRow.BakUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+UniqueFileSuffix)
							case 3:
								So(infoRow.sigCycle, ShouldEqual, "4")
								So(infoRow.bakCycle, ShouldEqual, "3")
								So(infoRow.unique, ShouldBeFalse)

								So(infoRow.SigPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"4"+SeqFileSuffix)
								So(infoRow.SigUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"4"+UniqueFileSuffix)
								So(infoRow.BakPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+SeqFileSuffix)
								So(infoRow.BakUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+UniqueFileSuffix)
							case 4:
								So(infoRow.sigCycle, ShouldEqual, "5")
								So(infoRow.bakCycle, ShouldEqual, "3")
								So(infoRow.unique, ShouldBeTrue)

								So(infoRow.SigPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"5"+SeqFileSuffix)
								So(infoRow.SigUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"5"+UniqueFileSuffix)
								So(infoRow.BakPath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+SeqFileSuffix)
								So(infoRow.BakUniquePath(), ShouldEqual, rowsBarcodeBatch[rIdx]+"3"+UniqueFileSuffix)
							}
						}
					}
				})
			})

			Convey("which can parse a batch file that has 2 GROUP lines and has 10 columns", func() {
				name := "nameB"
				batchFilePath := filepath.Join(batchDir, name+BatchFileExtension)
				_ = os.WriteFile(batchFilePath, []byte(`GROUP						
GROUP	bHLH	Max							
HsMAX	DBD	TGACCT20NGA	Y	NNCACGTGNN	1	2			
HsMAX	DBD	TGACCT20NGA	Y	CACGTGNNNNNCACGTG	1	3			
DmMax_bHLH	Full	TGCAAG20NAAC	KA	ANCACGTGNT	1	6			
`), 0777) //man_ciona_fly

				b, err := p.Parse(name)
				So(err, ShouldBeNil)
				defer b.Close()

				So(b, ShouldNotBeNil)
				So(b.MotifColumns, ShouldEqual, 1)

				rowNum := 0

				for b.Rows() {
					for b.Motifs() {
						So(b.Err, ShouldBeNil)

						info, err := b.Info()
						So(err, ShouldBeNil)
						So(info, ShouldNotBeNil)

						kLen, err := info.KmerSize()
						So(err, ShouldBeNil)

						switch rowNum {
						case 0:
							So(info.Name, ShouldEqual, "HsMAX")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "TGACCT20NGA")
							So(info.Batch, ShouldEqual, "Y")
							So(info.Seed, ShouldEqual, "NNCACGTGNN")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "2")
							So(info.F1, ShouldEqual, "")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "2")
							So(info.bakCycle, ShouldEqual, "1")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TGACCT20NGAY2"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TGACCT20NGAY2"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TGACCT20NGAY1"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TGACCT20NGAY1"+UniqueFileSuffix)
						case 1:
							So(info.Name, ShouldEqual, "HsMAX")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "TGACCT20NGA")
							So(info.Batch, ShouldEqual, "Y")
							So(info.Seed, ShouldEqual, "CACGTGNNNNNCACGTG")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "3")
							So(info.F1, ShouldEqual, "")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "3")
							So(info.bakCycle, ShouldEqual, "2")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TGACCT20NGAY3"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TGACCT20NGAY3"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TGACCT20NGAY2"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TGACCT20NGAY2"+UniqueFileSuffix)

						case 2:
							So(info.Name, ShouldEqual, "DmMax_bHLH")
							So(info.IType, ShouldEqual, "Full")
							So(info.Barcode, ShouldEqual, "TGCAAG20NAAC")
							So(info.Batch, ShouldEqual, "KA")
							So(info.Seed, ShouldEqual, "ANCACGTGNT")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "6")
							So(info.F1, ShouldEqual, "")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 20)
							So(info.sigCycle, ShouldEqual, "6")
							So(info.bakCycle, ShouldEqual, "5")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "TGCAAG20NAACKA6"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TGCAAG20NAACKA6"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TGCAAG20NAACKA5"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TGCAAG20NAACKA5"+UniqueFileSuffix)

						}
						rowNum++
					}
				}
			})

			Convey("which can parse a batch file that does not have GROUP and has 10 columns", func() {
				name := "nameC"
				batchFilePath := filepath.Join(batchDir, name+BatchFileExtension)
				_ = os.WriteFile(batchFilePath, []byte(`HGNC	Length	Barcode	Batch	Seed	Mul	Cyc	DOMAIN
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	3b0	lig147
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0	lig147
`), 0777) // Tushars Test

				b, err := p.Parse(name)
				So(err, ShouldBeNil)
				defer b.Close()

				So(b, ShouldNotBeNil)
				So(b.MotifColumns, ShouldEqual, 1)

				rowNum := 0

				for b.Rows() {
					for b.Motifs() {
						So(b.Err, ShouldBeNil)

						info, err := b.Info()
						So(err, ShouldBeNil)
						So(info, ShouldNotBeNil)

						kLen, err := info.KmerSize()
						So(err, ShouldBeNil)

						switch rowNum {
						case 0:
							So(info.Name, ShouldEqual, "40NALX3N")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "40NALX3N")
							So(info.Batch, ShouldEqual, "NCAP")
							So(info.Seed, ShouldEqual, "TAATTG")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "3b0")
							So(info.F1, ShouldEqual, "lig147")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 40)
							So(info.sigCycle, ShouldEqual, "3")
							So(info.bakCycle, ShouldEqual, "0")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "40NALX3NNCAP3"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "40NALX3NNCAP3"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "40NALX3N"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "40NALX3N"+UniqueFileSuffix)
						case 1:
							So(info.Name, ShouldEqual, "40NALX3N")
							So(info.IType, ShouldEqual, "DBD")
							So(info.Barcode, ShouldEqual, "40NALX3N")
							So(info.Batch, ShouldEqual, "NCAP")
							So(info.Seed, ShouldEqual, "TAATTG")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "4b0")
							So(info.F1, ShouldEqual, "lig147")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 40)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "0")
							So(info.unique, ShouldBeFalse)

							So(info.SigPath(), ShouldEqual, "40NALX3NNCAP4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "40NALX3NNCAP4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "40NALX3N"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "40NALX3N"+UniqueFileSuffix)
						}
						rowNum++
					}
				}

			})

			Convey("which can parse a batch file that has GROUP, 20 columns and a cycle with b and u", func() {
				name := "nameE"
				batchFilePath := filepath.Join(batchDir, name+BatchFileExtension)
				_ = os.WriteFile(batchFilePath, []byte(`Hng	Clone	BARCODE	BBATCH	SEED	MULTINOMIAL	CYCLE	comment 1	Comment 2	Comment 3
Hongya-10	Monocytes	TAC40NTCATAA	BWX	GTCACGTGAC	1	4b0u	tissue from old mouse
Hongya-10	Monocytes	TAC40NTCATAA	BWX	GCGCATGCGC	1	4b0u	tissue from old mouse
Hongya-10	Monocytes	TAC40NTCATAA	BWX	TGGCANNNTGCCA	1	4b0u	tissue from old mouse
`), 0777) // commonTFs_BWX.txt

				b, err := p.Parse(name)
				So(err, ShouldBeNil)
				defer b.Close()
				So(b, ShouldNotBeNil)
				So(b.MotifColumns, ShouldEqual, 1)

				rowNum := 0

				for b.Rows() {
					for b.Motifs() {
						So(b.Err, ShouldBeNil)

						info, err := b.Info()
						So(err, ShouldBeNil)
						So(info, ShouldNotBeNil)

						kLen, err := info.KmerSize()
						So(err, ShouldBeNil)

						switch rowNum {
						case 0:
							So(info.Name, ShouldEqual, "Hongya-10")
							So(info.IType, ShouldEqual, "Monocytes")
							So(info.Barcode, ShouldEqual, "TAC40NTCATAA")
							So(info.Batch, ShouldEqual, "BWX")
							So(info.Seed, ShouldEqual, "GTCACGTGAC")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "4b0u")
							So(info.F1, ShouldEqual, "tissue from old mouse")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 40)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "0")
							So(info.unique, ShouldBeTrue)

							So(info.SigPath(), ShouldEqual, "TAC40NTCATAABWX4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TAC40NTCATAABWX4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TAC40NTCATAA"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TAC40NTCATAA"+UniqueFileSuffix)

						case 1:
							So(info.Name, ShouldEqual, "Hongya-10")
							So(info.IType, ShouldEqual, "Monocytes")
							So(info.Barcode, ShouldEqual, "TAC40NTCATAA")
							So(info.Batch, ShouldEqual, "BWX")
							So(info.Seed, ShouldEqual, "GCGCATGCGC")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "4b0u")
							So(info.F1, ShouldEqual, "tissue from old mouse")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 40)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "0")
							So(info.unique, ShouldBeTrue)

							So(info.SigPath(), ShouldEqual, "TAC40NTCATAABWX4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TAC40NTCATAABWX4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TAC40NTCATAA"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TAC40NTCATAA"+UniqueFileSuffix)

						case 2:
							So(info.Name, ShouldEqual, "Hongya-10")
							So(info.IType, ShouldEqual, "Monocytes")
							So(info.Barcode, ShouldEqual, "TAC40NTCATAA")
							So(info.Batch, ShouldEqual, "BWX")
							So(info.Seed, ShouldEqual, "TGGCANNNTGCCA")
							So(info.Mul, ShouldEqual, 1)
							So(info.Cycle, ShouldEqual, "4b0u")
							So(info.F1, ShouldEqual, "tissue from old mouse")
							So(info.F2, ShouldEqual, "")
							So(info.F3, ShouldEqual, "")

							So(kLen, ShouldEqual, 40)
							So(info.sigCycle, ShouldEqual, "4")
							So(info.bakCycle, ShouldEqual, "0")
							So(info.unique, ShouldBeTrue)

							So(info.SigPath(), ShouldEqual, "TAC40NTCATAABWX4"+SeqFileSuffix)
							So(info.SigUniquePath(), ShouldEqual, "TAC40NTCATAABWX4"+UniqueFileSuffix)
							So(info.BakPath(), ShouldEqual, "TAC40NTCATAA"+SeqFileSuffix)
							So(info.BakUniquePath(), ShouldEqual, "TAC40NTCATAA"+UniqueFileSuffix)

						}

						rowNum++
					}
				}
			})

			Convey("which can't parse a non-existant batch file", func() {
				_, err := p.Parse("non-existent")
				So(err, ShouldNotBeNil)
			})
		})
	})
}
