package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const Version = "v0.1.0-dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("codeclash %s\n", Version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
