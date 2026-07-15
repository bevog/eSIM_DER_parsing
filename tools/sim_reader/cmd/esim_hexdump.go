package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"sim_reader/esim"
	"sim_reader/output"
)

var esimHexdumpOutput string

var esimHexdumpCmd = &cobra.Command{
	Use:   "hexdump <profile.der>",
	Short: "Generate structured hexdump of a DER profile",
	Long: `Generate structured hexdump of a DER profile.

Examples:
  sim_reader esim hexdump profile.der
  sim_reader esim hexdump profile.der -o profile.hex`,
	Args: cobra.ExactArgs(1),
	Run:  runEsimHexdump,
}

func init() {
	esimHexdumpCmd.Flags().StringVarP(&esimHexdumpOutput, "output", "o", "",
		"Output file for hexdump (prints to stdout if not specified)")
	esimCmd.AddCommand(esimHexdumpCmd)
}

func runEsimHexdump(cmd *cobra.Command, args []string) {
	profilePath := args[0]

	data, err := os.ReadFile(profilePath)
	if err != nil {
		output.PrintError(fmt.Sprintf("Failed to read profile: %v", err))
		os.Exit(1)
	}

	hexdump := esim.FormatHexdump(data)

	if esimHexdumpOutput == "" {
		fmt.Print(hexdump)
	} else {
		if err := os.WriteFile(esimHexdumpOutput, []byte(hexdump), 0644); err != nil {
			output.PrintError(fmt.Sprintf("Failed to write output file: %v", err))
			os.Exit(1)
		}
		output.PrintSuccess(fmt.Sprintf("Hexdump saved to %s", esimHexdumpOutput))
	}
}
