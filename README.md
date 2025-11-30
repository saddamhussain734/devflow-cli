# DevFlow CLI

> **⚠️ Project Status: Archived**
> This project has been archived as [Laravel Boost](https://github.com/laravel/boost) (official Laravel package) now provides similar functionality with additional runtime MCP tools. DevFlow remains available as a reference implementation and portfolio piece demonstrating intelligent framework detection and template-based configuration generation.

**Adaptive AI Developer Environment Manager**

DevFlow intelligently detects your Laravel project stack and generates optimized configurations for your AI coding agents (Claude CLI, Cursor, and more).

Transform hours of AI tool configuration into a single command with environment-aware setup.

[![License](https://img.shields.io/github/license/saddamhussain734/devflow-cli)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/saddamhussain734/devflow-cli)](go.mod)
[![Version](https://img.shields.io/badge/version-1.0.0-blue)](https://github.com/saddamhussain734/devflow-cli/releases)

## The Problem

Powerful AI coding assistants (Claude CLI, Cursor, GitHub Copilot) require complex setup: context files, skills, MCP connections, and project-specific configurations. Most developers use only 10% of these tools' capabilities due to setup friction.

Worse, generic configurations don't understand your specific stack:
- Laravel 10 vs Laravel 11 have different features
- Pest vs PHPUnit require different testing patterns
- Vue + Inertia vs Livewire need different component structures
- Your AI assistant doesn't know which you use!

**DevFlow solves this** with intelligent detection and adaptive configuration that matches YOUR actual project setup.

## Features

✨ **Intelligent Detection** - Automatically detects:
- Laravel version (7.x - 12.x) with version-specific features
- Frontend framework (Vue, React, Inertia, Livewire, Alpine)
- Testing tools (Pest vs PHPUnit, Vitest vs Jest)
- Code style tools (Laravel Pint, PHP-CS-Fixer)
- Database configuration and more

🎯 **Multi-Agent Support**:
- Generate for Claude CLI (`--agent=claude`)
- Generate for Cursor (`--agent=cursor`)
- Generate for both (`--agent=both`)

🏗️ **Adaptive Generation** - Configurations that match your actual stack:
- Laravel 10 → Laravel 10 conventions (not Laravel 11)
- Pest detected → Pest test examples (not PHPUnit)
- Tailwind CSS → Tailwind best practices (not Bootstrap)

## Quick Start

### Installation

```bash
# macOS/Linux
curl -fsSL https://raw.githubusercontent.com/saddamhussain734/devflow-cli/main/install.sh | sh

# Or download from releases
# https://github.com/saddamhussain734/devflow-cli/releases
```

### Usage

```bash
cd your-laravel-project
devflow init
```

DevFlow will:
1. **Detect** your environment (Laravel version, Vue/React, Pest/PHPUnit, etc.)
2. **Display** what it found for confirmation
3. **Generate** AI configurations that match YOUR stack

## Example Output

```bash
$ devflow init

🚀 DevFlow v1.0.0 - Adaptive AI Environment Setup
================================================

Step 1: Which AI coding agent(s) do you use?
  1. Claude CLI
  2. Cursor
  3. Both (Claude + Cursor)

Your choice: 1

Step 2: Analyzing your project...

🔍 Detected Environment:
┌─────────────────────────────────────────────┐
│ Backend                                     │
├─────────────────────────────────────────────┤
│ Framework:  Laravel 10.48.20                │
│ PHP:        8.2.12                          │
│ Type:       Full-stack                      │
│                                             │
│ Frontend                                    │
├─────────────────────────────────────────────┤
│ Framework:  Inertia.js + Vue.js 3.4.21     │
│ Build Tool: Vite 5.1.0                     │
│ TypeScript: Yes                            │
│                                             │
│ Testing                                     │
├─────────────────────────────────────────────┤
│ Backend:    PHPUnit                        │
│ Frontend:   Vitest                          │
│                                             │
│ Database                                    │
├─────────────────────────────────────────────┤
│ Type:       MySQL                           │
│ Database:   my_app                          │
└─────────────────────────────────────────────┘

Is this correct? [Y/n]: Y

Step 3: Generating adaptive configuration...

✓ Created files:
  - CLAUDE.md (Laravel 10 + Vue + Inertia + TypeScript + PHPUnit)
  - .claude/settings.json (MySQL MCP configured)

✅ DevFlow setup complete!
```

## What Gets Generated?

### For Claude CLI

**CLAUDE.md** - Adaptive AI context that matches your stack:
- Your exact Laravel version conventions (10, 11, 12, etc.)
- Your frontend framework (Vue, React, Inertia, Livewire)
- Your testing framework (Pest or PHPUnit with correct syntax)
- Your styling approach (Tailwind, Bootstrap, or vanilla)
- Your code quality tools (Pint, Larastan levels)

**.claude/settings.json** - MCP server configurations:
- Database MCP (configured for your DB type and database name)
- Filesystem MCP (project root access)
- Memory MCP (context retention)

### For Cursor

**.cursorrules** - AI development rules:
- Same adaptive awareness as Claude
- Cursor-optimized format
- Project-specific guidelines

## Commands

```bash
# Interactive mode with detection
devflow init

# Auto-detect without prompts
devflow init --auto

# Specify AI agent
devflow init --agent=claude
devflow init --agent=cursor
devflow init --agent=both

# Override detection (if needed)
devflow init --frontend=vue --testing=pest
```

## Supported Stacks

### Backend
- ✅ Laravel 7.x, 8.x, 9.x, 10.x, 11.x, 12.x
- ⏳ Other frameworks coming soon

### Frontend
- ✅ Vue.js 2.x & 3.x
- ✅ React
- ✅ Inertia.js (with Vue or React)
- ✅ Livewire
- ✅ Alpine.js
- ✅ Vanilla JavaScript

### Testing
- ✅ Pest
- ✅ PHPUnit
- ✅ Vitest
- ✅ Jest
- ✅ Laravel Dusk
- ✅ Playwright
- ✅ Cypress

### Styling
- ✅ Tailwind CSS
- ✅ Bootstrap
- ✅ Vanilla CSS/SASS

### Build Tools
- ✅ Vite
- ✅ Laravel Mix
- ✅ Webpack

## Documentation

- **[Quickstart Guide](docs/guides/quickstart.md)** - Get started in 5 minutes
- **[Architecture](docs/development/V0.2.0_PLAN.md)** - Technical architecture
- **[Full Documentation](docs/)** - All guides and references
- **[CHANGELOG](CHANGELOG.md)** - Version history
- **[CONTRIBUTING](CONTRIBUTING.md)** - How to contribute

## How It Works

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│   Detect    │────▶│   Analyze    │────▶│  Generate   │
│             │     │              │     │             │
│ • Laravel   │     │ • Match to   │     │ • CLAUDE.md │
│ • Frontend  │     │   templates  │     │ • settings  │
│ • Testing   │     │ • Assemble   │     │ • .cursorrules
│ • Database  │     │   config     │     │             │
│ • Tools     │     │              │     │             │
└─────────────┘     └──────────────┘     └─────────────┘
```

1. **Detection**: Analyzes composer.json, package.json, .env, config files
2. **Template Assembly**: Loads modular blueprints matching your stack
3. **Adaptive Generation**: Creates configs with YOUR project's specifics

## Contributing

We welcome contributions! DevFlow is designed for extensibility:

- **Add framework support**: Create detection logic + templates
- **Improve detection**: Enhance accuracy for edge cases
- **Add AI agents**: Implement new generator (like Copilot)
- **Create blueprints**: YAML templates for different stacks

See **[CONTRIBUTING.md](CONTRIBUTING.md)** for details.

## Roadmap

### ✅ v1.0.0 - Initial Release (Current)
- Intelligent environment detection
- Multi-agent support (Claude + Cursor)
- Adaptive configuration generation
- Version-aware templates (Laravel 7-12)
- Blueprint-based architecture
- Comprehensive testing

### 📋 v1.1.0 - Enhanced Features
- `devflow update` command for refreshing configurations
- Custom blueprint support from external repos
- Additional MCP server configurations

## Technical Highlights (Portfolio)

This project demonstrates several advanced software engineering practices:

### Architecture & Design
- **Modular Detection System**: Separate detectors for Laravel, frontend frameworks, testing tools, databases
- **Template-Based Generation**: YAML blueprints as single source of truth (13 modular templates)
- **Error-Returning Constructors**: Enforces template usage, prevents silent failures
- **Separation of Concerns**: Detector → Loader → Generator pipeline

### Code Quality
- **84% Test Coverage**: Comprehensive test suite with real Laravel project fixtures
- **Clean Codebase**: Removed all dead code, no unused functions
- **Type Safety**: Strongly-typed Go with clear interfaces
- **Documentation**: 623-line CLAUDE.md with full architecture documentation

### Technology Stack
- **Go 1.21.5**: Modern, performant CLI tool
- **Cobra**: Professional CLI framework
- **YAML Templates**: Community-editable blueprints
- **GitHub Actions**: Automated multi-platform builds (macOS Intel/ARM, Linux AMD64/ARM64)

### Development Process
- Intelligent environment detection from multiple sources (composer.json, package.json, .env)
- Adaptive content generation based on detected stack
- Multi-agent support (Claude CLI + Cursor)
- Production-ready with automated builds and releases

## Alternative: Laravel Boost

For active Laravel projects, we recommend using [Laravel Boost](https://github.com/laravel/boost):
```bash
composer require laravel/boost --dev
php artisan boost:install
```

Laravel Boost provides similar detection and configuration generation plus 15+ runtime MCP tools for database queries, Tinker execution, log analysis, and documentation search.

## License

MIT License - see [LICENSE](LICENSE) for details.

## Acknowledgments

Built with ❤️ for developers who want AI assistants that understand their actual stack.

Thanks to:
- [Anthropic](https://www.anthropic.com) for Claude and Claude CLI
- The [Cursor](https://cursor.sh) team for advancing AI-assisted development
- The Laravel community for developer experience excellence

---

**A reference implementation of intelligent framework detection and adaptive configuration generation.**
