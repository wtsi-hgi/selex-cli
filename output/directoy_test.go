package output

import (
	"os"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/spacek40"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestSpacek40(t *testing.T) {
	Convey("Given a sk40 instance", t, func() {
		batchDir := t.TempDir()
		p, err := batch.New(batchDir)
		So(err, ShouldBeNil)
		name := "name"
		batchFilePath := filepath.Join(batchDir, name+batch.BatchFileExtension)
		_ = os.WriteFile(batchFilePath, []byte(`HGNC	Length	Barcode	Batch	Seed	Mul	Cyc	DOMAIN
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	3b0	lig147
40NALX3N	DBD	40NALX3N	NCAP	TAATTG	1	4b0	lig147
`), 0777) // Tushars Test

		b, err := p.Parse(name)
		defer b.Close()

		Convey("you can get a list of commands to move files to a directory", func() {
			rowNums := 0

			for b.Rows() {
				info, err := b.Info()
				So(err, ShouldBeNil)
				cutoff := 100
				sk40, err := spacek40.NewBase(*info, cutoff, "sp40.tmp", "")
				So(sk40, ShouldNotBeNil)
				So(err, ShouldBeNil)
				switch rowNums {
				case 0:
					So(MoveOutputFilesCmds(sk40, "t1"), ShouldEqual, []string{
						"mkdir -p t1",
						"if [ -e \"40NALX3NNCAP3_sig.seq_ADM_background_corrected_riverlake_logo.svg\" ]; then mv \"40NALX3NNCAP3_sig.seq_ADM_background_corrected_riverlake_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP3_sig.seq_ADM_logo.svg\" ]; then mv \"40NALX3NNCAP3_sig.seq_ADM_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP3_sig.seq_ADM_riverlake_logo.svg\" ]; then mv \"40NALX3NNCAP3_sig.seq_ADM_riverlake_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP3_sig.seq_logo.svg\" ]; then mv \"40NALX3NNCAP3_sig.seq_logo.svg\" \"t1\"; fi",
						"if [ -e \"sp40.tmp_short.pfm.png\" ]; then mv \"sp40.tmp_short.pfm.png\" \"t1\"; fi", "if [ -e \"sp40.tmp_short.pfm\" ]; then mv \"sp40.tmp_short.pfm\" \"t1\"; fi",
					})
				case 1:
					So(MoveOutputFilesCmds(sk40, "t1"), ShouldEqual, []string{
						"mkdir -p t1",
						"if [ -e \"40NALX3NNCAP4_sig.seq_ADM_background_corrected_riverlake_logo.svg\" ]; then mv \"40NALX3NNCAP4_sig.seq_ADM_background_corrected_riverlake_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP4_sig.seq_ADM_logo.svg\" ]; then mv \"40NALX3NNCAP4_sig.seq_ADM_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP4_sig.seq_ADM_riverlake_logo.svg\" ]; then mv \"40NALX3NNCAP4_sig.seq_ADM_riverlake_logo.svg\" \"t1\"; fi",
						"if [ -e \"40NALX3NNCAP4_sig.seq_logo.svg\" ]; then mv \"40NALX3NNCAP4_sig.seq_logo.svg\" \"t1\"; fi",
						"if [ -e \"sp40.tmp_short.pfm.png\" ]; then mv \"sp40.tmp_short.pfm.png\" \"t1\"; fi", "if [ -e \"sp40.tmp_short.pfm\" ]; then mv \"sp40.tmp_short.pfm\" \"t1\"; fi",
					})
				}

				rowNums++
			}
		})

	})
}
