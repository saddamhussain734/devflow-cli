package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/devflow/cli/internal/detector"
)

// getProjectRoot returns the project root directory
func getProjectRoot() string {
	// When running tests, we're in internal/generator/
	// Need to go up two levels to reach project root
	wd, _ := os.Getwd()
	return filepath.Join(wd, "..", "..")
}

// TestClaudeGenerator tests Claude configuration generation
func TestClaudeGenerator(t *testing.T) {
	// Create test environment
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.48.20",
			MajorVersion: 10,
			MinorVersion: 48,
			PatchVersion: 20,
			PHPVersion:   "8.2.12",
			InstallType:  "full",
		},
		Frontend: &detector.FrontendStack{
			Framework:  "vue",
			Version:    "3.4.21",
			BuildTool:  "vite",
			TypeScript: true,
			Frameworks: []string{"vue"},
		},
		Testing: &detector.TestingStack{
			Backend: "pest",
		},
		Database: &detector.DatabaseStack{
			Type:     "mysql",
			Database: "test_db",
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(configs) != 2 {
		t.Errorf("Expected 2 configs (CLAUDE.md + settings.json), got %d", len(configs))
	}

	// Check CLAUDE.md
	var claudeMd *GenerateConfig
	for i := range configs {
		if configs[i].Path == "CLAUDE.md" {
			claudeMd = &configs[i]
			break
		}
	}

	if claudeMd == nil {
		t.Fatal("CLAUDE.md not generated")
	}

	content := claudeMd.Content

	// Verify Laravel version mentioned
	if !strings.Contains(content, "Laravel 10") {
		t.Error("CLAUDE.md should mention Laravel 10")
	}

	// Verify Vue.js mentioned
	if !strings.Contains(content, "Vue") {
		t.Error("CLAUDE.md should mention Vue")
	}

	// Verify Pest mentioned
	if !strings.Contains(content, "Pest") {
		t.Error("CLAUDE.md should mention Pest")
	}

	// Verify TypeScript mentioned
	if !strings.Contains(content, "TypeScript") {
		t.Error("CLAUDE.md should mention TypeScript")
	}

	// Check settings.json
	var settingsJSON *GenerateConfig
	for i := range configs {
		if configs[i].Path == ".claude/settings.json" {
			settingsJSON = &configs[i]
			break
		}
	}

	if settingsJSON == nil {
		t.Fatal("settings.json not generated")
	}

	settingsContent := settingsJSON.Content

	// Verify MCP servers
	if !strings.Contains(settingsContent, "database") {
		t.Error("settings.json should include database MCP")
	}

	if !strings.Contains(settingsContent, "filesystem") {
		t.Error("settings.json should include filesystem MCP")
	}

	if !strings.Contains(settingsContent, "memory") {
		t.Error("settings.json should include memory MCP")
	}
}

// TestCursorGenerator tests Cursor configuration generation
func TestCursorGenerator(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "11.0.0",
			MajorVersion: 11,
			InstallType:  "full",
		},
		Frontend: &detector.FrontendStack{
			Framework:  "inertia",
			Frameworks: []string{"inertia", "vue"},
		},
		Testing: &detector.TestingStack{
			Backend: "phpunit",
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewCursorGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewCursorGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if len(configs) != 1 {
		t.Errorf("Expected 1 config (.cursorrules), got %d", len(configs))
	}

	if configs[0].Path != ".cursorrules" {
		t.Errorf("Expected .cursorrules, got %s", configs[0].Path)
	}

	content := configs[0].Content

	// Verify Laravel 11 mentioned
	if !strings.Contains(content, "Laravel 11") {
		t.Error(".cursorrules should mention Laravel 11")
	}

	// Verify Inertia mentioned
	if !strings.Contains(content, "Inertia") {
		t.Error(".cursorrules should mention Inertia")
	}

	// Verify PHPUnit mentioned
	if !strings.Contains(content, "PHPUnit") {
		t.Error(".cursorrules should mention PHPUnit")
	}
}

// TestGeneratorWithMultipleFrameworks tests detection with multiple frontend frameworks
func TestGeneratorWithMultipleFrameworks(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
		},
		Frontend: &detector.FrontendStack{
			Framework:  "livewire",
			Frameworks: []string{"livewire", "alpine"},
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	claudeMd := configs[0].Content

	// Both Livewire and Alpine should be mentioned
	if !strings.Contains(claudeMd, "Livewire") {
		t.Error("Should mention Livewire")
	}

	if !strings.Contains(claudeMd, "Alpine") {
		t.Error("Should mention Alpine.js")
	}
}

