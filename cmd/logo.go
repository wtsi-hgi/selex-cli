/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"path/filepath"
	"selex-cli/SequenceDeDuper"
	"selex-cli/batch"
	"selex-cli/output"
	"selex-cli/spacek40"
	"selex-cli/wr"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var batchPath string
var batchName string
var logoCutoff int
var seqDir string
var destDir string
var phpDataRoot string

// logoCmd represents the logo command
var logoCmd = &cobra.Command{
	Use:   "logo",
	Short: "Generate logo files",
	Long:  `The logo command will generate the logo files of a given batch file`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if seqDir != "" {
			batch.SequencesDir = seqDir
		}

		parser, err := batch.New(filepath.Dir(batchPath))
		if err != nil {
			return err
		}

		fName := filepath.Base(batchPath)
		extPos := strings.LastIndexByte(fName, '.')
		basename := fName[:extPos]

		batch, err := parser.Parse(basename)
		if err != nil {
			return err
		}

		var cmds []string

		var phpInterg []*output.ToPhp
		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}

			if info.Unique {
				err := SequenceDeDuper.CreateUniques(info)
				if err != nil {
					return err
				}
			}

			sk40, err := spacek40.NewLogo(*info, logoCutoff)
			if err != nil {
				return err
			}

			cmdComplete := []string{sk40.Command() + " && echo " + time.Now().String()}

			switch {
			case destDir != "":
				for _, mvCommand := range output.MoveOutputFilesCmds(sk40, destDir) {
					cmdComplete = append(cmdComplete, mvCommand)
					cmds = append(cmds, strings.Join(cmdComplete, " && "))
				}
			case phpDataRoot != "":
				phpInterg = append(phpInterg, output.New(sk40, info, phpDataRoot))
				cmds = append(cmds, cmdComplete...)
			}

		}

		wrClient, err := wr.New(time.Hour)
		if err != nil {
			return err
		}

		err = wrClient.ExectuteAndWait(cmds)
		if err != nil {
			return err
		}

		if phpDataRoot != "" {
			for _, p := range phpInterg {
				err := p.IntegrateToPHPRoot()
				if err != nil {
					return err
				}
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(logoCmd)

	logoCmd.Flags().StringVar(&batchPath, "batch-path", "", "Path to a batch file")

	logoCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "The cutoff to use when generating the files")

	logoCmd.Flags().StringVar(&seqDir, "seq-dir", "", "The absolute path to the sequence directory")
	err := logoCmd.MarkFlagRequired("seq-dir")
	if err != nil {
		return
	}

	logoCmd.Flags().StringVar(&destDir, "dest-dir", "", "The absolute path to the output directory")
	logoCmd.Flags().StringVar(&phpDataRoot, "dest-selex", "", "The absolute path to the data root dir in PHP server")

	logoCmd.MarkFlagsMutuallyExclusive("dest-dir", "dest-selex")

}
