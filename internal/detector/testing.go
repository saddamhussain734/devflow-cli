package detector

import (
	"path/filepath"
)

// TestingStack represents detected testing frameworks
type TestingStack struct {
	Backend  string `json:"backend"`  // "pest", "phpunit", "none"
	Frontend string `json:"frontend"` // "vitest", "jest", "none"
	E2E      string `json:"e2e"`      // "dusk", "playwright", "cypress", "none"
}

// detectTesting detects testing frameworks for backend, frontend, and E2E
func (d *Detector) detectTesting() (*TestingStack, error) {
	stack := &TestingStack{
		Backend:  "none",
		Frontend: "none",
		E2E:      "none",
	}

	// Detect backend testing framework
	stack.Backend = d.detectBackendTesting()

	// Detect frontend testing framework
	stack.Frontend = d.detectFrontendTesting()

	// Detect E2E testing framework
	stack.E2E = d.detectE2ETesting()

	return stack, nil
}

// detectBackendTesting detects PHP testing framework (Pest or PHPUnit)
func (d *Detector) detectBackendTesting() string {
	// Check for Pest
	if d.fileExists("vendor/bin/pest") {
		return "pest"
	}

	// Check composer.json for Pest
	if d.fileExists("composer.json") {
		var composer ComposerJSON
		if err := d.readJSONFile("composer.json", &composer); err == nil {
			if _, hasPest := composer.Require["pestphp/pest"]; hasPest {
				return "pest"
			}
		}
	}

	// Check for PHPUnit
	if d.fileExists("vendor/bin/phpunit") {
		return "phpunit"
	}

	// Check for phpunit.xml
	if d.fileExists("phpunit.xml") || d.fileExists("phpunit.xml.dist") {
		return "phpunit"
	}

	// Check composer.json for PHPUnit
	if d.fileExists("composer.json") {
		var composer ComposerJSON
		if err := d.readJSONFile("composer.json", &composer); err == nil {
			if _, hasPHPUnit := composer.Require["phpunit/phpunit"]; hasPHPUnit {
				return "phpunit"
			}
		}
	}

	return "none"
}

// detectFrontendTesting detects frontend testing framework
func (d *Detector) detectFrontendTesting() string {
	if !d.fileExists("package.json") {
		return "none"
	}

	// Read package.json
	var pkg PackageJSON
	if err := d.readJSONFile("package.json", &pkg); err != nil {
		return "none"
	}

	// Combine dependencies and devDependencies
	allDeps := make(map[string]string)
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}

	// Check for Vitest (modern, fast)
	if _, hasVitest := allDeps["vitest"]; hasVitest {
		return "vitest"
	}

	// Check for Jest
	if _, hasJest := allDeps["jest"]; hasJest {
		return "jest"
	}

	// Check for config files
	if d.fileExists("vitest.config.js") || d.fileExists("vitest.config.ts") {
		return "vitest"
	}

	if d.fileExists("jest.config.js") || d.fileExists("jest.config.ts") {
		return "jest"
	}

	return "none"
}

// detectE2ETesting detects end-to-end testing framework
func (d *Detector) detectE2ETesting() string {
	// Check for Laravel Dusk (PHP-based E2E)
	if d.fileExists("composer.json") {
		var composer ComposerJSON
		if err := d.readJSONFile("composer.json", &composer); err == nil {
			if _, hasDusk := composer.Require["laravel/dusk"]; hasDusk {
				return "dusk"
			}
		}
	}

	if d.fileExists("tests/Browser") {
		return "dusk"
	}

	// Check for JavaScript E2E frameworks
	if !d.fileExists("package.json") {
		return "none"
	}

	var pkg PackageJSON
	if err := d.readJSONFile("package.json", &pkg); err != nil {
		return "none"
	}

	// Combine dependencies
	allDeps := make(map[string]string)
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}

	// Check for Playwright
	if _, hasPlaywright := allDeps["@playwright/test"]; hasPlaywright {
		return "playwright"
	}
	if _, hasPlaywright := allDeps["playwright"]; hasPlaywright {
		return "playwright"
	}

	// Check for Cypress
	if _, hasCypress := allDeps["cypress"]; hasCypress {
		return "cypress"
	}

	// Check for config files
	if d.fileExists("playwright.config.js") || d.fileExists("playwright.config.ts") {
		return "playwright"
	}

	if d.fileExists("cypress.config.js") || d.fileExists("cypress.config.ts") {
		return "cypress"
	}

	if d.fileExists(filepath.Join("tests", "e2e")) {
		// Generic E2E directory exists, but can't determine framework
		return "unknown"
	}

	return "none"
}
