package detector

// FrontendStack represents detected frontend framework and tools
type FrontendStack struct {
	Framework  string   `json:"framework"`   // "vue", "react", "vanilla", "livewire", "inertia", "alpine"
	Version    string   `json:"version"`     // "3.4.21"
	BuildTool  string   `json:"build_tool"`  // "vite", "webpack", "mix"
	TypeScript bool     `json:"typescript"`
	Frameworks []string `json:"frameworks,omitempty"` // Multiple frameworks if detected
}

// PackageJSON represents the structure of package.json
type PackageJSON struct {
	Dependencies    map[string]string `json:"dependencies,omitempty"`
	DevDependencies map[string]string `json:"devDependencies,omitempty"`
}

// detectFrontend detects frontend framework and build tools
func (d *Detector) detectFrontend() (*FrontendStack, error) {
	stack := &FrontendStack{}

	// Check if package.json exists
	if !d.fileExists("package.json") {
		// No frontend framework detected
		stack.Framework = "vanilla"
		return stack, nil
	}

	// Read package.json
	var pkg PackageJSON
	if err := d.readJSONFile("package.json", &pkg); err != nil {
		stack.Framework = "vanilla"
		return stack, nil
	}

	// Combine dependencies and devDependencies for checking
	allDeps := make(map[string]string)
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}

	// Detect build tool first
	stack.BuildTool = d.detectBuildTool(allDeps)

	// Detect TypeScript
	_, hasTS := allDeps["typescript"]
	stack.TypeScript = hasTS

	// Check for Livewire (backend framework, but affects frontend)
	if d.detectLivewire() {
		stack.Framework = "livewire"
		stack.Frameworks = append(stack.Frameworks, "livewire")

		// Check if Alpine.js is also present (common with Livewire)
		if version, hasAlpine := allDeps["alpinejs"]; hasAlpine {
			stack.Frameworks = append(stack.Frameworks, "alpine")
			if stack.Version == "" {
				stack.Version = d.cleanVersionString(version)
			}
		}
	}

	// Check for Inertia.js (can be with Vue or React)
	inertiaVue := false
	inertiaReact := false
	if version, hasInertiaVue := allDeps["@inertiajs/vue3"]; hasInertiaVue {
		stack.Framework = "inertia"
		stack.Version = d.cleanVersionString(version)
		stack.Frameworks = append(stack.Frameworks, "inertia", "vue")
		inertiaVue = true
	} else if _, hasInertiaVue2 := allDeps["@inertiajs/vue2"]; hasInertiaVue2 {
		stack.Framework = "inertia"
		stack.Frameworks = append(stack.Frameworks, "inertia", "vue")
		inertiaVue = true
	}

	if version, hasInertiaReact := allDeps["@inertiajs/react"]; hasInertiaReact {
		if stack.Framework == "inertia" {
			// Both Vue and React with Inertia (rare but possible)
			stack.Frameworks = append(stack.Frameworks, "react")
		} else {
			stack.Framework = "inertia"
			stack.Version = d.cleanVersionString(version)
			stack.Frameworks = append(stack.Frameworks, "inertia", "react")
		}
		inertiaReact = true
	}

	// Check for Vue.js (if not already detected via Inertia)
	if !inertiaVue {
		if version, hasVue := allDeps["vue"]; hasVue {
			if stack.Framework == "" {
				stack.Framework = "vue"
				stack.Version = d.cleanVersionString(version)
			}
			if !contains(stack.Frameworks, "vue") {
				stack.Frameworks = append(stack.Frameworks, "vue")
			}
		}
	}

	// Check for React (if not already detected via Inertia)
	if !inertiaReact {
		if version, hasReact := allDeps["react"]; hasReact {
			if stack.Framework == "" {
				stack.Framework = "react"
				stack.Version = d.cleanVersionString(version)
			}
			if !contains(stack.Frameworks, "react") {
				stack.Frameworks = append(stack.Frameworks, "react")
			}
		}
	}

	// Check for Alpine.js (if not already detected with Livewire)
	if stack.Framework != "livewire" {
		if version, hasAlpine := allDeps["alpinejs"]; hasAlpine {
			if stack.Framework == "" {
				stack.Framework = "alpine"
				stack.Version = d.cleanVersionString(version)
			}
			if !contains(stack.Frameworks, "alpine") {
				stack.Frameworks = append(stack.Frameworks, "alpine")
			}
		}
	}

	// Default to vanilla if nothing detected
	if stack.Framework == "" {
		stack.Framework = "vanilla"
	}

	return stack, nil
}

// detectBuildTool detects the build tool being used
func (d *Detector) detectBuildTool(deps map[string]string) string {
	// Check for Vite
	if _, hasVite := deps["vite"]; hasVite {
		return "vite"
	}
	if d.fileExists("vite.config.js") || d.fileExists("vite.config.ts") {
		return "vite"
	}

	// Check for Laravel Mix
	if _, hasMix := deps["laravel-mix"]; hasMix {
		return "mix"
	}
	if d.fileExists("webpack.mix.js") {
		return "mix"
	}

	// Check for Webpack
	if _, hasWebpack := deps["webpack"]; hasWebpack {
		return "webpack"
	}
	if d.fileExists("webpack.config.js") {
		return "webpack"
	}

	return "none"
}

// detectLivewire checks if Livewire is installed (PHP package)
func (d *Detector) detectLivewire() bool {
	// Check composer.json for livewire/livewire
	if d.fileExists("composer.json") {
		var composer ComposerJSON
		if err := d.readJSONFile("composer.json", &composer); err == nil {
			if _, exists := composer.Require["livewire/livewire"]; exists {
				return true
			}
		}
	}

	// Check for Livewire directories
	if d.fileExists("app/Livewire") || d.fileExists("app/Http/Livewire") {
		return true
	}

	return false
}

// contains checks if a string slice contains a specific string
func contains(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}
