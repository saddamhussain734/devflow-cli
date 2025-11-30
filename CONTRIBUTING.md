# Contributing to DevFlow

Thank you for your interest in contributing to DevFlow! This guide will help you understand how to contribute effectively.

## Table of Contents

- [Quick Start](#quick-start)
- [Contributing Blueprints](#contributing-blueprints)
- [Contributing Code](#contributing-code)
- [Documentation Updates](#documentation-updates)
- [Development Setup](#development-setup)
- [Testing Guidelines](#testing-guidelines)

---

## Quick Start

The easiest and most impactful way to contribute is by **improving blueprints**. Blueprints are YAML files that define all the content generated in user projects.

**What can you update without touching Go code:**
- Laravel conventions and best practices
- Code examples and patterns
- AI skills and prompts
- Project standards
- MCP server configurations
- Framework-specific guidelines

---

## Contributing Blueprints

### Blueprint Structure

DevFlow uses a modular blueprint system in `blueprints/laravel/`:

```
blueprints/laravel/
├── base.yaml                    # Core Laravel conventions (all versions)
├── versions/
│   ├── v7.yaml                 # Laravel 7 specific features
│   ├── v8.yaml                 # Laravel 8 specific features
│   ├── v9.yaml                 # Laravel 9 specific features
│   ├── v10.yaml                # Laravel 10 specific features
│   └── v11.yaml                # Laravel 11+ specific features
├── frontend/
│   ├── vue.yaml                # Vue.js conventions
│   ├── react.yaml              # React conventions
│   ├── inertia.yaml            # Inertia.js conventions
│   ├── livewire.yaml           # Livewire conventions
│   └── alpine.yaml             # Alpine.js conventions
└── testing/
    ├── pest.yaml               # Pest testing framework
    └── phpunit.yaml            # PHPUnit testing framework
```

### What Each Blueprint Contains

Every blueprint YAML file can include:

```yaml
name: blueprint-name
version: 1.0.0
description: Clear description of what this blueprint covers
category: backend|frontend|testing|version
framework: laravel|vue|react|etc

# Core principles (optional)
principles:
  - name: "Principle Name"
    description: "Brief explanation"

# Coding conventions (optional)
conventions:
  category_name:
    - "Convention 1"
    - "Convention 2"

# Code style guidelines (optional)
code_style:
  - "Style guideline 1"
  - "Style guideline 2"

# Security best practices (optional)
security:
  - "Security practice 1"
  - "Security practice 2"

# Performance guidelines (optional)
performance:
  - "Performance tip 1"
  - "Performance tip 2"

# Code examples (optional)
examples:
  example_name:
    description: "What this example demonstrates"
    code: |
      // Your code example here
      function example() {
          return 'example';
      }

# AI skills/prompts (optional)
skills:
  - name: "skill-name"
    description: "What this skill does"
    prompt: |
      Detailed instructions for AI on how to:
      1. Step one
      2. Step two
      3. Step three

# MCP servers (optional, usually in base.yaml)
mcp_servers:
  server_name:
    description: "What this server provides"
    command: "npx"
    args: ["-y", "@modelcontextprotocol/server-name"]

# Project standards (optional, usually in base.yaml)
project_standards:
  code_quality:
    - "Quality standard 1"
  git_workflow:
    - "Git practice 1"
  testing:
    - "Testing standard 1"

# Version-specific notes (optional, for version blueprints)
notes:
  - "Important note 1"
  - "Important note 2"
```

### How to Contribute a Blueprint

#### 1. Choose What to Update

**Updating Existing Blueprints:**
- Found better Laravel conventions? Update `base.yaml`
- Laravel 12 released? Add version-specific features to `v11.yaml` or create `v12.yaml`
- Better Vue patterns? Update `frontend/vue.yaml`
- New testing best practices? Update `testing/pest.yaml` or `testing/phpunit.yaml`

**Adding New Blueprints:**
- New Laravel version? Create `versions/vX.yaml`
- New framework support? Create `frontend/framework-name.yaml`
- Need to add support in `internal/templates/loader.go` (see Code Contributions)

#### 2. Edit the Blueprint YAML

```bash
# Clone your fork
git clone https://github.com/YOUR-USERNAME/devflow-cli.git
cd devflow-cli

# Create a feature branch
git checkout -b improve-laravel-conventions

# Edit the blueprint
vim blueprints/laravel/base.yaml

# Or add a new blueprint
vim blueprints/laravel/versions/v12.yaml
```

#### 3. Test Your Changes

```bash
# Build DevFlow
go build -o devflow

# Create a test Laravel project
cd /path/to/test-laravel-project

# Run DevFlow init to test blueprint loading
/path/to/devflow-cli/devflow init

# Check generated files
cat CLAUDE.md              # Should contain your updated conventions
cat .cursorrules           # Should reflect your changes
cat .claude/settings.json  # Should have correct MCP servers

# Verify all sections are present and correctly formatted
```

#### 4. Verify Generated Content

**Check that your changes appear in:**
- `CLAUDE.md` - Main AI context file
- `.cursorrules` - Cursor IDE rules
- `.claude/settings.json` - MCP server configurations

**Ensure:**
- ✅ All markdown formatting is correct
- ✅ Code examples are properly indented
- ✅ YAML syntax is valid (use a YAML linter)
- ✅ No typos or grammatical errors
- ✅ Examples are tested and work
- ✅ Content is helpful and actionable

#### 5. Update Documentation (if needed)

If you're adding a **new blueprint** (not just updating existing ones):

**Update `README.md`:**
```markdown
### Supported Stacks
- Laravel 7-12
- Vue.js 3 ← Add if new
- React ← Add if new
- Your new framework ← Add here
```

**Update `docs/guides/quickstart.md`:**
Add examples of what gets detected for your new framework.

**Update `CHANGELOG.md`:**
```markdown
## [Unreleased]
### Added
- Support for [Your Framework] with comprehensive conventions and examples
```

#### 6. Submit Pull Request

```bash
# Commit your changes
git add blueprints/laravel/your-file.yaml
git commit -m "feat: improve Laravel validation conventions in base blueprint"

# Or for new blueprints
git commit -m "feat: add Svelte frontend blueprint with conventions and examples"

# Push to your fork
git push origin improve-laravel-conventions

# Open PR on GitHub
```

**In your PR description, include:**
- What blueprint(s) you modified
- Why the changes are beneficial
- Whether you tested the changes
- Screenshots of generated files (optional but helpful)

### Blueprint Contribution Guidelines

#### Quality Standards

✅ **DO:**
- Use clear, concise language
- Provide real, tested code examples
- Include comments in code examples
- Follow existing blueprint structure
- Add helpful AI prompts in skills section
- Keep conventions actionable and specific
- Use proper YAML syntax and indentation

❌ **DON'T:**
- Add untested code examples
- Include opinionated preferences without consensus
- Copy-paste code without understanding it
- Add conventions that conflict with Laravel docs
- Use complex jargon without explanation
- Add overly verbose descriptions

#### Code Examples Best Practices

**Good Example:**
```yaml
examples:
  service_pattern:
    description: "Service class for business logic separation"
    code: |
      <?php

      namespace App\Services;

      use App\Models\User;

      class UserService
      {
          public function createUser(array $data): User
          {
              // Validate data
              // Create user
              // Send welcome email
              return User::create($data);
          }
      }
```

**Bad Example:**
```yaml
examples:
  bad_example:
    description: "Example"  # Too vague
    code: |
      // Code without context or explanation
      $x = new Thing();
```

#### AI Skills Best Practices

**Good Skill:**
```yaml
skills:
  - name: "migration-builder"
    description: "Generate Laravel migrations with proper schema"
    prompt: |
      When creating a migration:
      1. Use descriptive migration names (create_users_table, add_email_to_users)
      2. Include proper column types and modifiers
      3. Add indexes for foreign keys and frequently queried columns
      4. Include timestamps() by default
      5. Add foreign key constraints when appropriate
      6. Include both up() and down() methods
```

**Bad Skill:**
```yaml
skills:
  - name: "make-migration"
    description: "Make migration"  # Too vague
    prompt: "Create a migration"   # Not actionable
```

---

## Contributing Code

### When to Modify Go Code

You only need to modify Go code when:
- Adding support for a **new framework detection** (edit `internal/detector/`)
- Adding a **new blueprint file** that needs loader support (edit `internal/templates/loader.go`)
- Fixing bugs in detection or generation logic
- Adding new CLI commands or features

### Code Contribution Process

1. **Fork the repository**
2. **Create a feature branch**: `git checkout -b feature/your-feature`
3. **Make your changes** following Go best practices
4. **Run tests**: `go test ./...`
5. **Build and test**: `go build -o devflow`
6. **Update documentation** if needed
7. **Commit**: Use conventional commits (feat:, fix:, docs:, etc.)
8. **Push and create PR**

### Code Style Guidelines

- Follow standard Go conventions
- Use `gofmt` to format code
- Write clear, descriptive names
- Add comments for complex logic
- Keep functions focused and single-purpose
- Handle errors properly
- Write tests for new functionality

### Adding New Framework Detection

If adding detection for a new framework (e.g., Svelte, Angular):

1. **Update detector** (`internal/detector/frontend.go`):
```go
// Add detection logic
if _, ok := allDeps["svelte"]; ok {
    stack.Framework = "svelte"
    stack.Frameworks = append(stack.Frameworks, "svelte")
}
```

2. **Update template loader** (`internal/templates/loader.go`):
```go
case "svelte":
    templatePath = "laravel/frontend/svelte.yaml"
```

3. **Create blueprint** (`blueprints/laravel/frontend/svelte.yaml`)

4. **Update tests** to verify detection works

---

## Documentation Updates

### When to Update Documentation

Update documentation when you:
- Add a new blueprint or framework support
- Change CLI behavior or commands
- Add new features or capabilities
- Fix significant bugs

### Documentation Files

**README.md** - Update when:
- Adding new framework support
- Changing installation instructions
- Updating feature list
- Modifying quick start guide

**CHANGELOG.md** - Always update when:
- Adding new features
- Fixing bugs
- Making breaking changes
- Releasing new versions

**docs/guides/quickstart.md** - Update when:
- Changing how DevFlow is used
- Adding new workflows
- Updating examples

**docs/development/V0.X.0_PLAN.md** - Create when:
- Planning a new version
- Documenting architecture decisions

### Documentation Style

- Use clear, simple language
- Include code examples
- Add screenshots where helpful
- Keep formatting consistent
- Use proper markdown syntax
- Test all commands and examples

---

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Local Setup

```bash
# Clone your fork
git clone https://github.com/YOUR-USERNAME/devflow-cli.git
cd devflow-cli

# Install dependencies
go mod download

# Build
go build -o devflow

# Run
./devflow --help

# Test with a Laravel project
cd /path/to/laravel-project
/path/to/devflow-cli/devflow init
```

### Project Structure

```
devflow-cli/
├── blueprints/           # Blueprint YAML files (MOST CONTRIBUTIONS HERE)
│   └── laravel/
│       ├── base.yaml
│       ├── versions/
│       ├── frontend/
│       └── testing/
├── cmd/devflow/          # CLI commands
├── internal/
│   ├── detector/        # Laravel project detection
│   ├── generator/       # File generation logic
│   └── templates/       # Blueprint loading and merging
├── docs/                # Documentation
└── main.go
```

---

## Testing Guidelines

### Testing Blueprint Changes

```bash
# 1. Build DevFlow
go build -o devflow

# 2. Create/use a test Laravel project
cd test-laravel-project

# 3. Run DevFlow
../devflow init

# 4. Verify generated files
cat CLAUDE.md
cat .cursorrules
cat .claude/settings.json

# 5. Check for:
- All your changes appear correctly
- Markdown formatting is proper
- Code examples are properly formatted
- No YAML parsing errors
```

### Testing Code Changes

```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./internal/detector/...
go test ./internal/generator/...
go test ./internal/templates/...

# Run tests with coverage
go test ./... -cover

# Run tests verbosely
go test ./... -v
```

### Manual Testing Checklist

Before submitting a PR:

- [ ] Blueprint YAML is valid (no syntax errors)
- [ ] Generated CLAUDE.md contains your changes
- [ ] Generated .cursorrules reflects updates
- [ ] Code examples are tested and work
- [ ] No typos or formatting issues
- [ ] Documentation updated (if applicable)
- [ ] Tests pass (`go test ./...`)
- [ ] Build succeeds (`go build`)

---

## Commit Message Guidelines

Use conventional commit format:

- `feat: add Svelte blueprint with comprehensive examples`
- `fix: correct TypeScript detection in frontend detector`
- `docs: update README with new framework support`
- `refactor: simplify template merging logic`
- `test: add tests for Laravel 12 detection`
- `chore: update dependencies`

---

## Pull Request Guidelines

### PR Title Format

- `feat(blueprints): improve Laravel validation conventions`
- `fix(detector): correct React version detection`
- `docs(readme): add Svelte to supported frameworks`

### PR Description Template

```markdown
## Description
Brief description of what this PR does.

## Type of Change
- [ ] Blueprint improvement
- [ ] New blueprint
- [ ] Bug fix
- [ ] New feature
- [ ] Documentation update

## Changes Made
- Updated base.yaml with better validation patterns
- Added examples for Form Requests
- Improved AI prompts for validation skills

## Testing Done
- [x] Built DevFlow locally
- [x] Tested with Laravel 10 project
- [x] Verified CLAUDE.md generation
- [x] Checked .cursorrules output

## Screenshots (if applicable)
[Add screenshots of generated files]

## Checklist
- [x] YAML syntax is valid
- [x] Code examples are tested
- [x] Documentation updated (if needed)
- [x] Tests pass
```

---

## Community

### Getting Help

- **Questions**: Open a [GitHub Discussion](https://github.com/anthropics/devflow-cli/discussions)
- **Bugs**: Open an [Issue](https://github.com/anthropics/devflow-cli/issues)
- **Features**: Open an Issue with feature request template

### Code of Conduct

- Be respectful and inclusive
- Welcome newcomers
- Give constructive feedback
- Focus on the code, not the person
- Help others learn and grow

---

## Recognition

Contributors are recognized in:
- README.md Contributors section
- CHANGELOG.md release notes
- GitHub contributors page

---

## Questions?

If you're unsure about anything:
1. Check existing blueprints for examples
2. Look at recent PRs for reference
3. Open a discussion to ask questions
4. Start small - improve existing blueprints first

**Thank you for helping make DevFlow better!** 🎉
