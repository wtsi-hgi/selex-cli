package cmd

import (
	"log"

	"github.com/spf13/cobra"
)

var pagRow string
var pagOutputMode string
var pagOutputDir string

// processAutoGenCmd represents the processAutoGen command
var processAutoGenCmd = &cobra.Command{
	Use:    "processAutoGenStep",
	Hidden: true,
	Short:  "",
	Long:   ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		val, err := checkEnvVar("SELEX_AUTOGEN_DIR")
		if err != nil {
			return err
		}

		info, sk40Client, err := initSubCommand(pagRow, "dir", &val)
		if err != nil {
			return err
		}

		out, err := sk40Client.AutoSeedGenStep(info)
		if err != nil {
			return err
		}

		log.Println("Seed discovered:")
		log.Println(out)

		return nil
	},
}

func init() {
	rootCmd.AddCommand(processAutoGenCmd)
	processAutoGenCmd.Flags().StringVar(&pagRow, "row", "", "")
	err := processAutoGenCmd.MarkFlagRequired("row")
	if err != nil {
		return
	}

	processAutoGenCmd.Flags().StringVar(&pagOutputMode, "outputMode", "", "")
	processAutoGenCmd.Flags().StringVar(&pagOutputDir, "outputDir", "", "")

}
