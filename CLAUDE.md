# DevFlow CLI - AI Development Context

**Project**: DevFlow CLI v1.0.0
**Language**: Go 1.21.5
**Purpose**: Adaptive AI environment configuration tool for Laravel projects

---

## Project Overview

DevFlow is a command-line tool that automatically detects Laravel project environments and generates optimized configurations for AI coding agents (Claude CLI, Cursor). It eliminates manual setup by intelligently analyzing the project stack and creating adaptive context files, MCP server configurations, and custom commands.

### Key Capabilities
- **Intelligent Detection**: Analyzes composer.json, package.json, .env, and config files to detect Laravel version (7-12), frontend framework (Vue/React/Inertia/Livewire/Alpine), testing tools (Pest/PHPUnit), styling (Tailwind/Bootstrap), and database configuration
- **Multi-Agent Support**: Generates configurations for Claude CLI and Cursor IDE
- **Blueprint-Based Architecture**: All generated content comes from modular YAML templates (single source of truth)
- **Adaptive Generation**: Creates context files that match the detected stack, not generic templates

---

## Project Structure

```
devflow-cli/
├── main.go                           # Entry point
├── go.mod, go.sum                    # Dependencies
│
├── cmd/devflow/                      # CLI commands (Cobra)
│   ├── root.go                       # Root command, version: 1.0.0
│   └── init.go                       # Main initialization command
│
├── internal/                         # Internal packages
│   ├── detector/                     # Environment detection
│   │   ├── detector.go              # Main detector orchestrator
│   │   ├── laravel.go               # Laravel version detection
│   │   ├── frontend.go              # Frontend framework detection
│   │   ├── testing.go               # Testing framework detection
│   │   ├── database.go              # Database configuration detection
│   │   └── utils.go                 # File parsing utilities
│   │
│   ├── generator/                    # File generators
│   │   ├── generator.go             # Generator orchestrator
│   │   ├── claude.go                # CLAUDE.md generator (213 lines)
│   │   ├── cursor.go                # .cursorrules generator
│   │   ├── mcp.go                   # .claude/settings.json generator
│   │   └── template_builder.go      # Extracts content from blueprints
│   │
│   ├── templates/                    # Blueprint template loader
│   │   └── loader.go                # Loads & merges YAML blueprints
│   │
│   └── prompts/                      # User interaction
│       └── prompts.go               # Interactive prompts (agent selection, confirmation)
│
├── blueprints/                       # YAML templates (single source of truth)
│   └── laravel/
│       ├── base.yaml                # Base Laravel conventions
│       ├── versions/                # Version-specific templates
│       │   ├── v7.yaml             # Laravel 7 features
│       │   ├── v8.yaml             # Laravel 8 features
│       │   ├── v9.yaml             # Laravel 9 features
│       │   ├── v10.yaml            # Laravel 10 features
│       │   └── v11.yaml            # Laravel 11+ features
│       ├── frontend/                # Frontend framework templates
│       │   ├── vue.yaml            # Vue.js conventions
│       │   ├── react.yaml          # React conventions
│       │   ├── inertia.yaml        # Inertia.js patterns
│       │   ├── livewire.yaml       # Livewire conventions
│       │   └── alpine.yaml         # Alpine.js patterns
│       └── testing/                 # Testing framework templates
│           ├── pest.yaml           # Pest test examples
│           └── phpunit.yaml        # PHPUnit test examples
│
├── docs/                            # Documentation
│   ├── README.md                   # Documentation hub
│   ├── DOCUMENTATION_GUIDE.md      # Doc standards
│   ├── guides/
│   │   └── quickstart.md          # User getting started guide
│   └── development/
│       ├── architecture.md         # Technical design
│       ├── V0.2.0_PLAN.md         # System architecture doc
│       └── ready-for-release.md   # Release process
│
├── README.md                        # Project overview
├── CONTRIBUTING.md                  # Contributor guide (632 lines)
├── CHANGELOG.md                     # Version history
└── LICENSE                          # MIT License
```

---

## Core Architecture

### 1. Detection System (`internal/detector/`)

