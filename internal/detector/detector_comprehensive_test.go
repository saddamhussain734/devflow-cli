package detector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestDetectLaravelAllVersions tests detection of all supported Laravel versions
func TestDetectLaravelAllVersions(t *testing.T) {
	versions := []struct {
		version string
		major   int
	}{
		{"7.30.6", 7},
		{"8.83.27", 8},
		{"9.52.16", 9},
		{"10.48.20", 10},
		{"11.0.0", 11},
		{"12.0.0", 12},
	}

	for _, v := range versions {
		t.Run("Laravel "+v.version, func(t *testing.T) {
			tmpDir := createTestLaravelProject(t, v.version, "8.1")
			defer os.RemoveAll(tmpDir)

			detector := NewDetector(tmpDir)
			env, err := detector.detectLaravel()

			if err != nil {
				t.Fatalf("Failed to detect Laravel %s: %v", v.version, err)
			}

			if env.MajorVersion != v.major {
				t.Errorf("Expected major version %d, got %d", v.major, env.MajorVersion)
			}
		})
	}
}

// TestDetectAPIOnly tests API-only Laravel project detection
func TestDetectAPIOnly(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create composer files
	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/framework": "^10.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	lock := map[string]interface{}{
		"packages": []map[string]interface{}{
			{"name": "laravel/framework", "version": "v10.0.0"},
		},
	}
	lockJSON, _ := json.MarshalIndent(lock, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.lock"), lockJSON, 0644)

	// Do NOT create resources/views (API-only)

	detector := NewDetector(tmpDir)
	env, err := detector.detectLaravel()

	if err != nil {
		t.Fatalf("Failed to detect Laravel: %v", err)
	}

	if env.InstallType != "api-only" {
		t.Errorf("Expected install type 'api-only', got '%s'", env.InstallType)
	}
}

// TestDetectFullStack tests full-stack Laravel project detection
func TestDetectFullStack(t *testing.T) {
	tmpDir := createTestLaravelProject(t, "10.0.0", "8.2")
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	env, err := detector.detectLaravel()

	if err != nil {
		t.Fatalf("Failed to detect Laravel: %v", err)
	}

	if env.InstallType != "full" {
		t.Errorf("Expected install type 'full', got '%s'", env.InstallType)
	}
}

// TestDetectDatabase tests database configuration detection
func TestDetectDatabase(t *testing.T) {
	tests := []struct {
		name       string
		dbType     string
		dbName     string
		wantType   string
		wantDBName string
	}{
		{"MySQL", "mysql", "laravel_db", "mysql", "laravel_db"},
		{"PostgreSQL", "pgsql", "my_app", "pgsql", "my_app"}, // Returns "pgsql" not "postgresql"
		{"SQLite", "sqlite", "", "sqlite", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp("", "devflow-test-*")
			if err != nil {
				t.Fatalf("Failed to create temp dir: %v", err)
			}
			defer os.RemoveAll(tmpDir)

			// Create .env file
			envContent := "DB_CONNECTION=" + tt.dbType + "\n"
			if tt.dbName != "" {
				envContent += "DB_DATABASE=" + tt.dbName + "\n"
			}
			os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0644)

			detector := NewDetector(tmpDir)
			db, err := detector.detectDatabase()

			if err != nil {
				t.Fatalf("Failed to detect database: %v", err)
			}

			if db.Type != tt.wantType {
				t.Errorf("Expected type %s, got %s", tt.wantType, db.Type)
			}

			if db.Database != tt.wantDBName {
				t.Errorf("Expected database %s, got %s", tt.wantDBName, db.Database)
			}
		})
	}
}

