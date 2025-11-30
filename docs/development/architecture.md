# DevFlow CLI - Technical Architecture

**Version**: 1.0.0
**Status**: Production-ready
**Last Updated**: 2025-11-30

---

## Overview

DevFlow CLI is a production-ready command-line tool that intelligently detects Laravel project environments and generates adaptive AI coding agent configurations. Built with Go 1.21.5 and the Cobra CLI framework, it eliminates manual setup by automatically analyzing project stacks and creating optimized context files for Claude CLI and Cursor IDE.

---

## System Architecture

### High-Level Design

```
┌─────────────────────────────────────────────────────────────┐
│                      DevFlow CLI                            │
│                     (Cobra Framework)                       │
└─────────────────────────────────────────────────────────────┘
                            │
            ┌───────────────┼───────────────┐
            ▼               ▼               ▼
    ┌──────────────┐ ┌─────────────┐ ┌──────────────┐
    │   Detector   │ │  Templates  │ │  Generators  │
    │   System     │ │   Loader    │ │   System     │
    └──────────────┘ └─────────────┘ └──────────────┘
            │               │               │
            ▼               ▼               ▼
    ┌──────────────┐ ┌─────────────┐ ┌──────────────┐
    │ Environment  │ │ Assembled   │ │ Generated    │
    │    Data      │ │ Templates   │ │    Files     │
    └──────────────┘ └─────────────┘ └──────────────┘
```

### Component Interaction Flow

```
User runs: devflow init
         │
         ▼
┌─────────────────────┐
│ 1. CLI Entry Point  │  cmd/devflow/init.go
│   - Parse flags     │
│   - Validate input  │
└─────────────────────┘
         │
         ▼
┌─────────────────────┐
│ 2. Detect Stack     │  internal/detector/
│   - Laravel version │
│   - Frontend stack  │
│   - Testing tools   │
│   - Database config │
└─────────────────────┘
         │
         ▼
┌─────────────────────┐
│ 3. User Prompts     │  internal/prompts/
│   - Show detection  │
│   - Agent selection │
│   - Confirmation    │
└─────────────────────┘
         │
         ▼
┌─────────────────────┐
│ 4. Load Blueprints  │  internal/templates/
│   - Base template   │
│   - Version template│
│   - Frontend tmpl   │
│   - Testing tmpl    │
│   - Merge all       │
└─────────────────────┘
         │
         ▼
┌─────────────────────┐
│ 5. Generate Files   │  internal/generator/
│   - CLAUDE.md       │
│   - settings.json   │
│   - .cursorrules    │
└─────────────────────┘
         │
         ▼
┌─────────────────────┐
│ 6. Success Message  │
│   - Files created   │
│   - Next steps      │
└─────────────────────┘
```

---

## Core Components

### 1. Detection System (`internal/detector/`)

**Purpose**: Analyze Laravel projects to determine exact technology stack

#### Files
- `detector.go` - Main orchestrator
- `laravel.go` - Laravel version and features
- `frontend.go` - Vue/React/Inertia/Livewire/Alpine detection
- `testing.go` - Pest/PHPUnit/Vitest/Jest detection
- `database.go` - MySQL/PostgreSQL/SQLite configuration
- `utils.go` - File parsing utilities

#### Detection Strategy

**Source Files Analyzed**:
1. `composer.json` + `composer.lock` → Laravel version, PHP packages
2. `package.json` + `package-lock.json` → Frontend frameworks, build tools
3. `.env` → Database config, queue/cache drivers
4. `config/app.php` → Application settings
5. `phpunit.xml` or `pest.php` → Testing framework
6. `tailwind.config.js` → Styling approach

**Detection Accuracy**:
- Exact version from `composer.lock` (not semver from `composer.json`)
- Framework detection from package dependencies
- Version-specific feature detection (e.g., Laravel Volt only in 11+)

#### Key Data Structures

```go
type Environment struct {
    Laravel  LaravelInfo
    Frontend FrontendInfo
    Testing  TestingInfo
    Database DatabaseInfo
    Styling  StylingInfo
    Tools    ToolsInfo
}

type LaravelInfo struct {
    Version     string  // e.g., "10.48.20"
    PHPVersion  string  // e.g., "8.2"
    IsAPI       bool    // API-only vs full-stack
    HasVolt     bool    // Laravel Volt (11+)
    // ... more fields
}
```

### 2. Template System (`internal/templates/`)

**Purpose**: Load and merge modular YAML blueprints based on detected environment

#### Architecture

**Single Source of Truth**: All generated content comes from YAML templates in `blueprints/` directory.

**Modular Design**: Base template + version-specific + framework-specific = adaptive output

#### Loading Strategy

