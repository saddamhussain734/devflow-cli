package detector

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestDetectLaravel tests Laravel detection with various configurations
func TestDetectLaravel(t *testing.T) {
	// Create temporary test project
	tmpDir := createTestLaravelProject(t, "10.48.20", "8.2")

	defer os.RemoveAll(tmpDir)

	detector := NewDetector(tmpDir)
	env, err := detector.detectLaravel()

	if err != nil {
		t.Fatalf("Failed to detect Laravel: %v", err)
	}

	if env.Version != "10.48.20" {
		t.Errorf("Expected version 10.48.20, got %s", env.Version)
	}

	if env.MajorVersion != 10 {
		t.Errorf("Expected major version 10, got %d", env.MajorVersion)
	}

	if env.MinorVersion != 48 {
		t.Errorf("Expected minor version 48, got %d", env.MinorVersion)
	}

	if env.PatchVersion != 20 {
		t.Errorf("Expected patch version 20, got %d", env.PatchVersion)
	}
}

// TestDetectFrontend tests frontend framework detection
func TestDetectFrontend(t *testing.T) {
	tests := []struct {
		name       string
		deps       map[string]string
		devDeps    map[string]string
		wantFramework string
		wantTypeScript bool
	}{
		{
			name: "Vue 3 with TypeScript",
			deps: map[string]string{
				"vue": "^3.4.21",
			},
			devDeps: map[string]string{
				"typescript": "^5.0.0",
				"vite":       "^5.0.0",
			},
			wantFramework: "vue",
			wantTypeScript: true,
		},
		{
			name: "Inertia with Vue",
			deps: map[string]string{
				"@inertiajs/vue3": "^1.0.0",
				"vue":             "^3.4.21",
			},
			devDeps: map[string]string{
				"vite": "^5.0.0",
			},
			wantFramework: "inertia",
			wantTypeScript: false,
		},
		{
			name: "React",
			deps: map[string]string{
				"react":     "^18.2.0",
				"react-dom": "^18.2.0",
			},
			devDeps: map[string]string{
				"vite": "^5.0.0",
			},
			wantFramework: "react",
			wantTypeScript: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := createTestProjectWithPackageJSON(t, tt.deps, tt.devDeps)
			defer os.RemoveAll(tmpDir)

			detector := NewDetector(tmpDir)
			frontend, err := detector.detectFrontend()

			if err != nil {
				t.Fatalf("Failed to detect frontend: %v", err)
			}

			if frontend.Framework != tt.wantFramework {
				t.Errorf("Expected framework %s, got %s", tt.wantFramework, frontend.Framework)
			}

			if frontend.TypeScript != tt.wantTypeScript {
				t.Errorf("Expected TypeScript %v, got %v", tt.wantTypeScript, frontend.TypeScript)
			}
		})
	}
}

// TestDetectTesting tests testing framework detection
func TestDetectTesting(t *testing.T) {
	tests := []struct {
		name        string
		composerReq map[string]string
		packageDeps map[string]string
		wantBackend string
		wantFrontend string
	}{
		{
			name: "Pest + Vitest",
			composerReq: map[string]string{
				"laravel/framework": "^10.0",
				"pestphp/pest":      "^2.0",
			},
			packageDeps: map[string]string{
				"vitest": "^1.0.0",
			},
			wantBackend:  "pest",
			wantFrontend: "vitest",
		},
		{
			name: "PHPUnit + Jest",
			composerReq: map[string]string{
				"laravel/framework": "^10.0",
				"phpunit/phpunit":   "^10.0",
			},
			packageDeps: map[string]string{
				"jest": "^29.0.0",
			},
			wantBackend:  "phpunit",
			wantFrontend: "jest",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := createTestProjectWithComposerAndPackage(t, tt.composerReq, tt.packageDeps)
			defer os.RemoveAll(tmpDir)

			detector := NewDetector(tmpDir)
			testing, err := detector.detectTesting()

			if err != nil {
				t.Fatalf("Failed to detect testing: %v", err)
			}

			if testing.Backend != tt.wantBackend {
				t.Errorf("Expected backend testing %s, got %s", tt.wantBackend, testing.Backend)
			}

			if testing.Frontend != tt.wantFrontend {
				t.Errorf("Expected frontend testing %s, got %s", tt.wantFrontend, testing.Frontend)
			}
		})
	}
}

// Helper functions for creating test projects

func createTestLaravelProject(t *testing.T, laravelVersion, phpVersion string) string {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create composer.json
	composer := map[string]interface{}{
		"require": map[string]string{
			"laravel/framework": "^" + laravelVersion,
			"php":               "^" + phpVersion,
		},
	}

	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	composerPath := filepath.Join(tmpDir, "composer.json")
	if err := os.WriteFile(composerPath, composerJSON, 0644); err != nil {
		t.Fatalf("Failed to write composer.json: %v", err)
	}

	// Create composer.lock with exact version
	lock := map[string]interface{}{
		"packages": []map[string]interface{}{
			{
				"name":    "laravel/framework",
				"version": "v" + laravelVersion,
			},
		},
	}

	lockJSON, _ := json.MarshalIndent(lock, "", "  ")
	lockPath := filepath.Join(tmpDir, "composer.lock")
	if err := os.WriteFile(lockPath, lockJSON, 0644); err != nil {
		t.Fatalf("Failed to write composer.lock: %v", err)
	}

	// Create resources/views to indicate full-stack
	viewsDir := filepath.Join(tmpDir, "resources", "views")
	if err := os.MkdirAll(viewsDir, 0755); err != nil {
		t.Fatalf("Failed to create views dir: %v", err)
	}

	// Create welcome.blade.php to ensure full-stack detection
	welcomePath := filepath.Join(viewsDir, "welcome.blade.php")
	if err := os.WriteFile(welcomePath, []byte("<!-- Welcome -->"), 0644); err != nil {
		t.Fatalf("Failed to write welcome.blade.php: %v", err)
	}

	return tmpDir
}

func createTestProjectWithPackageJSON(t *testing.T, deps, devDeps map[string]string) string {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create package.json
	pkg := map[string]interface{}{
		"name":            "test-project",
		"dependencies":    deps,
		"devDependencies": devDeps,
	}

	pkgJSON, _ := json.MarshalIndent(pkg, "", "  ")
	pkgPath := filepath.Join(tmpDir, "package.json")
	if err := os.WriteFile(pkgPath, pkgJSON, 0644); err != nil {
		t.Fatalf("Failed to write package.json: %v", err)
	}

	return tmpDir
}

func createTestProjectWithComposerAndPackage(t *testing.T, composerReq, packageDeps map[string]string) string {
	tmpDir, err := os.MkdirTemp("", "devflow-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create composer.json
	composer := map[string]interface{}{
		"require": composerReq,
	}

	composerJSON, _ := json.MarshalIndent(composer, "", "  ")
	composerPath := filepath.Join(tmpDir, "composer.json")
	if err := os.WriteFile(composerPath, composerJSON, 0644); err != nil {
		t.Fatalf("Failed to write composer.json: %v", err)
	}

	// Create package.json
	pkg := map[string]interface{}{
		"name":            "test-project",
		"devDependencies": packageDeps,
	}

	pkgJSON, _ := json.MarshalIndent(pkg, "", "  ")
	pkgPath := filepath.Join(tmpDir, "package.json")
	if err := os.WriteFile(pkgPath, pkgJSON, 0644); err != nil {
		t.Fatalf("Failed to write package.json: %v", err)
	}

	return tmpDir
}