**Purpose**: Analyze Laravel projects to detect exact stack configuration

**Main Flow**:
```go
func DetectEnvironment(projectDir string) (*Environment, error)
```

**Detection Sources**:
- `composer.json` / `composer.lock` → Laravel version, PHP version, packages
- `package.json` / `package-lock.json` → Frontend framework, build tools, TypeScript
- `.env` → Database configuration, queue/cache drivers
- `config/*.php` → Testing framework, additional settings
- `tailwind.config.js` / `bootstrap` → Styling approach

**Key Files**:
- `detector.go` - Orchestrates all detection
- `laravel.go` - Detects Laravel 7-12, Volt, API-only vs full-stack
- `frontend.go` - Detects Vue 2/3, React, Inertia, Livewire, Alpine, TypeScript
- `testing.go` - Detects Pest, PHPUnit, Vitest, Jest, Dusk, Playwright, Cypress
- `database.go` - Parses .env for DB_CONNECTION, DB_DATABASE
- `utils.go` - JSON/file parsing helpers

**Environment Struct**:
```go
type Environment struct {
    Laravel     LaravelInfo
    Frontend    FrontendInfo
    Testing     TestingInfo
    Database    DatabaseInfo
    Styling     StylingInfo
    Tools       ToolsInfo
}
```

### 2. Template System (`internal/templates/`)

**Purpose**: Load and merge modular YAML blueprints based on detected environment

**Main Flow**:
```go
loader := templates.NewLoader(blueprintDir)
assembledTemplates, err := loader.LoadForEnvironment(env)
```

**Blueprint Loading Logic**:
1. Load `laravel/base.yaml` (always)
2. Load version template: `laravel/versions/v{major}.yaml` (Laravel 7-12)
3. Load frontend template: `laravel/frontend/{framework}.yaml` (if detected)
4. Load testing template: `laravel/testing/{framework}.yaml` (if detected)
5. Merge all templates (later templates override earlier ones)

**Template Struct**:
```go
type Template struct {
    Environment      EnvironmentSection
    Conventions      ConventionsSection
    CodeStyle        CodeStyleSection
    Examples         map[string][]string
    Skills           []string
    ProjectStandards ProjectStandards
}
```

**Key Feature**: Version-aware loading supports Laravel 7, 8, 9, 10, 11, 12

### 3. Generator System (`internal/generator/`)

**Purpose**: Generate AI configuration files from assembled templates

**Generators**:

#### ClaudeGenerator (`claude.go` - 213 lines)
- Generates `CLAUDE.md` - AI context file
- Uses `TemplateBuilder` to extract content from blueprints
- **NO hardcoded content** - everything comes from YAML templates
- Sections: Environment, Conventions, Code Style, Testing, Examples, Skills
- Header: `*Auto-generated by DevFlow v1.0.0*`

#### CursorGenerator (`cursor.go`)
- Generates `.cursorrules` for Cursor IDE
- Same adaptive content as Claude
- Cursor-specific format

#### MCPGenerator (`mcp.go`)
- Generates `.claude/settings.json`
- Configures MCP servers:
  - Database MCP (MySQL/PostgreSQL/SQLite)
  - Filesystem MCP (project root access)
  - Memory MCP (context retention)

#### TemplateBuilder (`template_builder.go` - 220 lines)
- Extracts sections from assembled templates
- Methods:
  - `BuildEnvironmentSection()` - Detected stack summary
  - `BuildConventionsSection()` - Laravel/framework conventions
  - `BuildCodeStyleSection()` - PSR-12, formatting rules
  - `BuildExamplesSection(key)` - Code examples for specific features
  - `BuildSkillsSection()` - Available Claude CLI skills
  - `BuildProjectStandardsSection()` - Code quality, git, testing standards

