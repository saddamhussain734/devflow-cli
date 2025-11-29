package devflow

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devflow",
	Short: "DevFlow - AI Developer Environment Manager",
	Long: `DevFlow is an open-source platform that automates the setup of optimal
AI development environments through intent-based configuration and
community-driven blueprints.

Transform the complex, fragmented AI tool setup process into a single
command that configures everything you need based on your stack, workflow,
and intent.`,
	Version: "0.1.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(contributeCmd)
}
