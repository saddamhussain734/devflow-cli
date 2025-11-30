package detector

import (
	"strings"
)

// AdditionalTools represents additional development tools detected
type AdditionalTools struct {
	CodeStyle      string `json:"code_style"`       // "pint", "php-cs-fixer", "none"
	StaticAnalysis string `json:"static_analysis"`  // "larastan", "phpstan", "psalm", "none"
	AnalysisLevel  string `json:"analysis_level"`   // "5", "max", etc.
	Queue          string `json:"queue"`            // "redis", "database", "sync"
	Cache          string `json:"cache"`            // "redis", "memcached", "file"
}

// detectAdditionalTools detects additional development tools
func (d *Detector) detectAdditionalTools() (*AdditionalTools, error) {
	tools := &AdditionalTools{
		CodeStyle:      "none",
		StaticAnalysis: "none",
		Queue:          "sync",
		Cache:          "file",
	}

	// Detect code style tools
	tools.CodeStyle = d.detectCodeStyle()

	// Detect static analysis tools
	tools.StaticAnalysis, tools.AnalysisLevel = d.detectStaticAnalysis()

	// Detect queue and cache configuration from .env
	envVars, err := d.readEnvFile()
	if err == nil {
		if queueDriver, exists := envVars["QUEUE_CONNECTION"]; exists {
			tools.Queue = queueDriver
		}
		if cacheDriver, exists := envVars["CACHE_DRIVER"]; exists {
			tools.Cache = cacheDriver
		} else if cacheDriver, exists := envVars["CACHE_STORE"]; exists {
			// Laravel 11+ uses CACHE_STORE instead of CACHE_DRIVER
			tools.Cache = cacheDriver
		}
	}

	return tools, nil
}

// detectCodeStyle detects code style fixer (Pint or PHP-CS-Fixer)
func (d *Detector) detectCodeStyle() string {
	// Check for Laravel Pint
	if d.fileExists("vendor/bin/pint") {
		return "pint"
	}

	if d.fileExists("pint.json") {
		return "pint"
	}

	// Check composer.json for Pint
	if d.fileExists("composer.json") {
		var composer ComposerJSON
		if err := d.readJSONFile("composer.json", &composer); err == nil {
			if _, hasPint := composer.Require["laravel/pint"]; hasPint {
				return "pint"
			}
		}
	}

	// Check for PHP-CS-Fixer
	if d.fileExists("vendor/bin/php-cs-fixer") {
		return "php-cs-fixer"
	}

	if d.fileExists(".php-cs-fixer.php") || d.fileExists(".php_cs") {
		return "php-cs-fixer"
	}

	return "none"
}

// detectStaticAnalysis detects static analysis tools and their level
func (d *Detector) detectStaticAnalysis() (string, string) {
	tool := "none"
	level := ""

	// Check for Larastan
	if d.fileExists("vendor/bin/phpstan") {
		// Check if it's Larastan or plain PHPStan
		if d.fileExists("composer.json") {
			var composer ComposerJSON
			if err := d.readJSONFile("composer.json", &composer); err == nil {
				if _, hasLarastan := composer.Require["larastan/larastan"]; hasLarastan {
					tool = "larastan"
				} else if _, hasPHPStan := composer.Require["phpstan/phpstan"]; hasPHPStan {
					tool = "phpstan"
				}
			}
		}

		// Try to detect analysis level from phpstan.neon
		if d.fileExists("phpstan.neon") || d.fileExists("phpstan.neon.dist") {
			level = d.extractPHPStanLevel()
		}
	}

	// Check for Psalm
	if tool == "none" && d.fileExists("vendor/bin/psalm") {
		tool = "psalm"
		if d.fileExists("psalm.xml") || d.fileExists("psalm.xml.dist") {
			level = d.extractPsalmLevel()
		}
	}

	return tool, level
}

// extractPHPStanLevel extracts the level from phpstan.neon
func (d *Detector) extractPHPStanLevel() string {
	configFile := "phpstan.neon"
	if !d.fileExists(configFile) {
		configFile = "phpstan.neon.dist"
	}

	content, err := d.readFile(configFile)
	if err != nil {
		return ""
	}

	// Simple parsing to find "level: X"
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				level := strings.TrimSpace(parts[1])
				return level
			}
		}
	}

	return ""
}

// extractPsalmLevel extracts the error level from psalm.xml
func (d *Detector) extractPsalmLevel() string {
	configFile := "psalm.xml"
	if !d.fileExists(configFile) {
		configFile = "psalm.xml.dist"
	}

	content, err := d.readFile(configFile)
	if err != nil {
		return ""
	}

	// Simple parsing to find errorLevel attribute
	if strings.Contains(content, `errorLevel="`) {
		start := strings.Index(content, `errorLevel="`) + len(`errorLevel="`)
		end := strings.Index(content[start:], `"`)
		if end > 0 {
			return content[start : start+end]
		}
	}

	return ""
}