**Constructor Pattern** (Error-Returning):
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
    return &ClaudeGenerator{...}, nil
}
```

### 4. User Interaction (`internal/prompts/`)

**Interactive Mode**:
- Step 1: Agent selection (Claude CLI / Cursor / Both)
- Step 2: Show detected environment in formatted table
- Step 3: Confirmation (Y/n)
- Step 4: Generate files

**Auto Mode** (`--auto` flag):
- Skips all prompts
- Uses detection results directly
- Faster for CI/CD or scripting

---

## Blueprint System

### Blueprint Architecture

**Single Source of Truth**: All content written to user projects comes from YAML blueprints

**Why**: Contributors can improve generated files by editing YAML templates without touching Go code

### Blueprint Schema

```yaml
environment:
  description: "Laravel {version} + {framework}"

conventions:
  laravel:
    - "Use Laravel conventions..."
  frontend:
    - "Use framework conventions..."

code_style:
  psr12:
    - "Follow PSR-12 standard"
  formatting:
    - "Use Laravel Pint for formatting"

examples:
  models:
    - |
      class User extends Model {
          // Example code
      }
  controllers:
    - |
      class UserController extends Controller {
          // Example code
      }

skills:
  - "Laravel command execution"
  - "Database query optimization"

project_standards:
  code_quality:
    - "Write self-documenting code"
  git_workflow:
    - "Write clear commit messages"
  testing:
    - "Maintain test coverage above 70%"
```

### Available Blueprints (13 total)

**Base**: `laravel/base.yaml` - Core Laravel conventions

**Versions** (6):
- `v7.yaml` - Sanctum, HTTP Client, Blade components
- `v8.yaml` - Model factories, job batching, time testing
- `v9.yaml` - PHP 8.0+, enums, anonymous migrations
- `v10.yaml` - Invokable validation rules, Pest integration
- `v11.yaml` - PHP 8.2+, Volt, per-second rate limiting

**Frontend** (5):
- `vue.yaml` - Vue 3 Composition API, reactivity, component patterns
- `react.yaml` - Functional components, hooks, state management
- `inertia.yaml` - Inertia.js SSR patterns, shared data, forms
- `livewire.yaml` - Livewire 3 conventions, wire directives, Alpine integration
- `alpine.yaml` - Alpine.js declarative patterns, x-directives

**Testing** (2):
- `pest.yaml` - Pest syntax, expectations, dataset testing
- `phpunit.yaml` - PHPUnit assertions, test structure

### Contributing to Blueprints

See `CONTRIBUTING.md` (632 lines) for comprehensive guide on:
- Blueprint structure and schema
- Quality standards with good/bad examples
- Testing blueprint changes
- When to update which docs
- PR guidelines

---

## Command Flow

### `devflow init`

**Flags**:
- `--agent` - Specify agent: `claude`, `cursor`, or `both`
- `--auto` - Skip all prompts, use detection
- `--frontend` - Override frontend detection
- `--testing` - Override testing detection

**Execution Flow**:
```
1. Parse flags
2. Detect environment (internal/detector/)
3. Show interactive prompts (unless --auto)
4. Load blueprints (internal/templates/)
5. Generate files (internal/generator/)
   - CLAUDE.md (if agent=claude or both)
   - .claude/settings.json (if agent=claude or both)
   - .cursorrules (if agent=cursor or both)