```go
func (l *Loader) LoadForEnvironment(env *detector.Environment) (*Template, error) {
    // 1. Load base template (always)
    base := load("laravel/base.yaml")

    // 2. Load version template (Laravel 7-12)
    version := load("laravel/versions/v{major}.yaml")

    // 3. Load frontend template (if detected)
    frontend := load("laravel/frontend/{framework}.yaml")

    // 4. Load testing template (if detected)
    testing := load("laravel/testing/{framework}.yaml")

    // 5. Merge all (later overrides earlier)
    return merge(base, version, frontend, testing)
}
```

#### Blueprint Schema

```yaml
environment:
  description: "Laravel {version} with {framework}"

conventions:
  laravel: ["Convention 1", "Convention 2"]
  frontend: ["Framework patterns"]

code_style:
  psr12: ["PSR-12 rules"]
  formatting: ["Formatting standards"]

examples:
  models: ["Model example code"]
  controllers: ["Controller examples"]

skills:
  - "Skill description 1"
  - "Skill description 2"

project_standards:
  code_quality: ["Quality guidelines"]
  git_workflow: ["Git practices"]
  testing: ["Testing standards"]
```

#### Available Blueprints (13 total)

**Base**: `laravel/base.yaml`

**Versions** (6):
- `v7.yaml` - Laravel 7 (Sanctum, HTTP Client)
- `v8.yaml` - Laravel 8 (Model factories, job batching)
- `v9.yaml` - Laravel 9 (Enums, anonymous migrations)
- `v10.yaml` - Laravel 10 (Invokable validation)
- `v11.yaml` - Laravel 11+ (Volt, per-second rate limiting)

**Frontend** (5):
- `vue.yaml` - Vue 3 Composition API
- `react.yaml` - React hooks, functional components
- `inertia.yaml` - Inertia.js SSR patterns
- `livewire.yaml` - Livewire 3 conventions
- `alpine.yaml` - Alpine.js declarative patterns

**Testing** (2):
- `pest.yaml` - Pest syntax and expectations
- `phpunit.yaml` - PHPUnit assertions

### 3. Generator System (`internal/generator/`)

**Purpose**: Generate AI configuration files from assembled templates

#### Generators

**ClaudeGenerator** (`claude.go` - 213 lines):
- Output: `CLAUDE.md`
- Content: Environment summary, conventions, code style, examples, skills
- Header: `*Auto-generated by DevFlow v1.0.0*`
- Uses `TemplateBuilder` to extract sections from blueprints

**CursorGenerator** (`cursor.go`):
- Output: `.cursorrules`
- Content: Same as Claude but in Cursor format
- Header: `# Auto-generated by DevFlow v1.0.0`

**MCPGenerator** (`mcp.go`):
- Output: `.claude/settings.json`
- Content: MCP server configurations
- Servers:
  - Database MCP (MySQL/PostgreSQL/SQLite with connection string)
  - Filesystem MCP (project root access)
  - Memory MCP (context retention)

**TemplateBuilder** (`template_builder.go` - 220 lines):
- Extracts content from assembled templates
- Methods:
  - `BuildEnvironmentSection()` - Detected stack summary
  - `BuildConventionsSection()` - Framework conventions
  - `BuildCodeStyleSection()` - Formatting rules
  - `BuildExamplesSection(key)` - Code examples
  - `BuildSkillsSection()` - Available skills
  - `BuildProjectStandardsSection()` - Quality standards

#### Design Pattern: Error-Returning Constructors

**Why**: Enforce that templates must be loaded (no fallback hardcoded content)

```go
func NewClaudeGenerator(env *detector.Environment, projectDir string) (*ClaudeGenerator, error) {
    blueprintDir := findBlueprintDir(projectDir)
    if blueprintDir == "" {
        return nil, fmt.Errorf("blueprints directory not found")
    }

    loader := templates.NewLoader(blueprintDir)
    assembledTemplates, err := loader.LoadForEnvironment(env)
    if err != nil {
        return nil, fmt.Errorf("failed to load templates: %w", err)
    }

    return &ClaudeGenerator{
        env:       env,
        templates: assembledTemplates,
        builder:   templates.NewTemplateBuilder(assembledTemplates),
    }, nil
}
```

### 4. User Interaction (`internal/prompts/`)

**Purpose**: Interactive CLI prompts and confirmation

#### Interactive Mode

```
Step 1: Which AI coding agent(s) do you use?
  1. Claude CLI
  2. Cursor
  3. Both (Claude + Cursor)

Step 2: Analyzing your project...

🔍 Detected Environment:
┌─────────────────────────────────────────────┐
│ Backend                                     │
├─────────────────────────────────────────────┤
│ Framework:  Laravel 10.48.20                │
│ PHP:        8.2.12                          │
│ Type:       Full-stack                      │
│ ...                                         │
└─────────────────────────────────────────────┘

Is this correct? [Y/n]:

Step 3: Generating adaptive configuration...
```

