/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"os"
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
	Short: "Generate logo files.",
	Long: `The logo command will generate the logo files of a given batch file. The following env variables and wr are needed:

SELEX-PHP-ROOT: Directory matching the php data folder
SELEX-SEQ-DIR: Directory matching the sequence directory
SELEX-BATCH-DIR: Directory matching the batch directory
`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if val, ok := os.LookupEnv("SELEX-PHP-ROOT"); ok || destDir != "" {
			phpDataRoot = val
		} else {
			return errors.New("SELEX-PHP-ROOT environment variable not set")
		}
		if val, ok := os.LookupEnv("SELEX-SEQ-DIR"); ok {
			seqDir = val
		} else {
			return errors.New("SELEX-PHP-ROOT environment variable not set")
		}
		if val, ok := os.LookupEnv("SELEX-BATCH-DIR"); ok {
			batchPath = val
		} else {
			return errors.New("SELEX-BATCH-DIR environment variable not set")
		}
		if seqDir != "" {
			batch.SequencesDir = seqDir
		}

		parser, err := batch.New(filepath.Dir(batchPath))
		if err != nil {
			return err
		}

		batch, err := parser.Parse(batchName)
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

	logoCmd.Flags().StringVar(&batchName, "batch-name", "", "The name of the batch file to calculate")
	logoCmd.MarkFlagsOneRequired("batch-name")

	logoCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "The cutoff to use when generating the files")
	logoCmd.Flags().StringVar(&destDir, "dest-dir", "", "Optionally: The absolute path to the output directory")

}
