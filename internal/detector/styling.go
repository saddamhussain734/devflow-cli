package detector

// StylingStack represents detected CSS framework and preprocessors
type StylingStack struct {
	Framework    string `json:"framework"`    // "tailwind", "bootstrap", "vanilla"
	Version      string `json:"version"`      // "3.4.1"
	Preprocessor string `json:"preprocessor"` // "sass", "less", "postcss", "none"
}

// detectStyling detects CSS framework and preprocessors
func (d *Detector) detectStyling() (*StylingStack, error) {
	stack := &StylingStack{
		Framework:    "vanilla",
		Preprocessor: "none",
	}

	// Check if package.json exists
	if !d.fileExists("package.json") {
		return stack, nil
	}

	// Read package.json
	var pkg PackageJSON
	if err := d.readJSONFile("package.json", &pkg); err != nil {
		return stack, nil
	}

	// Combine dependencies and devDependencies
	allDeps := make(map[string]string)
	for k, v := range pkg.Dependencies {
		allDeps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		allDeps[k] = v
	}

	// Detect Tailwind CSS
	if version, hasTailwind := allDeps["tailwindcss"]; hasTailwind {
		stack.Framework = "tailwind"
		stack.Version = d.cleanVersionString(version)
	} else if d.fileExists("tailwind.config.js") || d.fileExists("tailwind.config.ts") {
		stack.Framework = "tailwind"
	}

	// Detect Bootstrap
	if version, hasBootstrap := allDeps["bootstrap"]; hasBootstrap {
		// If Tailwind was already detected, keep Tailwind as primary
		if stack.Framework == "vanilla" {
			stack.Framework = "bootstrap"
			stack.Version = d.cleanVersionString(version)
		}
	}

	// Detect preprocessors
	if _, hasSass := allDeps["sass"]; hasSass {
		stack.Preprocessor = "sass"
	} else if _, hasNodeSass := allDeps["node-sass"]; hasNodeSass {
		stack.Preprocessor = "sass"
	} else if _, hasLess := allDeps["less"]; hasLess {
		stack.Preprocessor = "less"
	} else if _, hasPostCSS := allDeps["postcss"]; hasPostCSS {
		stack.Preprocessor = "postcss"
	} else if d.fileExists("postcss.config.js") || d.fileExists("postcss.config.cjs") {
		stack.Preprocessor = "postcss"
	}

	return stack, nil
}