#### Auto Mode (`--auto` flag)

- Skips all prompts
- Uses detection results directly
- Faster for CI/CD or scripting

---

## Key Design Decisions

### 1. Blueprint-Based Architecture

**Problem**: Hardcoded content in generators (500+ lines) was difficult to maintain and required Go knowledge to improve.

**Solution**: Moved all content to YAML blueprints that anyone can edit.

**Benefits**:
- Contributors can improve generated files without knowing Go
- Easier to add new Laravel versions or frameworks
- Single source of truth for all generated content
- Generators reduced from 500+ to 200 lines

**Implementation**:
- All content in `blueprints/` directory
- Generators use `TemplateBuilder` to extract content
- Error if blueprints not found (no fallback)

### 2. Modular Template System

**Problem**: Different Laravel versions and framework combinations need different content.

**Solution**: Composable templates that merge based on detected environment.

**Example**:
```
Laravel 10 + Vue + Pest:
  base.yaml + v10.yaml + vue.yaml + pest.yaml → Merged template

Laravel 11 + Livewire + PHPUnit:
  base.yaml + v11.yaml + livewire.yaml + phpunit.yaml → Merged template
```

**Benefits**:
- No duplication across templates
- Easy to add new combinations
- Adaptive output matches exact stack

### 3. Detection-First Approach

**Problem**: Generic AI context files don't understand project-specific stack.

**Solution**: Detect exact versions and features before generating.

**Benefits**:
- Laravel 10 gets Laravel 10 conventions (not Laravel 11)
- Pest projects get Pest syntax (not PHPUnit)
- Vue 3 gets Composition API examples (not Options API)

### 4. Error Handling Strategy

**Philosophy**: Fail fast with clear error messages

**Implementation**:
```go
// Bad: Silent fallback
if template == nil {
    template = getDefaultTemplate()  // User doesn't know detection failed
}

// Good: Explicit error
if template == nil {
    return fmt.Errorf("failed to load template: %w", err)
}
```

**Benefits**:
- User knows immediately if something is wrong
- No silent failures or unexpected output
- Easier debugging

---

## Technology Stack