6. Display success message with next steps
```

**Code Location**: `cmd/devflow/init.go`

---

## Development Conventions

### Code Style

- **Language**: Go 1.21.5
- **CLI Framework**: Cobra
- **YAML Parser**: gopkg.in/yaml.v3
- **Formatting**: `go fmt` (idiomatic Go)
- **Error Handling**: Always return errors, wrap with context
- **Naming**:
  - Exported: `DetectEnvironment`, `NewClaudeGenerator`
  - Unexported: `parseComposerJSON`, `findBlueprintDir`

### Architecture Principles

1. **Template-First**: Never hardcode content that should be in blueprints
2. **Error-Returning Constructors**: Generators return `(generator, error)` to enforce template loading
3. **Separation of Concerns**: Detector, Template Loader, Generator are independent
4. **Fail Fast**: Return errors immediately if blueprints not found
5. **User-Friendly**: Clear messages, formatted tables, emoji indicators

### File Organization

- `cmd/` - CLI commands (user-facing)
- `internal/` - Internal packages (not importable externally)
- `blueprints/` - YAML templates (data, not code)
- `docs/` - Documentation

### Testing Approach

**Manual Testing** (current):
```bash
go build -o devflow
cd /tmp/test-laravel-project
/path/to/devflow init --auto --agent=both
cat CLAUDE.md  # Verify output
```

**Test Project Setup**:
- Create Laravel project with specific version
- Add frontend framework
- Add testing tools
- Run DevFlow and verify generated files match stack

---

## Common Development Tasks

### Adding Support for New Laravel Version

1. **Create version template**: `blueprints/laravel/versions/v{major}.yaml`
2. **Add version-specific features**: Model changes, new facades, etc.
3. **Update loader**: `internal/templates/loader.go` - add case in `loadVersionTemplate()`
4. **Update docs**: README.md supported versions
5. **Test**: Create Laravel project with that version, run DevFlow

### Adding Support for New Frontend Framework

1. **Create frontend template**: `blueprints/laravel/frontend/{framework}.yaml`
2. **Add detection logic**: `internal/detector/frontend.go` - check package.json
3. **Update loader**: `internal/templates/loader.go` - add case in `loadFrontendTemplate()`
4. **Add conventions**: Component structure, state management, routing
5. **Add examples**: Common patterns for that framework
6. **Test**: Laravel + new framework, verify output

### Adding New Generator (e.g., VS Code)

1. **Create generator file**: `internal/generator/vscode.go`
2. **Implement VSCodeGenerator struct** with template builder
3. **Add generation method**: `Generate() error`
4. **Update generator orchestrator**: `internal/generator/generator.go`
5. **Add agent flag**: `--agent=vscode` support in `cmd/devflow/init.go`
6. **Create output format**: `.vscode/settings.json` or similar
7. **Test**: Verify VS Code picks up configuration

### Improving Detection Accuracy

1. **Identify detection issue**: E.g., "Doesn't detect Livewire 2 vs 3"
2. **Update detector**: `internal/detector/{module}.go`
3. **Add version parsing**: Check composer.json or package.json version
4. **Update Environment struct**: Add new field if needed
5. **Update templates**: Create version-specific templates if needed
6. **Test**: Projects with old and new versions

### Updating Generated Content

1. **Find blueprint file**: `blueprints/laravel/{category}/{file}.yaml`
2. **Edit YAML**: Add/update conventions, examples, or skills
3. **Test locally**: Run `devflow init` on sample project
4. **Verify output**: Check `CLAUDE.md` or `.cursorrules` contains changes
5. **Update docs**: If adding new features, update CONTRIBUTING.md
6. **Submit PR**: See CONTRIBUTING.md for guidelines

---

## Key Design Decisions

### Why Blueprint-Based?

**Problem**: Hardcoded content in generators makes it difficult for contributors to improve generated files without knowing Go.

**Solution**: All content lives in YAML blueprints that anyone can edit. Contributors can update conventions, add examples, or improve skills without touching code.

**Implementation**:
- Generators (`claude.go`, `cursor.go`) are now ~200 lines instead of 500+
- `TemplateBuilder` extracts content from templates
- Constructors return errors if templates not found (enforces template usage)

### Why Modular Templates?

**Problem**: Different Laravel versions and framework combinations need different content.

**Solution**: Base template + version template + frontend template + testing template = adaptive output.

**Example**:
- Laravel 10 + Vue + Pest loads: `base.yaml` + `v10.yaml` + `vue.yaml` + `pest.yaml`
- Laravel 11 + Livewire + PHPUnit loads: `base.yaml` + `v11.yaml` + `livewire.yaml` + `phpunit.yaml`

Result: Generated files match the exact detected stack.

### Why Error-Returning Constructors?

**Problem**: Old code had fallback methods that generated content if blueprints missing. This defeated the purpose of templates.

**Solution**: Constructors return errors if blueprints not found:
```go
claudeGen, err := NewClaudeGenerator(env, projectDir)
if err != nil {
    return fmt.Errorf("failed to create generator: %w", err)
}
```

Result: Impossible to accidentally generate content without templates.

---

## Debugging Tips

### Detection Issues

**Problem**: Wrong framework detected

**Debug**:
```go
// Add logging in internal/detector/frontend.go
fmt.Printf("DEBUG: package.json dependencies: %+v\n", deps)
```

**Common Causes**:
- package.json not found → Check file exists
- Dependency not in expected format → Check parsePackageJSON()
- Version parsing incorrect → Check semver extraction

### Template Loading Issues

**Problem**: "Failed to load templates" error

**Debug**:
```go
// Add logging in internal/templates/loader.go
fmt.Printf("DEBUG: Loading template from: %s\n", templatePath)
```

**Common Causes**:
- Blueprint file not found → Check blueprints/ directory structure
- YAML syntax error → Validate YAML with yamllint
- Missing required fields → Check schema in Template struct

### Generated Content Issues

**Problem**: CLAUDE.md missing expected content

**Debug**:
```go
// In internal/generator/template_builder.go
fmt.Printf("DEBUG: Template conventions: %+v\n", tb.template.Conventions)
```

**Common Causes**:
- Template not merged correctly → Check loader merge logic
- Field name mismatch → Check YAML keys match struct tags
- Empty section → Check blueprint has content for that section

---

## Build & Release

### Building Binary

```bash
# Local build
go build -o devflow