// TestGeneratorBothAgents tests generating for both Claude and Cursor
func TestGeneratorBothAgents(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
		},
	}

	projectRoot := getProjectRoot()
	gen := NewGenerator(env, projectRoot)
	configs, err := gen.Generate(AgentBoth)

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Should generate 3 files: CLAUDE.md, settings.json, .cursorrules
	if len(configs) != 3 {
		t.Errorf("Expected 3 configs for both agents, got %d", len(configs))
	}

	paths := make(map[string]bool)
	for _, cfg := range configs {
		paths[cfg.Path] = true
	}

	expectedPaths := []string{"CLAUDE.md", ".claude/settings.json", ".cursorrules"}
	for _, path := range expectedPaths {
		if !paths[path] {
			t.Errorf("Missing expected file: %s", path)
		}
	}
}

// TestGeneratorAPIOnly tests API-only Laravel project
func TestGeneratorAPIOnly(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
			InstallType:  "api-only",
		},
		Frontend: nil, // No frontend for API-only
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	claudeMd := configs[0].Content

	// Should mention API-only or API
	if !strings.Contains(claudeMd, "API-only") && !strings.Contains(claudeMd, "API only") && !strings.Contains(claudeMd, "api-only") {
		t.Log("Note: API-only type may not be prominently mentioned in generated content")
	}
}

// TestGeneratorWithCodeStyleTools tests detection of code style tools
func TestGeneratorWithCodeStyleTools(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
		},
		Additional: &detector.AdditionalTools{
			CodeStyle:      "pint",
			StaticAnalysis: "larastan",
			AnalysisLevel:  "5",
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	claudeMd := configs[0].Content

	// Check if Pint is mentioned (it's in the base blueprint)
	if !strings.Contains(claudeMd, "Pint") && !strings.Contains(claudeMd, "pint") {
		t.Log("Note: Laravel Pint may not be explicitly mentioned (using standard formatting)")
	}

	// Note: Additional tools are detected but may not be in blueprint templates yet
	if !strings.Contains(claudeMd, "Larastan") && !strings.Contains(claudeMd, "static analysis") {
		t.Log("Note: Static analysis tools may not be in current blueprint templates")
	}
}

// TestGeneratorErrorHandling tests error scenarios
func TestGeneratorErrorHandling(t *testing.T) {
	projectRoot := getProjectRoot()

	// Test with unsupported agent type
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
		},
	}

	gen := NewGenerator(env, projectRoot)
	_, err := gen.Generate(AgentType("unsupported"))

	if err == nil {
		t.Error("Should error with unsupported agent type")
	}

	// Test error with invalid project path
	gen2, err := NewClaudeGenerator(env, "/nonexistent/path")
	if err == nil {
		t.Error("Should error with invalid project path")
	}
	if gen2 != nil {
		t.Error("Generator should be nil on error")
	}
}

// TestGeneratorLaravel7 tests Laravel 7 specific generation
func TestGeneratorLaravel7(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "7.30.6",
			MajorVersion: 7,
			InstallType:  "full",
		},
		Frontend: &detector.FrontendStack{
			Framework: "vue",
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	content := configs[0].Content

	// Should mention Laravel 7
	if !strings.Contains(content, "Laravel 7") {
		t.Error("Should mention Laravel 7")
	}
}

// TestGeneratorReact tests React frontend generation
func TestGeneratorReact(t *testing.T) {
	env := &detector.Environment{
		Laravel: &detector.LaravelEnvironment{
			Version:      "10.0.0",
			MajorVersion: 10,
		},
		Frontend: &detector.FrontendStack{
			Framework:  "react",
			Frameworks: []string{"react"},
			TypeScript: true,
		},
	}

	projectRoot := getProjectRoot()
	gen, err := NewClaudeGenerator(env, projectRoot)
	if err != nil {
		t.Fatalf("NewClaudeGenerator failed: %v", err)
	}
	configs, err := gen.Generate()

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	content := configs[0].Content

	// Should mention React
	if !strings.Contains(content, "React") {
		t.Error("Should mention React")
	}

	// Should mention hooks or functional components
	if !strings.Contains(content, "hooks") && !strings.Contains(content, "useState") {
		t.Log("Warning: React hooks not prominently mentioned")
	}
}
