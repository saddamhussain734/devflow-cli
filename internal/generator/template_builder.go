package generator

import (
	"fmt"
	"strings"

	"github.com/devflow/cli/internal/detector"
	"github.com/devflow/cli/internal/templates"
)

// TemplateBuilder builds content from assembled templates
type TemplateBuilder struct {
	env       *detector.Environment
	templates *templates.AssembledTemplate
}

// NewTemplateBuilder creates a new template builder
func NewTemplateBuilder(env *detector.Environment, assembled *templates.AssembledTemplate) *TemplateBuilder {
	return &TemplateBuilder{
		env:       env,
		templates: assembled,
	}
}

// BuildEnvironmentSection builds the environment section from templates
func (tb *TemplateBuilder) BuildEnvironmentSection() string {
	var sb strings.Builder

	sb.WriteString("## Environment\n\n")

	// Backend from detection
	if tb.env.Laravel != nil {
		sb.WriteString(fmt.Sprintf("- **Backend**: Laravel %s", tb.env.Laravel.Version))
		if tb.env.Laravel.PHPVersion != "" {
			sb.WriteString(fmt.Sprintf(" (PHP %s)", tb.env.Laravel.PHPVersion))
		}
		sb.WriteString("\n")

		installType := "Full-stack application"
		if tb.env.Laravel.InstallType == "api-only" {
			installType = "API-only application"
		}
		sb.WriteString(fmt.Sprintf("- **Type**: %s\n", installType))
	}

	// Frontend from detection
	if tb.env.Frontend != nil && tb.env.Frontend.Framework != "vanilla" {
		frontendDisplay := tb.getFrontendDisplay()
		sb.WriteString(fmt.Sprintf("- **Frontend**: %s\n", frontendDisplay))

		if tb.env.Frontend.BuildTool != "none" {
			sb.WriteString(fmt.Sprintf("- **Build Tool**: %s\n", strings.Title(tb.env.Frontend.BuildTool)))
		}

		if tb.env.Frontend.TypeScript {
			sb.WriteString("- **TypeScript**: Yes\n")
		}
	}

	// Testing from detection
	if tb.env.Testing != nil && tb.env.Testing.Backend != "none" {
		testName := strings.Title(tb.env.Testing.Backend)
		if tb.env.Testing.Backend == "phpunit" {
			testName = "PHPUnit"
		}
		sb.WriteString(fmt.Sprintf("- **Testing (Backend)**: %s\n", testName))
	}

	// Database from detection
	if tb.env.Database != nil {
		dbType := strings.ToUpper(tb.env.Database.Type)
		if tb.env.Database.Type == "mysql" {
			dbType = "MySQL"
		} else if tb.env.Database.Type == "postgresql" {
			dbType = "PostgreSQL"
		}
		sb.WriteString(fmt.Sprintf("- **Database**: %s", dbType))
		if tb.env.Database.Database != "" {
			sb.WriteString(fmt.Sprintf(" (%s)", tb.env.Database.Database))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	return sb.String()
}

// BuildConventionsSection builds conventions from templates
func (tb *TemplateBuilder) BuildConventionsSection() string {
	if tb.templates == nil {
		return ""
	}

	var sb strings.Builder

	conventions := tb.templates.GetAllConventions()
	if len(conventions) == 0 {
		return ""
	}

	sb.WriteString(fmt.Sprintf("## Backend Conventions (Laravel %d)\n\n", tb.env.Laravel.MajorVersion))

	// Controllers
	if controllers, ok := conventions["controllers"].([]interface{}); ok {
		sb.WriteString("### Controllers\n")
		for _, item := range controllers {
			if str, ok := item.(string); ok {
				sb.WriteString(fmt.Sprintf("- %s\n", str))
			}
		}
		sb.WriteString("\n")
	}

	// Models
	if models, ok := conventions["models"].([]interface{}); ok {
		sb.WriteString("### Models\n")
		for _, item := range models {
			if str, ok := item.(string); ok {
				sb.WriteString(fmt.Sprintf("- %s\n", str))
			}
		}
		sb.WriteString("\n")
	}

	// Validation
	if validation, ok := conventions["validation"].([]interface{}); ok {
		sb.WriteString("### Validation\n")
		for _, item := range validation {
			if str, ok := item.(string); ok {
				sb.WriteString(fmt.Sprintf("- %s\n", str))
			}
		}
		sb.WriteString("\n")
	}

	// Database
	if database, ok := conventions["database"].([]interface{}); ok {
		sb.WriteString("### Database\n")
		for _, item := range database {
			if str, ok := item.(string); ok {
				sb.WriteString(fmt.Sprintf("- %s\n", str))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

// BuildCodeStyleSection builds code style from templates
func (tb *TemplateBuilder) BuildCodeStyleSection() string {
	if tb.templates == nil {
		return ""
	}

	codeStyles := tb.templates.GetAllCodeStyle()
	if len(codeStyles) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("### Code Style\n")

	for _, style := range codeStyles {
		sb.WriteString(fmt.Sprintf("- %s\n", style))
	}

	// Add tool-specific from detection
	if tb.env.Additional != nil && tb.env.Additional.CodeStyle == "pint" {
		sb.WriteString("- Run `./vendor/bin/pint` before committing\n")
	}

	sb.WriteString("\n")
	return sb.String()
}

// BuildExamplesSection builds code examples from templates
func (tb *TemplateBuilder) BuildExamplesSection(exampleKey string) string {
	if tb.templates == nil {
		return ""
	}

	examples := tb.templates.GetAllExamples()
	if example, ok := examples[exampleKey]; ok {
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("### %s\n\n", example.Description))
		sb.WriteString("```")

		// Detect language from code
		if strings.Contains(example.Code, "<?php") {
			sb.WriteString("php")
		} else if strings.Contains(example.Code, "interface") || strings.Contains(example.Code, "<script") {
			sb.WriteString("vue")
		}

		sb.WriteString("\n")
		sb.WriteString(example.Code)
		sb.WriteString("\n```\n\n")
		return sb.String()
	}

	return ""
}

// getFrontendDisplay formats frontend framework names
func (tb *TemplateBuilder) getFrontendDisplay() string {
	if tb.env.Frontend == nil {
		return ""
	}

	var parts []string
	for _, fw := range tb.env.Frontend.Frameworks {
		switch fw {
		case "inertia":
			parts = append(parts, "Inertia.js")
		case "vue":
			version := ""
			if tb.env.Frontend.Version != "" {
				version = " " + tb.env.Frontend.Version
			}
			parts = append(parts, "Vue.js"+version)
		case "react":
			parts = append(parts, "React")
		case "livewire":
			parts = append(parts, "Livewire")
		case "alpine":
			parts = append(parts, "Alpine.js")
		}
	}

	if len(parts) == 0 {
		return strings.Title(tb.env.Frontend.Framework)
	}

	return strings.Join(parts, " + ")
}
