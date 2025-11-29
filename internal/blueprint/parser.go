package blueprint

import (
	"fmt"
	"os"

	"github.com/devflow/cli/pkg/types"
	"gopkg.in/yaml.v3"
)

// Parser handles blueprint parsing
type Parser struct{}

// NewParser creates a new blueprint parser
func NewParser() *Parser {
	return &Parser{}
}

// Parse reads and parses a blueprint YAML file
func (p *Parser) Parse(filePath string) (*types.Blueprint, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read blueprint file: %w", err)
	}

	var blueprint types.Blueprint
	if err := yaml.Unmarshal(data, &blueprint); err != nil {
		return nil, fmt.Errorf("failed to parse blueprint YAML: %w", err)
	}

	// Validate blueprint
	if err := p.validate(&blueprint); err != nil {
		return nil, fmt.Errorf("blueprint validation failed: %w", err)
	}

	return &blueprint, nil
}

// validate checks if the blueprint has required fields
func (p *Parser) validate(bp *types.Blueprint) error {
	if bp.Name == "" {
		return fmt.Errorf("blueprint name is required")
	}
	if bp.Version == "" {
		return fmt.Errorf("blueprint version is required")
	}
	if bp.Stack == "" {
		return fmt.Errorf("blueprint stack is required")
	}
	return nil
}

// FromString parses blueprint from YAML string
func (p *Parser) FromString(yamlContent string) (*types.Blueprint, error) {
	var blueprint types.Blueprint
	if err := yaml.Unmarshal([]byte(yamlContent), &blueprint); err != nil {
		return nil, fmt.Errorf("failed to parse blueprint YAML: %w", err)
	}

	if err := p.validate(&blueprint); err != nil {
		return nil, fmt.Errorf("blueprint validation failed: %w", err)
	}

	return &blueprint, nil
}
