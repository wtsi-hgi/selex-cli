/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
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

SELEX_PHP_ROOT: Directory matching the php data folder
SELEX_SEQ_DIR: Directory matching the sequence directory
SELEX_BATCH_DIR: Directory matching the batch directory
`,
	RunE: func(cmd *cobra.Command, args []string) error {

		if val, ok := os.LookupEnv("SELEX_PHP_ROOT"); ok {
			phpDataRoot = val
		} else if destDir == "" {
			return errors.New("SELEX_PHP_ROOT environment variable not set")
		}
		if val, ok := os.LookupEnv("SELEX_SEQ_DIR"); ok {
			seqDir = val
		} else {
			return errors.New("SELEX_PHP_ROOT environment variable not set")
		}
		if val, ok := os.LookupEnv("SELEX_BATCH_DIR"); ok {
			batchPath = val
		} else {
			return errors.New("SELEX_BATCH_DIR environment variable not set")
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

		fmt.Println("Parsing batch file...")

		cmds := []string{}
		deDupCmds := []string{}
		phpInterg := []*output.ToPhp{}

		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}

			fmt.Println("Generating actions for ", info)

			if info.Unique {
				err := SequenceDeDuper.CreateUniques(info)
				if err != nil {
					return err
				}

				deDupCmds = append(deDupCmds, "selex-cli deDup --origin "+info.BakPath()+" --dest "+info.BakUniquePath()+" && echo "+time.Now().String())
				deDupCmds = append(deDupCmds, "selex-cli deDup --origin "+info.SigPath()+" --dest "+info.SigUniquePath()+" && echo "+time.Now().String())
			}

			sk40, err := spacek40.NewLogo(*info, logoCutoff)
			if err != nil {
				return err
			}

			cmdComplete := []string{}
			cmdComplete = append(cmdComplete, sk40.Command())
			cmdComplete = append(cmdComplete, "echo "+time.Now().String())

			switch {
			case destDir != "":
				for _, mvCommand := range output.MoveOutputFilesCmds(sk40, destDir) {
					cmdComplete = append(cmdComplete, mvCommand)
					cmds = append(cmds, strings.Join(cmdComplete, " && "))
				}
			case phpDataRoot != "":
				phpInterg = append(phpInterg, output.New(sk40, info, phpDataRoot))
				cmds = append(cmds, strings.Join(cmdComplete, " && "))
			}
		}

		wrClient, err := wr.New(time.Hour)
		if err != nil {
			return err
		}

		fmt.Println("Running de dup commands...")
		err = wrClient.ExectuteAndWait(deDupCmds)
		if err != nil {
			return err
		}
		fmt.Println("Running spacek40 commands...")
		err = wrClient.ExectuteAndWait(cmds)
		if err != nil {
			return err
		}

		if phpDataRoot != "" {
			fmt.Println("Moving to PHP server..")
			for _, p := range phpInterg {
				err := p.IntegrateToPHPRoot()
				if err != nil {
					return err
				}
			}
		}
		fmt.Println("Done")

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