# Cross-compile for all platforms
GOOS=darwin GOARCH=amd64 go build -o devflow-darwin-amd64
GOOS=darwin GOARCH=arm64 go build -o devflow-darwin-arm64
GOOS=linux GOARCH=amd64 go build -o devflow-linux-amd64
GOOS=linux GOARCH=arm64 go build -o devflow-linux-arm64
```

### Version Management

**Version Location**: `cmd/devflow/root.go`
```go
Version: "1.0.0",
```

**Display Locations**:
- `cmd/devflow/init.go` - "DevFlow v1.0.0"
- `internal/generator/claude.go` - "*Auto-generated by DevFlow v1.0.0*"
- `internal/generator/cursor.go` - "# Auto-generated by DevFlow v1.0.0"

**When Releasing**:
1. Update version in `cmd/devflow/root.go`
2. Update display messages in `init.go`, `claude.go`, `cursor.go`
3. Update `CHANGELOG.md` with release notes
4. Update `README.md` version badge
5. Rebuild binary
6. Test with `./devflow --version`
7. Create git tag: `git tag -a v1.0.0 -m "Release v1.0.0"`
8. Push tag: `git push origin v1.0.0`

### Release Process

See `docs/development/ready-for-release.md` for complete checklist.

---

## Future Development

### Planned Features (v1.1.0+)

- `devflow update` command - Refresh configurations
- Custom blueprint support - Load from external repos
- Additional MCP servers - Git, Slack, etc.

### Framework Expansion (v2.0.0)

- Node.js/Express detection and blueprints
- Python/Django support
- Ruby on Rails support
- VS Code extension support

---

## Getting Help

- **Issues**: https://github.com/saddamhussain734/devflow-cli/issues
- **Discussions**: https://github.com/saddamhussain734/devflow-cli/discussions
- **Documentation**: `docs/README.md`
- **Contributing**: `CONTRIBUTING.md`

---

## Quick Reference

### Important Files for AI Development

- `cmd/devflow/init.go` - Main command logic
- `internal/detector/detector.go` - Detection orchestration
- `internal/templates/loader.go` - Blueprint loading
- `internal/generator/claude.go` - CLAUDE.md generation
- `internal/generator/template_builder.go` - Template content extraction
- `blueprints/laravel/base.yaml` - Core Laravel conventions

### Common Commands

```bash
# Build
go build -o devflow

# Test on Laravel project
cd /path/to/laravel-project
/path/to/devflow init --auto --agent=both

# Check version
./devflow --version

# Run with debug (add fmt.Printf in code)
./devflow init --auto 2>&1 | tee debug.log
```

---

**Last Updated**: 2025-11-30
**Version**: 1.0.0
**Status**: Production-ready, actively maintained
