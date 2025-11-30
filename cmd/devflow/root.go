package devflow

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devflow",
	Short: "DevFlow - Adaptive AI Environment Manager",
	Long: `DevFlow is an open-source platform that automates the setup of optimal
AI development environments through intelligent detection and adaptive
configuration.

DevFlow detects your actual tech stack and versions, then generates
optimized configurations for your AI coding agents (Claude CLI, Cursor, etc.)
that match your project's specific setup.`,
	Version: "1.0.0",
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
