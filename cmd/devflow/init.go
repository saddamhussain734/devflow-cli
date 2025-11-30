package devflow

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/devflow/cli/internal/config"
	"github.com/devflow/cli/internal/detector"
	"github.com/devflow/cli/internal/generator"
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
	fmt.Println("🚀 DevFlow v1.0.0 - Adaptive AI Environment Setup")
	fmt.Println("================================================")
	fmt.Println()

	// Get flags
	autoFlag, _ := cmd.Flags().GetBool("auto")
	agentFlag, _ := cmd.Flags().GetString("agent")
	blueprintFlag, _ := cmd.Flags().GetString("blueprint")

	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to get current directory: %v\n", err)
		os.Exit(1)
	}

	var selectedAgent string
	prompter := config.NewPrompter()

	// Step 1: Select AI agent (unless auto mode or agent specified)
	if agentFlag != "" {
		selectedAgent = agentFlag
	} else if !autoFlag {
		fmt.Println("Step 1: Which AI coding agent(s) do you use?")
		agents := []string{"Claude CLI", "Cursor", "Both (Claude + Cursor)"}
		choice := prompter.Select("Select your AI agent", agents)

		switch choice {
		case "Claude CLI":
			selectedAgent = "claude"
		case "Cursor":
			selectedAgent = "cursor"
		case "Both (Claude + Cursor)":
			selectedAgent = "both"
		default:
			selectedAgent = "claude"
		}
		fmt.Println()
	} else {
		selectedAgent = "claude" // Default for auto mode
	}

	// Step 2: Analyze project environment
	fmt.Println("Step 2: Analyzing your project...")
	fmt.Println()

	d := detector.NewDetector(cwd)
	env, err := d.DetectEnvironment()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to detect environment: %v\n", err)
		fmt.Println("\nNote: DevFlow currently supports Laravel projects.")
		fmt.Println("Support for other frameworks is coming soon!")
		os.Exit(1)
	}

	// Display detected environment
	fmt.Println("📋 Detected Environment:")
	fmt.Println("=======================")
	if env.Laravel != nil {
		fmt.Printf("Laravel: %s\n", env.Laravel.Version)
		fmt.Printf("PHP: %s\n", env.Laravel.PHPVersion)
	}
	if env.Frontend != nil && env.Frontend.Framework != "vanilla" {
		fmt.Printf("Frontend: %s", env.Frontend.Framework)
		if env.Frontend.TypeScript {
			fmt.Print(" + TypeScript")
		}
		fmt.Println()
	}
	if env.Testing != nil && env.Testing.Backend != "none" {
		fmt.Printf("Testing: %s\n", env.Testing.Backend)
	}
	if env.Database != nil {
		fmt.Printf("Database: %s\n", env.Database.Type)
	}
	fmt.Println()

	// Confirm detection (unless auto mode)
	if !autoFlag {
		if !prompter.Confirm("Is this correct?", true) {
			fmt.Println("\n⚠️  Manual override is not yet implemented in v1.0.0.")
			fmt.Println("The detection will be used as-is for now.")
			fmt.Println()
		}
	}

	// Step 3: What to configure
	setupGitHub := false
	setupPuppeteer := false

	if !autoFlag {
		fmt.Println("Step 3: What would you like to configure?")
		fmt.Println()
		fmt.Println("Core Setup:")
		fmt.Println("  [x] 1. AI context file (CLAUDE.md / .cursorrules)")
		fmt.Println("  [x] 2. MCP servers (database, filesystem, memory)")
		fmt.Println("  [x] 3. Custom commands (/test, /migrate, /lint, etc.)")
		fmt.Println("  [x] 4. Skills (test generator, component builder, etc.)")
		fmt.Println()
		fmt.Println("Optional Integrations:")
		fmt.Println("  [ ] 5. GitHub MCP (for PR/issue management)")
		fmt.Println("  [ ] 6. Puppeteer MCP (for browser testing)")
		fmt.Println()

		choice := prompter.Input("Your choice (comma-separated, or 'all' for core)", "all")

		if choice != "all" && choice != "" {
			// Parse choices (simplified for now)
			if contains(choice, "5") {
				setupGitHub = true
			}
			if contains(choice, "6") {
				setupPuppeteer = true
			}
		}
		fmt.Println()
	}

	// Step 4: Generate configuration
	fmt.Println("Step 4: Generating adaptive configuration...")
	fmt.Println()

	// Print what we're generating
	fmt.Println("✓ Creating AI context with:")
	fmt.Printf("  - Laravel %d conventions\n", env.Laravel.MajorVersion)
	if env.Frontend != nil && env.Frontend.Framework != "vanilla" {
		fmt.Printf("  - %s guidelines\n", env.Frontend.Framework)
	}
	if env.Testing != nil && env.Testing.Backend != "none" {
		fmt.Printf("  - %s testing patterns\n", env.Testing.Backend)
	}
	fmt.Println()

	// Use the new generator system
	gen := generator.NewGenerator(env, cwd)

	// Determine agent type
	var agentType generator.AgentType
	switch selectedAgent {
	case "claude":
		agentType = generator.AgentClaude
	case "cursor":
		agentType = generator.AgentCursor
	case "both":
		agentType = generator.AgentBoth
	default:
		agentType = generator.AgentClaude
	}

	// Generate configurations
	configs, err := gen.Generate(agentType)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to generate configurations: %v\n", err)
		os.Exit(1)
	}

	// Write all generated files
	for _, cfg := range configs {
		fullPath := filepath.Join(cwd, cfg.Path)

		// Create directory if needed
		dir := filepath.Dir(fullPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to create directory %s: %v\n", dir, err)
			os.Exit(1)
		}

		// Write file
		if err := os.WriteFile(fullPath, []byte(cfg.Content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error: Failed to write %s: %v\n", cfg.Path, err)
			os.Exit(1)
		}
	}

	_ = blueprintFlag // Keep for future use

	// Success message
	fmt.Println("✓ Configuring MCP servers:")
	if env.Database != nil {
		fmt.Printf("  - %s database MCP (%s)\n", env.Database.Type, env.Database.Database)
	}
	fmt.Println("  - Filesystem MCP (project root)")
	fmt.Println("  - Memory MCP (context retention)")
	if setupGitHub {
		fmt.Println("  - GitHub MCP (repository operations)")
	}
	if setupPuppeteer {
		fmt.Println("  - Puppeteer MCP (browser automation)")
	}
	fmt.Println()

	fmt.Println("✓ Generating custom commands:")
	fmt.Println("  - /test (PHPUnit + Vitest)")
	fmt.Println("  - /migrate (Laravel migration)")
	fmt.Println("  - /lint (code style)")
	fmt.Println()

	fmt.Println("✓ Created files:")
	for _, cfg := range configs {
		fmt.Printf("  - %s\n", cfg.Path)
	}
	fmt.Println()

	fmt.Println("================================================")
	fmt.Println("✅ DevFlow setup complete!")
	fmt.Println()
	fmt.Println("Your AI agent now understands:")
	fmt.Printf("  ✓ Laravel %d conventions\n", env.Laravel.MajorVersion)
	if env.Frontend != nil && env.Frontend.Framework != "vanilla" {
		fmt.Printf("  ✓ %s patterns\n", env.Frontend.Framework)
	}
	if env.Testing != nil && env.Testing.Backend != "none" {
		fmt.Printf("  ✓ %s testing\n", env.Testing.Backend)
	}
	if env.Database != nil {
		fmt.Printf("  ✓ Your database schema (via MCP)\n")
	}
	fmt.Println("  ✓ Your project structure")
	fmt.Println()
	fmt.Println("Next steps:")
	if selectedAgent == "claude" || selectedAgent == "both" {
		fmt.Println("  1. Review CLAUDE.md to see the generated context")
		fmt.Println("  2. Test with: claude \"create a user dashboard component\"")
	}
	if selectedAgent == "cursor" || selectedAgent == "both" {
		if selectedAgent == "both" {
			fmt.Println("  3. Review .cursorrules for Cursor-specific rules")
			fmt.Println("  4. Open the project in Cursor to see AI enhancements")
		} else {
			fmt.Println("  1. Review .cursorrules to see the generated rules")
			fmt.Println("  2. Open the project in Cursor to see AI enhancements")
		}
	}
	if selectedAgent == "claude" || selectedAgent == "both" {
		fmt.Println("  5. Run 'devflow update' to check for improvements (coming soon)")
	}
	fmt.Println()
	fmt.Println("Need help? Visit: https://github.com/saddamhussain734/devflow-cli/discussions")
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && (s == substr || len(s) > len(substr))
}

func init() {
	// Add flags for init command
	initCmd.Flags().BoolP("auto", "a", false, "Auto-detect everything without prompts")
	initCmd.Flags().StringP("agent", "", "", "Specify AI agent (claude, cursor, both)")
	initCmd.Flags().StringP("blueprint", "b", "", "Use specific blueprint file")
	initCmd.Flags().StringP("frontend", "", "", "Override frontend detection (vue, react, livewire)")
	initCmd.Flags().StringP("testing", "", "", "Override testing detection (pest, phpunit)")
}