// TestDetectLivewire tests Livewire detection
func TestDetectLivewire(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create composer.json with Livewire
	composer := map[string]interface{}{
		"require": map[string]string{
			"livewire/livewire": "^3.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	// Create package.json
	pkg := map[string]interface{}{
		"devDependencies": map[string]string{},
	}
	pkgJSON, _ := json.MarshalIndent(pkg, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "package.json"), pkgJSON, 0644)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	hasLivewire := false
	for _, fw := range frontend.Frameworks {
		if fw == "livewire" {
			hasLivewire = true
			break
		}
	}

	if !hasLivewire {
		t.Error("Expected to detect Livewire in frameworks")
	}
}

// TestDetectAlpine tests Alpine.js detection
func TestDetectAlpine(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create package.json with Alpine
	pkg := map[string]interface{}{
		"dependencies": map[string]string{
			"alpinejs": "^3.13.0",
		},
	}
	pkgJSON, _ := json.MarshalIndent(pkg, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "package.json"), pkgJSON, 0644)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	hasAlpine := false
	for _, fw := range frontend.Frameworks {
		if fw == "alpine" {
			hasAlpine = true
			break
		}
	}

	if !hasAlpine {
		t.Error("Expected to detect Alpine.js in frameworks")
	}
}

// TestDetectVue2 tests Vue 2 detection
func TestDetectVue2(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{"vue": "^2.7.14"},
		map[string]string{},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.Framework != "vue" {
		t.Errorf("Expected framework 'vue', got '%s'", frontend.Framework)
	}

	if frontend.Version == "" {
		t.Error("Expected Vue version to be detected")
	}
}

// TestDetectVite tests Vite detection
func TestDetectVite(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{"vue": "^3.4.0"},
		map[string]string{"vite": "^5.0.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.BuildTool != "vite" {
		t.Errorf("Expected build tool 'vite', got '%s'", frontend.BuildTool)
	}
}

// TestDetectWebpack tests Webpack detection
func TestDetectWebpack(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{"webpack": "^5.0.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.BuildTool != "webpack" {
		t.Errorf("Expected build tool 'webpack', got '%s'", frontend.BuildTool)
	}
}

// TestDetectLaravelMix tests Laravel Mix detection
func TestDetectLaravelMix(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{"laravel-mix": "^6.0.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.BuildTool != "mix" {
		t.Errorf("Expected build tool 'mix', got '%s'", frontend.BuildTool)
	}
}

