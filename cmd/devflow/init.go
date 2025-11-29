package devflow

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/devflow/cli/internal/blueprint"
	"github.com/devflow/cli/internal/config"
	"github.com/devflow/cli/internal/writer"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize DevFlow in your project",
	Long: `Initialize DevFlow in the current directory by answering a few questions
about your stack, workflow, and tools. DevFlow will configure your AI
development environment with optimal settings.`,
	Run: runInit,
}

func runInit(cmd *cobra.Command, args []string) {
	fmt.Println("🚀 DevFlow Init - Setting up your AI development environment...")
	fmt.Println()

	// Get flags
	stackFlag, _ := cmd.Flags().GetString("stack")
	blueprintFlag, _ := cmd.Flags().GetString("blueprint")
	yesFlag, _ := cmd.Flags().GetBool("yes")

	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to get current directory: %v\n", err)
		os.Exit(1)
	}

	// Interactive prompts if not using -y flag
	var selectedStack string
	var blueprintPath string

	if !yesFlag {
		prompter := config.NewPrompter()

		// Select stack
		if stackFlag == "" {
			availableStacks := []string{"laravel", "node", "python", "django", "rails"}
			selectedStack = prompter.Select("What's your primary stack?", availableStacks)
		} else {
			selectedStack = stackFlag
		}

		// For now, we only have Laravel blueprint
		if selectedStack != "laravel" {
			fmt.Printf("\n⚠️  Blueprint for '%s' is not yet available.\n", selectedStack)
			fmt.Println("Currently available: laravel")
			fmt.Println("\nWould you like to use the Laravel blueprint as a template? (y/n)")
			if !prompter.Confirm("Use Laravel blueprint", false) {
				fmt.Println("Exiting. Run 'devflow init' again when a blueprint for your stack is available.")
				return
			}
			selectedStack = "laravel"
		}
	} else {
		selectedStack = stackFlag
		if selectedStack == "" {
			selectedStack = "laravel"
		}
	}

	// Determine blueprint path
	if blueprintFlag != "" {
		blueprintPath = blueprintFlag
	} else {
		// Look for blueprint in the CLI's blueprint directory
		execPath, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to get executable path: %v\n", err)
			os.Exit(1)
		}
		execDir := filepath.Dir(execPath)
		blueprintPath = filepath.Join(execDir, "blueprints", fmt.Sprintf("%s-api.yaml", selectedStack))

		// Fallback: check relative to current directory (for development)
		if _, err := os.Stat(blueprintPath); os.IsNotExist(err) {
			blueprintPath = filepath.Join("blueprints", fmt.Sprintf("%s-api.yaml", selectedStack))
		}
	}

	// Parse blueprint
	fmt.Printf("📋 Loading blueprint: %s\n", blueprintPath)
	parser := blueprint.NewParser()
	bp, err := parser.Parse(blueprintPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to parse blueprint: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Blueprint loaded: %s v%s\n\n", bp.Name, bp.Version)

	// Confirm before writing
	if !yesFlag {
		prompter := config.NewPrompter()
		fmt.Println("This will create the following files:")
		fmt.Println("  - CLAUDE.md")
		fmt.Println("  - .claude/settings.json")
		fmt.Println("  - .claude/skills/*.md")
		fmt.Println("  - .devflow/manifest.json")
		fmt.Println()

		if !prompter.Confirm("Continue?", true) {
			fmt.Println("Cancelled.")
			return
		}
	}

	// Write configuration files
	fmt.Println("\n📝 Generating configuration files...")
	w := writer.NewWriter(cwd)

	if err := w.WriteAll(bp); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to write configuration: %v\n", err)
		os.Exit(1)
	}

	// Success message
	fmt.Println("\n✅ DevFlow initialization complete!")
	fmt.Println("\nGenerated files:")
	fmt.Println("  ✓ CLAUDE.md")
	fmt.Println("  ✓ .claude/settings.json")
	fmt.Printf("  ✓ .claude/skills/ (%d skills)\n", len(bp.Skills))
	fmt.Println("  ✓ .devflow/manifest.json")
	fmt.Println("\nYour AI development environment is now configured!")
	fmt.Println("Start using Claude CLI or your preferred AI tool with enhanced context.")
	fmt.Println("\nNext steps:")
	fmt.Println("  - Review CLAUDE.md to understand the configured context")
	fmt.Println("  - Run your AI tool to see the improvements")
	fmt.Println("  - Use 'devflow update' to check for blueprint updates")
}

func init() {
	// Add flags for init command
	initCmd.Flags().StringP("stack", "s", "", "Specify stack (laravel, node, python, etc.)")
	initCmd.Flags().StringP("blueprint", "b", "", "Use specific blueprint")
	initCmd.Flags().BoolP("yes", "y", false, "Skip interactive prompts and use defaults")
}
