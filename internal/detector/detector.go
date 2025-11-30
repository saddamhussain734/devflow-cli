package detector

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Environment represents the complete detected project environment
type Environment struct {
	Laravel    *LaravelEnvironment `json:"laravel,omitempty"`
	Frontend   *FrontendStack      `json:"frontend,omitempty"`
	Styling    *StylingStack       `json:"styling,omitempty"`
	Testing    *TestingStack       `json:"testing,omitempty"`
	Database   *DatabaseStack      `json:"database,omitempty"`
	Additional *AdditionalTools    `json:"additional,omitempty"`
}

// Detector orchestrates environment detection
type Detector struct {
	projectPath string
}

// NewDetector creates a new detector for the given project path
func NewDetector(projectPath string) *Detector {
	return &Detector{
		projectPath: projectPath,
	}
}

// DetectEnvironment performs complete environment detection
func (d *Detector) DetectEnvironment() (*Environment, error) {
	env := &Environment{}

	// Detect Laravel environment
	laravel, err := d.detectLaravel()
	if err != nil {
		return nil, fmt.Errorf("laravel detection failed: %w", err)
	}
	env.Laravel = laravel

	// Detect frontend stack (only if Laravel is detected)
	if laravel != nil {
		frontend, err := d.detectFrontend()
		if err == nil {
			env.Frontend = frontend
		}

		// Detect styling
		styling, err := d.detectStyling()
		if err == nil {
			env.Styling = styling
		}

		// Detect testing
		testing, err := d.detectTesting()
		if err == nil {
			env.Testing = testing
		}

		// Detect database
		database, err := d.detectDatabase()
		if err == nil {
			env.Database = database
		}

		// Detect additional tools
		additional, err := d.detectAdditionalTools()
		if err == nil {
			env.Additional = additional
		}
	}

	return env, nil
}

// fileExists checks if a file exists in the project
func (d *Detector) fileExists(relativePath string) bool {
	fullPath := filepath.Join(d.projectPath, relativePath)
	_, err := os.Stat(fullPath)
	return err == nil
}

// readJSONFile reads and parses a JSON file
func (d *Detector) readJSONFile(relativePath string, v interface{}) error {
	fullPath := filepath.Join(d.projectPath, relativePath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// readFile reads a file's contents
func (d *Detector) readFile(relativePath string) (string, error) {
	fullPath := filepath.Join(d.projectPath, relativePath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