// TestDetectTailwind tests Tailwind CSS detection
func TestDetectTailwind(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{"tailwindcss": "^3.4.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	styling, err := detector.detectStyling()

	if err != nil {
		t.Fatalf("Failed to detect styling: %v", err)
	}

	if styling.Framework != "tailwind" {
		t.Errorf("Expected styling framework 'tailwind', got '%s'", styling.Framework)
	}
}

// TestDetectBootstrap tests Bootstrap detection
func TestDetectBootstrap(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{"bootstrap": "^5.3.0"},
		map[string]string{},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	styling, err := detector.detectStyling()

	if err != nil {
		t.Fatalf("Failed to detect styling: %v", err)
	}

	if styling.Framework != "bootstrap" {
		t.Errorf("Expected styling framework 'bootstrap', got '%s'", styling.Framework)
	}
}

// TestDetectDusk tests Laravel Dusk detection
func TestDetectDusk(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Detection checks composer.Require not composer.RequireDev
	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/dusk": "^7.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	detector := NewDetector(tmpDir)
	testing, err := detector.detectTesting()

	if err != nil {
		t.Fatalf("Failed to detect testing: %v", err)
	}

	if testing.E2E != "dusk" {
		t.Errorf("Expected E2E testing 'dusk', got '%s'", testing.E2E)
	}
}

// TestDetectPlaywright tests Playwright detection
func TestDetectPlaywright(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{"@playwright/test": "^1.40.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	testing, err := detector.detectTesting()

	if err != nil {
		t.Fatalf("Failed to detect testing: %v", err)
	}

	if testing.E2E != "playwright" {
		t.Errorf("Expected E2E testing 'playwright', got '%s'", testing.E2E)
	}
}

// TestDetectCypress tests Cypress detection
func TestDetectCypress(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{"cypress": "^13.0.0"},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	testing, err := detector.detectTesting()

	if err != nil {
		t.Fatalf("Failed to detect testing: %v", err)
	}

	if testing.E2E != "cypress" {
		t.Errorf("Expected E2E testing 'cypress', got '%s'", testing.E2E)
	}
}

// TestDetectPint tests Laravel Pint detection
func TestDetectPint(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Detection checks composer.Require not composer.RequireDev
	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/pint": "^1.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.CodeStyle != "pint" {
		t.Errorf("Expected code style 'pint', got '%s'", tools.CodeStyle)
	}
}

// TestDetectPhpCsFixer tests PHP-CS-Fixer detection via config file
func TestDetectPhpCsFixer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// PHP-CS-Fixer detection requires config file, not composer.json
	os.WriteFile(filepath.Join(tmpDir, ".php-cs-fixer.php"), []byte("<?php\n"), 0644)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.CodeStyle != "php-cs-fixer" {
		t.Errorf("Expected code style 'php-cs-fixer', got '%s'", tools.CodeStyle)
	}
}

// TestDetectLarastan tests Larastan detection
func TestDetectLarastan(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Detection checks composer.Require AND requires vendor/bin/phpstan to exist
	composer := map[string]interface{}{
		"require": map[string]string{
			"larastan/larastan": "^2.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	// Create vendor/bin/phpstan file
	vendorBinDir := filepath.Join(tmpDir, "vendor", "bin")
	os.MkdirAll(vendorBinDir, 0755)
	os.WriteFile(filepath.Join(vendorBinDir, "phpstan"), []byte("#!/usr/bin/env php\n"), 0755)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.StaticAnalysis != "larastan" {
		t.Errorf("Expected static analysis 'larastan', got '%s'", tools.StaticAnalysis)
	}
}

// TestDetectEnvironmentComplete tests full environment detection
func TestDetectEnvironmentComplete(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create comprehensive test project
	// Composer (detection uses 'require' not 'require-dev')
	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/framework": "^10.0",
			"php":               "^8.2",
			"pestphp/pest":      "^2.0",
			"laravel/pint":      "^1.0",
			"laravel/dusk":      "^7.0",
			"larastan/larastan": "^2.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	lock := map[string]interface{}{
		"packages": []map[string]interface{}{
			{"name": "laravel/framework", "version": "v10.48.20"},
		},
	}
	lockJSON, _ := json.MarshalIndent(lock, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.lock"), lockJSON, 0644)

	// Package.json
	pkg := map[string]interface{}{
		"dependencies": map[string]string{
			"vue": "^3.4.21",
		},
		"devDependencies": map[string]string{
			"vite":       "^5.0.0",
			"typescript": "^5.0.0",
			"vitest":     "^1.0.0",
			"tailwindcss": "^3.4.0",
		},
	}
	pkgJSON, _ := json.MarshalIndent(pkg, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "package.json"), pkgJSON, 0644)

	// .env
	os.WriteFile(filepath.Join(tmpDir, ".env"), []byte("DB_CONNECTION=mysql\nDB_DATABASE=my_app\n"), 0644)

	// Resources/views for full-stack
	os.MkdirAll(filepath.Join(tmpDir, "resources", "views"), 0755)

	detector := NewDetector(tmpDir)
	env, err := detector.DetectEnvironment()

	if err != nil {
		t.Fatalf("Failed to detect environment: %v", err)
	}

	// Verify all components
	if env.Laravel == nil {
		t.Fatal("Laravel environment not detected")
	}
	if env.Laravel.Version != "10.48.20" {
		t.Errorf("Expected Laravel 10.48.20, got %s", env.Laravel.Version)
	}

	if env.Frontend == nil {
		t.Fatal("Frontend environment not detected")
	}
	if env.Frontend.Framework != "vue" {
		t.Errorf("Expected Vue, got %s", env.Frontend.Framework)
	}
	if !env.Frontend.TypeScript {
		t.Error("Expected TypeScript to be detected")
	}

	if env.Testing == nil {
		t.Fatal("Testing environment not detected")
	}
	if env.Testing.Backend != "pest" {
		t.Errorf("Expected Pest, got %s", env.Testing.Backend)
	}
	if env.Testing.Frontend != "vitest" {
		t.Errorf("Expected Vitest, got %s", env.Testing.Frontend)
	}

	if env.Database == nil {
		t.Fatal("Database not detected")
	}
	if env.Database.Type != "mysql" {
		t.Errorf("Expected MySQL, got %s", env.Database.Type)
	}

	if env.Styling == nil {
		t.Fatal("Styling not detected")
	}
	if env.Styling.Framework != "tailwind" {
		t.Errorf("Expected Tailwind, got %s", env.Styling.Framework)
	}

	if env.Additional == nil {
		t.Fatal("Additional tools not detected")
	}
	if env.Additional.CodeStyle != "pint" {
		t.Errorf("Expected Pint, got %s", env.Additional.CodeStyle)
	}
}

// TestErrorHandling tests error cases
func TestErrorHandlingNoComposer(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// No composer.json

	detector := NewDetector(tmpDir)
	_, err = detector.DetectEnvironment()

	if err == nil {
		t.Error("Expected error when no composer.json exists")
	}
}

// TestErrorHandlingInvalidJSON tests invalid JSON handling
func TestErrorHandlingInvalidJSON(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write invalid JSON
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), []byte("{invalid json}"), 0644)

	detector := NewDetector(tmpDir)
	_, err = detector.DetectEnvironment()

	if err == nil {
		t.Error("Expected error when composer.json has invalid JSON")
	}
}

