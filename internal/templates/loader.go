package templates

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/devflow/cli/internal/detector"
	"gopkg.in/yaml.v3"
)

// Template represents a modular blueprint template
type Template struct {
	Name        string                 `yaml:"name"`
	Version     string                 `yaml:"version"`
	Description string                 `yaml:"description"`
	Category    string                 `yaml:"category"`
	Framework   string                 `yaml:"framework,omitempty"`

	// Content sections
	Principles           []Principle            `yaml:"principles,omitempty"`
	Conventions          map[string]interface{} `yaml:"conventions,omitempty"`
	CodeStyle            []string               `yaml:"code_style,omitempty"`
	Security             []string               `yaml:"security,omitempty"`
	Performance          []string               `yaml:"performance,omitempty"`
	Examples             map[string]Example     `yaml:"examples,omitempty"`
	Skills               []Skill                `yaml:"skills,omitempty"`
	Commands             []Command              `yaml:"commands,omitempty"`
	MCPServers           map[string]MCPServer   `yaml:"mcp_servers,omitempty"`
	RecommendedPackages  []Package              `yaml:"recommended_packages,omitempty"`
	Testing              interface{}            `yaml:"testing,omitempty"`
	Features             []string               `yaml:"features,omitempty"`
	ProjectStandards     ProjectStandards       `yaml:"project_standards,omitempty"`
}

// ProjectStandards represents project-level standards
type ProjectStandards struct {
	CodeQuality []string `yaml:"code_quality,omitempty"`
	GitWorkflow []string `yaml:"git_workflow,omitempty"`
	Testing     []string `yaml:"testing,omitempty"`
}

// Principle represents a core principle
type Principle struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// Example represents a code example
type Example struct {
	Description string `yaml:"description"`
	Code        string `yaml:"code"`
}

// Skill represents an AI skill
type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Prompt      string `yaml:"prompt"`
}

// Command represents a slash command
type Command struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Template    string `yaml:"template"`
}

// MCPServer represents an MCP server configuration
type MCPServer struct {
	Description string   `yaml:"description"`
	Command     string   `yaml:"command"`
	Args        []string `yaml:"args"`
}

// Package represents a recommended package
type Package struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// Loader loads and assembles modular templates
type Loader struct {
	blueprintDir string
}

// NewLoader creates a new template loader
func NewLoader(blueprintDir string) *Loader {
	return &Loader{
		blueprintDir: blueprintDir,
	}
}

// LoadForEnvironment loads and assembles templates based on detected environment
func (l *Loader) LoadForEnvironment(env *detector.Environment) (*AssembledTemplate, error) {
	assembled := &AssembledTemplate{
		Templates: make(map[string]*Template),
	}

	// Load base Laravel template
	baseTemplate, err := l.loadTemplate("laravel/base.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to load base template: %w", err)
	}
	assembled.Templates["base"] = baseTemplate

	// Load version-specific template
	if env.Laravel != nil {
		versionTemplate, err := l.loadVersionTemplate(env.Laravel.MajorVersion)
		if err == nil {
			assembled.Templates["version"] = versionTemplate
		}
	}

	// Load frontend templates
	if env.Frontend != nil && env.Frontend.Framework != "vanilla" {
		frontendTemplates, err := l.loadFrontendTemplates(env.Frontend)
		if err == nil {
			for key, tmpl := range frontendTemplates {
				assembled.Templates[key] = tmpl
			}
		}
	}

	// Load testing templates
	if env.Testing != nil && env.Testing.Backend != "none" {
		testingTemplate, err := l.loadTestingTemplate(env.Testing.Backend)
		if err == nil {
			assembled.Templates["testing"] = testingTemplate
		}
	}

	return assembled, nil
}

// loadTemplate loads a single template file
func (l *Loader) loadTemplate(relativePath string) (*Template, error) {
	fullPath := filepath.Join(l.blueprintDir, relativePath)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template %s: %w", relativePath, err)
	}

	var template Template
	if err := yaml.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template %s: %w", relativePath, err)
	}

	return &template, nil
}

