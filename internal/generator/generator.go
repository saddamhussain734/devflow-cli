package generator

import (
	"fmt"

	"github.com/devflow/cli/internal/detector"
)

// Generator handles adaptive configuration generation for different AI agents
type Generator struct {
	env        *detector.Environment
	projectDir string
}

// NewGenerator creates a new generator with detected environment
func NewGenerator(env *detector.Environment, projectDir string) *Generator {
	return &Generator{
		env:        env,
		projectDir: projectDir,
	}
}

// GenerateConfig represents a generated configuration file
type GenerateConfig struct {
	Path    string // Relative path from project root
	Content string // File content
}

// AgentType represents the AI agent type
type AgentType string

const (
	AgentClaude AgentType = "claude"
	AgentCursor AgentType = "cursor"
	AgentBoth   AgentType = "both"
)

// Generate creates configuration files for the specified agent(s)
func (g *Generator) Generate(agent AgentType) ([]GenerateConfig, error) {
	var configs []GenerateConfig

	switch agent {
	case AgentClaude:
		claudeConfigs, err := g.generateClaude()
		if err != nil {
			return nil, fmt.Errorf("failed to generate Claude configs: %w", err)
		}
		configs = append(configs, claudeConfigs...)

	case AgentCursor:
		cursorConfigs, err := g.generateCursor()
		if err != nil {
			return nil, fmt.Errorf("failed to generate Cursor configs: %w", err)
		}
		configs = append(configs, cursorConfigs...)

	case AgentBoth:
		claudeConfigs, err := g.generateClaude()
		if err != nil {
			return nil, fmt.Errorf("failed to generate Claude configs: %w", err)
		}
		configs = append(configs, claudeConfigs...)

		cursorConfigs, err := g.generateCursor()
		if err != nil {
			return nil, fmt.Errorf("failed to generate Cursor configs: %w", err)
		}
		configs = append(configs, cursorConfigs...)

	default:
		return nil, fmt.Errorf("unsupported agent type: %s", agent)
	}

	return configs, nil
}

// generateClaude generates Claude CLI configurations
func (g *Generator) generateClaude() ([]GenerateConfig, error) {
	claudeGen, err := NewClaudeGenerator(g.env, g.projectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create Claude generator: %w", err)
	}
	return claudeGen.Generate()
}

// generateCursor generates Cursor configurations
func (g *Generator) generateCursor() ([]GenerateConfig, error) {
	cursorGen, err := NewCursorGenerator(g.env, g.projectDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create Cursor generator: %w", err)
	}
	return cursorGen.Generate()
}
