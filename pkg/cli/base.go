package cli

import "github.com/spf13/cobra"

// CLI is the root command of the gochess cli
var CLI = &cobra.Command{
	Use:     "gochess",
	Version: "0.0.1",
	Short:   "",
	Long:    ``,
	Run: func(cmd *cobra.Command, args []string) {
		return
	},
}
