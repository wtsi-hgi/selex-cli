package cmd

import (
	"errors"
	"log"
	"os"
	"selex-cli/batch"
	"selex-cli/spacek40"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:     "selex-cli",
	Short:   "CLI utility to run the selex analysis through spacek40 and wr",
	Long:    `CLI utility to run the selex analysis through spacek40 and wr`,
	Version: "1.2.2_parallel_autoSeed",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

const (
	selexAutoGenSeedStep  = "0-selex-cli-AutoGenStep"
	selexAutoGenSeedJoin  = "0.1-selex-cli-AutoGenJoin"
	selexAutoGenSeedBatch = "0.2-selex-cli-AutoGenBatch"
	selexWellGroup        = "1-selex-cli-processWell"
	selexKmerSpace        = "2-selex-cli-kmerSpace"
	selexAutoSeedFork     = "2-selex-cli-autoseed"
	selexAutoSeedStep     = "4-selex-cli-autoSeedStep"
	selexAutoSeedJoin     = "5-selex-cli-autoSeedJoin"
	selexPfmPlots         = "2-selex-cli-pfm"
)

func initSubCommand(row string, dirMode string, outputDir *string) (*batch.BInfo, *spacek40.Client, error) {
	info, err := batch.UnmarshalBInfo([]byte(row))
	if err != nil {
		return nil, nil, err
	}

	tmpDir, err := os.Getwd()
	if err != nil {
		return nil, nil, err
	}

	sk40, err := parseArgs(dirMode, outputDir, tmpDir)
	if err != nil {
		return nil, nil, err
	}

	return info, sk40, nil
}

func depGroup(group, id string) string {
	return group + "-" + id
}

func checkEnvVar(env string) (string, error) {
	if val, ok := os.LookupEnv(env); ok {
		return val, nil
	}
	return "", errors.New(env + " environment variable not set")
}

func checkDirExists(dir string) error {
	_, err := os.Stat(dir)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return errors.New(dir + " does not exist")
	case errors.Is(err, os.ErrPermission):
		return errors.New(dir + " permission denied")
	}
	return nil
}

func parseArgs(dirMode string, outputDir *string, tmpDir string) (*spacek40.Client, error) {
	val, err := checkEnvVar("SELEX_SEQ_DIR")
	if err != nil {
		return nil, err
	}

	err = checkDirExists(val)
	if err != nil {
		return nil, err
	}
	batch.SequencesDir = val

	log.Println("Setting output mode to:", dirMode)

	var oMode spacek40.OutMode
	switch dirMode {
	case "dir":
		oMode = spacek40.Directory
		if *outputDir == "" {
			*outputDir, err = os.Getwd()
			if err != nil {
				return nil, err
			}
		}
	case "php":
		*outputDir, err = checkEnvVar("SELEX_PHP_ROOT")
		if err != nil {
			return nil, err
		}
		oMode = spacek40.Php
	default:
		return nil, errors.New("invalid output mode")
	}

	sk40Client := spacek40.New(oMode, *outputDir, tmpDir)

	return sk40Client, nil
}