// loadVersionTemplate loads Laravel version-specific template
func (l *Loader) loadVersionTemplate(majorVersion int) (*Template, error) {
	// Map version to template file
	var templatePath string
	switch majorVersion {
	case 7:
		templatePath = "laravel/versions/v7.yaml"
	case 8:
		templatePath = "laravel/versions/v8.yaml"
	case 9:
		templatePath = "laravel/versions/v9.yaml"
	case 10:
		templatePath = "laravel/versions/v10.yaml"
	case 11, 12:
		templatePath = "laravel/versions/v11.yaml"
	default:
		// For versions older than 7, use v7 as fallback
		// For versions newer than 12, use v11 as fallback
		if majorVersion < 7 {
			templatePath = "laravel/versions/v7.yaml"
		} else {
			templatePath = "laravel/versions/v11.yaml"
		}
	}

	return l.loadTemplate(templatePath)
}

// loadFrontendTemplates loads frontend-specific templates
func (l *Loader) loadFrontendTemplates(frontend *detector.FrontendStack) (map[string]*Template, error) {
	templates := make(map[string]*Template)

	// Load templates for each detected framework
	for _, framework := range frontend.Frameworks {
		var templatePath string

		switch framework {
		case "vue":
			templatePath = "laravel/frontend/vue.yaml"
		case "react":
			templatePath = "laravel/frontend/react.yaml"
		case "inertia":
			templatePath = "laravel/frontend/inertia.yaml"
		case "livewire":
			templatePath = "laravel/frontend/livewire.yaml"
		case "alpine":
			templatePath = "laravel/frontend/alpine.yaml"
		default:
			continue
		}

		if templatePath != "" {
			tmpl, err := l.loadTemplate(templatePath)
			if err == nil {
				templates[framework] = tmpl
			}
		}
	}

	return templates, nil
}

// loadTestingTemplate loads testing framework template
func (l *Loader) loadTestingTemplate(testingFramework string) (*Template, error) {
	var templatePath string

	switch testingFramework {
	case "pest":
		templatePath = "laravel/testing/pest.yaml"
	case "phpunit":
		templatePath = "laravel/testing/phpunit.yaml"
	default:
		return nil, fmt.Errorf("unsupported testing framework: %s", testingFramework)
	}

	return l.loadTemplate(templatePath)
}

// AssembledTemplate contains all loaded templates
type AssembledTemplate struct {
	Templates map[string]*Template
}

// GetAllPrinciples returns all principles from all templates
func (a *AssembledTemplate) GetAllPrinciples() []Principle {
	var principles []Principle
	for _, tmpl := range a.Templates {
		principles = append(principles, tmpl.Principles...)
	}
	return principles
}

// GetAllConventions returns all conventions merged
func (a *AssembledTemplate) GetAllConventions() map[string]interface{} {
	conventions := make(map[string]interface{})
	for _, tmpl := range a.Templates {
		for key, value := range tmpl.Conventions {
			conventions[key] = value
		}
	}
	return conventions
}

// GetAllCodeStyle returns all code style rules
func (a *AssembledTemplate) GetAllCodeStyle() []string {
	var styles []string
	for _, tmpl := range a.Templates {
		styles = append(styles, tmpl.CodeStyle...)
	}
	return styles
}

// GetAllExamples returns all code examples
func (a *AssembledTemplate) GetAllExamples() map[string]Example {
	examples := make(map[string]Example)
	for _, tmpl := range a.Templates {
		for key, example := range tmpl.Examples {
			examples[key] = example
		}
	}
	return examples
}

// GetAllSkills returns all skills merged
func (a *AssembledTemplate) GetAllSkills() []Skill {
	var skills []Skill
	seen := make(map[string]bool)

	for _, tmpl := range a.Templates {
		for _, skill := range tmpl.Skills {
			if !seen[skill.Name] {
				skills = append(skills, skill)
				seen[skill.Name] = true
			}
		}
	}
	return skills
}

// GetAllMCPServers returns all MCP servers merged
func (a *AssembledTemplate) GetAllMCPServers() map[string]MCPServer {
	servers := make(map[string]MCPServer)
	for _, tmpl := range a.Templates {
		for key, server := range tmpl.MCPServers {
			servers[key] = server
		}
	}
	return servers
}

// GetProjectStandards returns merged project standards from all templates
func (a *AssembledTemplate) GetProjectStandards() ProjectStandards {
	var standards ProjectStandards
	for _, tmpl := range a.Templates {
		standards.CodeQuality = append(standards.CodeQuality, tmpl.ProjectStandards.CodeQuality...)
		standards.GitWorkflow = append(standards.GitWorkflow, tmpl.ProjectStandards.GitWorkflow...)
		standards.Testing = append(standards.Testing, tmpl.ProjectStandards.Testing...)
	}
	return standards
}