// TestReadFile tests the readFile helper method
func TestReadFile(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	content := "test content"
	os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte(content), 0644)

	detector := NewDetector(tmpDir)
	readContent, err := detector.readFile("test.txt")

	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}

	if readContent != content {
		t.Errorf("Expected '%s', got '%s'", content, readContent)
	}
}

// TestExtractPHPStanLevel tests PHPStan level extraction
func TestExtractPHPStanLevel(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	neonContent := `parameters:
    level: 5
    paths:
        - app
`
	os.WriteFile(filepath.Join(tmpDir, "phpstan.neon"), []byte(neonContent), 0644)

	detector := NewDetector(tmpDir)
	level := detector.extractPHPStanLevel()

	if level != "5" {
		t.Errorf("Expected level '5', got '%s'", level)
	}
}

// TestExtractPsalmLevel tests Psalm level extraction
func TestExtractPsalmLevel(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	xmlContent := `<?xml version="1.0"?>
<psalm errorLevel="3">
    <projectFiles>
        <directory name="app" />
    </projectFiles>
</psalm>`
	os.WriteFile(filepath.Join(tmpDir, "psalm.xml"), []byte(xmlContent), 0644)

	detector := NewDetector(tmpDir)
	level := detector.extractPsalmLevel()

	if level != "3" {
		t.Errorf("Expected level '3', got '%s'", level)
	}
}

// TestDetectDatabaseWithSeeding tests database detection with seeders
func TestDetectDatabaseWithSeeding(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create seeders
	seedersDir := filepath.Join(tmpDir, "database", "seeders")
	os.MkdirAll(seedersDir, 0755)
	os.WriteFile(filepath.Join(seedersDir, "DatabaseSeeder.php"), []byte("<?php"), 0644)
	os.WriteFile(filepath.Join(seedersDir, "UserSeeder.php"), []byte("<?php"), 0644)

	// Create factories
	factoriesDir := filepath.Join(tmpDir, "database", "factories")
	os.MkdirAll(factoriesDir, 0755)
	os.WriteFile(filepath.Join(factoriesDir, "UserFactory.php"), []byte("<?php"), 0644)

	detector := NewDetector(tmpDir)
	db, err := detector.detectDatabase()

	if err != nil {
		t.Fatalf("Failed to detect database: %v", err)
	}

	if !db.HasSeeding {
		t.Error("Expected HasSeeding to be true")
	}

	if db.SeedersCount != 2 {
		t.Errorf("Expected 2 seeders, got %d", db.SeedersCount)
	}

	if !db.HasFactories {
		t.Error("Expected HasFactories to be true")
	}

	if db.FactoriesCount != 1 {
		t.Errorf("Expected 1 factory, got %d", db.FactoriesCount)
	}
}

// TestParseLaravelVersionWithoutLock tests version parsing without composer.lock
func TestParseLaravelVersionWithoutLock(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/framework": "^11.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	// NO composer.lock file

	detector := NewDetector(tmpDir)
	env, err := detector.detectLaravel()

	if err != nil {
		t.Fatalf("Failed to detect Laravel: %v", err)
	}

	if env.MajorVersion != 11 {
		t.Errorf("Expected major version 11, got %d", env.MajorVersion)
	}
}

