/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"selex-cli/batch"
	"selex-cli/output"
	"selex-cli/seqDeDuper"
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

		fmt.Println("Parsing batch file...")
		parser, err := batch.New(filepath.Dir(batchPath))
		if err != nil {
			return err
		}

		batch, err := parser.Parse(batchName)
		if err != nil {
			return err
		}

		cmds := []string{}
		deDupCmds := []string{}
		phpInterg := []*output.ToPhp{}
		trimPfmCmds := []string{}
		pfmLogosCmds := []string{}

		for batch.Rows() {
			info, err := batch.Info()
			if err != nil {
				return err
			}

			i, _ := info.Marshal()
			fmt.Println(string(i))

			return nil

			fmt.Println("Generating actions for", info)

			if info.Unique {
				err := seqDeDuper.CreateUniques(info)
				if err != nil {
					return err
				}

				deDupCmds = append(deDupCmds, "selex-cli deDup --origin "+info.BakPath()+" --dest "+info.BakUniquePath()+" && echo "+time.Now().String())
				deDupCmds = append(deDupCmds, "selex-cli deDup --origin "+info.SigPath()+" --dest "+info.SigUniquePath()+" && echo "+time.Now().String())
			}

			cmdComplete := []string{}

			var sk40 *spacek40.Spacek40

			switch {
			case destDir != "":
				sk40, err = spacek40.NewBase(*info, logoCutoff, output.BaseFileName(info), destDir)
				if err != nil {
					return err
				}
				for _, mvCommand := range output.MoveOutputFilesCmds(sk40, destDir) {
					cmdComplete = append(cmdComplete, mvCommand)
					cmdComplete = append(cmdComplete, sk40.Command())
				}
			case phpDataRoot != "":
				sk40, err = spacek40.NewBase(*info, logoCutoff, output.BaseFileName(info), filepath.Join(phpDataRoot, "tmp"))
				if err != nil {
					return err
				}
				cmdComplete = append(cmdComplete, sk40.Command())
				phpInterg = append(phpInterg, output.NewPHP(sk40, info, phpDataRoot))
			}
			cmdComplete = append(cmdComplete, sk40.PfmCommand())
			trimPfmCmds = append(trimPfmCmds, sk40.TrimPfmCommand()+" && echo "+time.Now().String())
			pfmLogosCmds = append(pfmLogosCmds, sk40.ShortPfmCommand()+" && echo "+time.Now().String())

			cmdComplete = append(cmdComplete, "echo "+time.Now().String())
			cmds = append(cmds, strings.Join(cmdComplete, " && "))
		}

		wrClient, err := wr.New(time.Hour)
		if err != nil {
			return err
		}

		if len(deDupCmds) != 0 {
			fmt.Println("Running de dup commands...")
			err = wrClient.ExecuteAndWait(deDupCmds)
			if err != nil {
				return err
			}
		}
		fmt.Println("Running spacek40 commands...")
		err = wrClient.ExecuteAndWait(cmds)
		if err != nil {
			return err
		}

		fmt.Println("Trimming PFMs...")
		err = wrClient.ExecuteAndWait(trimPfmCmds)
		if err != nil {
			return err
		}

		fmt.Println("Generating pfm logo...")
		err = wrClient.ExecuteAndWait(pfmLogosCmds)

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

	logoCmd.Flags().IntVar(&logoCutoff, "cutoff", 200, "The cutoff to use when generating the files")
	logoCmd.Flags().StringVar(&destDir, "dest-dir", "", "Optionally: The absolute path to the output directory")

}
