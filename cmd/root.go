package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "codeclash",
	Short: "CodeClash — AI coding agents battle head-to-head",
	Long:  "CodeClash pits two AI coding agents against each other on the same challenge in a split-screen terminal UI.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