// TestDetectVanillaFrontend tests when no frontend framework is detected
func TestDetectVanillaFrontend(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{}, // No dependencies
		map[string]string{}, // No devDependencies
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.Framework != "vanilla" {
		t.Errorf("Expected framework 'vanilla', got '%s'", frontend.Framework)
	}
}

// TestDetectInertiaWithReact tests Inertia.js with React
func TestDetectInertiaWithReact(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{
			"@inertiajs/react": "^1.0.0",
			"react":            "^18.2.0",
		},
		map[string]string{},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.Framework != "inertia" {
		t.Errorf("Expected framework 'inertia', got '%s'", frontend.Framework)
	}

	hasReact := false
	for _, fw := range frontend.Frameworks {
		if fw == "react" {
			hasReact = true
			break
		}
	}

	if !hasReact {
		t.Error("Expected React in frameworks array")
	}
}

// TestDetectPostCSS tests PostCSS preprocessor detection
func TestDetectPostCSS(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{},
		map[string]string{
			"postcss": "^8.4.0",
		},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	styling, err := detector.detectStyling()

	if err != nil {
		t.Fatalf("Failed to detect styling: %v", err)
	}

	// PostCSS is a preprocessor, not a framework
	if styling.Preprocessor != "postcss" {
		t.Errorf("Expected preprocessor 'postcss', got '%s'", styling.Preprocessor)
	}
}

// TestDetectQueueAndCache tests queue and cache driver detection
func TestDetectQueueAndCache(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	envContent := `QUEUE_CONNECTION=redis
CACHE_DRIVER=redis
`
	os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0644)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.Queue != "redis" {
		t.Errorf("Expected queue 'redis', got '%s'", tools.Queue)
	}

	if tools.Cache != "redis" {
		t.Errorf("Expected cache 'redis', got '%s'", tools.Cache)
	}
}

// TestDetectPHPStan tests plain PHPStan (not Larastan)
func TestDetectPHPStan(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	composer := map[string]interface{}{
		"require": map[string]string{
			"phpstan/phpstan": "^1.0",
		},
	}
	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	os.WriteFile(filepath.Join(tmpDir, "composer.json"), composerJSON, 0644)

	// Create vendor/bin/phpstan
	vendorBinDir := filepath.Join(tmpDir, "vendor", "bin")
	os.MkdirAll(vendorBinDir, 0755)
	os.WriteFile(filepath.Join(vendorBinDir, "phpstan"), []byte("#!/usr/bin/env php\n"), 0755)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.StaticAnalysis != "phpstan" {
		t.Errorf("Expected static analysis 'phpstan', got '%s'", tools.StaticAnalysis)
	}
}

// TestDetectPsalm tests Psalm static analysis
func TestDetectPsalm(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create vendor/bin/psalm
	vendorBinDir := filepath.Join(tmpDir, "vendor", "bin")
	os.MkdirAll(vendorBinDir, 0755)
	os.WriteFile(filepath.Join(vendorBinDir, "psalm"), []byte("#!/usr/bin/env php\n"), 0755)

	detector := NewDetector(tmpDir)
	tools, err := detector.detectAdditionalTools()

	if err != nil {
		t.Fatalf("Failed to detect tools: %v", err)
	}

	if tools.StaticAnalysis != "psalm" {
		t.Errorf("Expected static analysis 'psalm', got '%s'", tools.StaticAnalysis)
	}
}

// TestDetectVue3Composition tests Vue 3 detection
func TestDetectVue3Composition(t *testing.T) {
	tmpDir := createTestProjectWithPackageJSON(t,
		map[string]string{
			"vue": "^3.4.0",
		},
		map[string]string{},
	)
	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	frontend, err := detector.detectFrontend()

	if err != nil {
		t.Fatalf("Failed to detect frontend: %v", err)
	}

	if frontend.Framework != "vue" {
		t.Errorf("Expected framework 'vue', got '%s'", frontend.Framework)
	}
}
