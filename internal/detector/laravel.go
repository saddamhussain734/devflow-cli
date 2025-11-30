package detector

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// LaravelEnvironment represents detected Laravel environment
type LaravelEnvironment struct {
	Version      string `json:"version"`       // "10.48.20"
	MajorVersion int    `json:"major_version"` // 10
	MinorVersion int    `json:"minor_version"` // 48
	PatchVersion int    `json:"patch_version"` // 20
	PHPVersion   string `json:"php_version"`   // "8.2.12"
	InstallType  string `json:"install_type"`  // "full" or "api-only"
	HasVolt      bool   `json:"has_volt"`      // Laravel 11+ folder structure
}

// ComposerJSON represents the structure of composer.json
type ComposerJSON struct {
	Require map[string]string `json:"require"`
	Config  map[string]interface{} `json:"config,omitempty"`
}

// detectLaravel detects Laravel version and configuration
func (d *Detector) detectLaravel() (*LaravelEnvironment, error) {
	// Check if composer.json exists
	if !d.fileExists("composer.json") {
		return nil, fmt.Errorf("composer.json not found - not a Laravel project")
	}

	// Read composer.json
	var composer ComposerJSON
	if err := d.readJSONFile("composer.json", &composer); err != nil {
		return nil, fmt.Errorf("failed to parse composer.json: %w", err)
	}

	// Check for laravel/framework
	laravelVersion, exists := composer.Require["laravel/framework"]
	if !exists {
		return nil, fmt.Errorf("laravel/framework not found in composer.json")
	}

	env := &LaravelEnvironment{}

	// Parse version string (handles "^10.0", "~10.0", "10.*", "10.48.20", etc.)
	version, err := d.parseLaravelVersion(laravelVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Laravel version: %w", err)
	}
	env.Version = version
	env.MajorVersion, env.MinorVersion, env.PatchVersion = d.splitVersion(version)

	// Detect PHP version
	if phpVersion, exists := composer.Require["php"]; exists {
		env.PHPVersion = d.cleanVersionString(phpVersion)
	}

	// Detect install type (full-stack vs API-only)
	env.InstallType = d.detectInstallType()

	// Detect Laravel 11+ Volt structure
	env.HasVolt = d.fileExists("resources/views/livewire") || d.fileExists("app/Livewire")

	return env, nil
}

// parseLaravelVersion extracts actual version from composer version constraint
func (d *Detector) parseLaravelVersion(versionConstraint string) (string, error) {
	// Try to read from composer.lock for exact version
	if d.fileExists("composer.lock") {
		lockVersion, err := d.getVersionFromComposerLock()
		if err == nil && lockVersion != "" {
			return lockVersion, nil
		}
	}

	// Fallback: parse constraint to get major version
	// Handles: ^10.0, ~10.0, 10.*, 10.x, >=10.0, etc.
	versionConstraint = strings.TrimSpace(versionConstraint)

	// Remove constraint operators
	re := regexp.MustCompile(`[\^~>=<*x]`)
	cleaned := re.ReplaceAllString(versionConstraint, "")
	cleaned = strings.TrimSpace(cleaned)
	cleaned = strings.Trim(cleaned, ".")

	// If we have a partial version like "10", expand to "10.0.0"
	parts := strings.Split(cleaned, ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}

	return strings.Join(parts, "."), nil
}

// getVersionFromComposerLock reads exact version from composer.lock
func (d *Detector) getVersionFromComposerLock() (string, error) {
	var lock struct {
		Packages []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"packages"`
	}

	if err := d.readJSONFile("composer.lock", &lock); err != nil {
		return "", err
	}

	for _, pkg := range lock.Packages {
		if pkg.Name == "laravel/framework" {
			// Remove 'v' prefix if present (e.g., "v10.48.20" -> "10.48.20")
			version := strings.TrimPrefix(pkg.Version, "v")
			return version, nil
		}
	}

	return "", fmt.Errorf("laravel/framework not found in composer.lock")
}

// splitVersion splits "10.48.20" into (10, 48, 20)
func (d *Detector) splitVersion(version string) (int, int, int) {
	parts := strings.Split(version, ".")

	major, _ := strconv.Atoi(parts[0])
	minor := 0
	patch := 0

	if len(parts) > 1 {
		minor, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		patch, _ = strconv.Atoi(parts[2])
	}

	return major, minor, patch
}

// cleanVersionString removes version constraint operators
func (d *Detector) cleanVersionString(version string) string {
	version = strings.TrimSpace(version)
	re := regexp.MustCompile(`[\^~>=<]`)
	return strings.TrimSpace(re.ReplaceAllString(version, ""))
}

// detectInstallType determines if it's a full-stack or API-only Laravel install
func (d *Detector) detectInstallType() string {
	// Check for indicators of full-stack Laravel
	hasViews := d.fileExists("resources/views")
	hasWelcomeBlade := d.fileExists("resources/views/welcome.blade.php")
	hasPublicCSS := d.fileExists("public/css") || d.fileExists("public/build")

	// Check for API-only indicators
	hasAPIRoutes := d.fileExists("routes/api.php")
	hasWebRoutes := d.fileExists("routes/web.php")

	// If has views or public assets, it's likely full-stack
	if hasViews && (hasWelcomeBlade || hasPublicCSS) {
		return "full"
	}

	// If only API routes and no views, it's API-only
	if hasAPIRoutes && !hasWebRoutes {
		return "api-only"
	}

	// Default to full if has web routes
	if hasWebRoutes {
		return "full"
	}

	return "api-only"
}