### Core Technologies
- **Language**: Go 1.21.5
- **CLI Framework**: Cobra (https://github.com/spf13/cobra)
- **YAML Parser**: gopkg.in/yaml.v3
- **Standard Library**: encoding/json, os, path/filepath, strings

### Project Structure
```
├── main.go                    # Entry point
├── go.mod                     # Module definition
├── go.sum                     # Dependency checksums
│
├── cmd/devflow/               # CLI commands
│   ├── root.go               # Root command, version
│   └── init.go               # Init command logic
│
├── internal/                  # Internal packages
│   ├── detector/             # Environment detection (6 files)
│   ├── generator/            # File generators (5 files)
│   ├── templates/            # Blueprint loader (1 file)
│   └── prompts/              # User interaction (1 file)
│
└── blueprints/               # YAML templates (13 files)
    └── laravel/
        ├── base.yaml
        ├── versions/         # 6 version templates
        ├── frontend/         # 5 framework templates
        └── testing/          # 2 testing templates
```

### Dependencies
```go
require (
    github.com/spf13/cobra v1.8.0
    gopkg.in/yaml.v3 v3.0.1
)
```

---

## Data Flow

### Example: Laravel 10 + Vue + Pest

```
1. User Input
   └─> devflow init

2. Detection Phase
   ├─> Read composer.lock → Laravel 10.48.20, PHP 8.2
   ├─> Read package.json → Vue 3.4.21, Vite 5.1.0
   ├─> Read pest.php → Pest detected
   └─> Read .env → MySQL database

3. Template Loading
   ├─> Load base.yaml
   ├─> Load v10.yaml (Laravel 10 specific)
   ├─> Load vue.yaml (Vue 3 patterns)
   ├─> Load pest.yaml (Pest syntax)
   └─> Merge → Assembled template

4. Generation Phase
   ├─> TemplateBuilder.BuildEnvironmentSection()
   │   └─> "Laravel 10.48.20 + Vue.js 3.4.21"
   │
   ├─> TemplateBuilder.BuildConventionsSection()
   │   └─> Laravel 10 conventions + Vue Composition API
   │
   ├─> TemplateBuilder.BuildExamplesSection("models")
   │   └─> Laravel 10 model examples
   │
   └─> Write CLAUDE.md

5. Output Files
   ├─> CLAUDE.md (Laravel 10 + Vue + Pest specific)
   ├─> .claude/settings.json (MySQL MCP configured)
   └─> Success message
```

---

## Performance Characteristics

### Binary Size
- **Compiled**: ~5-7 MB (Go static binary)
- **Includes**: All code, no external dependencies needed at runtime

### Execution Time
- **Detection**: < 100ms (file reading + JSON parsing)
- **Template Loading**: < 50ms (YAML parsing)
- **Generation**: < 50ms (string building + file writes)
- **Total**: < 500ms for typical project

### Memory Usage
- **Runtime**: < 20 MB
- **Peak**: < 30 MB during template loading

---

## Testing Strategy

### Current Approach (Manual Testing)

**Test Environment**:
1. Create Laravel project with specific version
2. Add frontend framework (Vue/React/Livewire)
3. Add testing tools (Pest/PHPUnit)
4. Run DevFlow: `devflow init --auto --agent=both`
5. Verify generated files match stack

**Test Cases**:
- Laravel 7, 8, 9, 10, 11 with different frameworks
- API-only vs full-stack projects
- TypeScript vs JavaScript
- Different database types

**Verification**:
```bash
# Check detection
cat CLAUDE.md | head -20  # Environment section

# Check version-specific content
grep "Laravel 10" CLAUDE.md  # Should appear for L10 projects

# Check framework-specific
grep "Composition API" CLAUDE.md  # Should appear for Vue 3
```

### Future Testing (Planned)

**Unit Tests**:
- `detector_test.go` - Test detection logic
- `loader_test.go` - Test template loading
- `generator_test.go` - Test file generation

**Integration Tests**:
- End-to-end flow on sample projects
- Verify output matches expectations

---

## Extensibility Points

### Adding New Laravel Version

**Required Changes**:
1. Create `blueprints/laravel/versions/v{N}.yaml`
2. Add case in `internal/templates/loader.go`:
   ```go
   case N:
       templatePath = "laravel/versions/vN.yaml"
   ```
3. Update `README.md` supported versions

### Adding New Frontend Framework

**Required Changes**:
1. Create `blueprints/laravel/frontend/{framework}.yaml`
2. Add detection in `internal/detector/frontend.go`
3. Add case in `internal/templates/loader.go`
4. Test with sample project

### Adding New Agent Support

**Required Changes**:
1. Create `internal/generator/{agent}.go`
2. Implement generator interface
3. Add to `internal/generator/generator.go` orchestrator
4. Add flag to `cmd/devflow/init.go`
5. Create output format template

### Adding Custom MCP Servers

**Required Changes**:
1. Update blueprint schema in `internal/templates/loader.go`
2. Add server configuration in blueprint YAML
3. Update `internal/generator/mcp.go` to handle new server type

---

## Security Considerations

### File System Access
- Only reads from project directory
- Only writes to project directory
- No network access during execution

### Sensitive Data
- Database credentials read from `.env` (used only for MCP connection string)
- Never logged or sent externally
- Written to `.claude/settings.json` (local file)

### Code Injection
- No dynamic code execution
- No `eval()` or `exec()` calls
- Template content is static YAML

---

## Future Roadmap

### v1.1.0 - Enhanced Features
- `devflow update` command
- Custom blueprint support from URLs
- Additional MCP server configurations
- Improved detection accuracy

### v2.0.0 - Multi-Framework Support
- Node.js/Express detection and blueprints
- Python/Django support
- Ruby on Rails support
- VS Code configuration generation

### v3.0.0 - Intelligence Layer
- `devflow doctor` - Audit existing setup
- Smart suggestions based on project patterns
- Team blueprint sharing
- Private blueprint hosting

---

## Contributing

### Code Contributions
See `CONTRIBUTING.md` for comprehensive guidelines on:
- Blueprint contributions (no code required)
- Code contributions (Go development)
- Testing requirements
- Documentation updates

### Blueprint Contributions
Contributors can improve generated files by editing YAML blueprints:
- Add new conventions
- Improve code examples
- Add new skills
- Update for new Laravel versions

**No Go knowledge required for blueprint contributions!**

---

## References

### Documentation
- **User Guide**: `docs/guides/quickstart.md`
- **Contributing**: `CONTRIBUTING.md`
- **API Context**: `CLAUDE.md`
- **Changelog**: `CHANGELOG.md`

### External Resources
- **Cobra Framework**: https://github.com/spf13/cobra
- **YAML v3**: https://pkg.go.dev/gopkg.in/yaml.v3
- **Go Documentation**: https://go.dev/doc/

---

**Last Updated**: 2025-11-30
**Architecture Version**: 1.0.0
**Status**: Production-ready
