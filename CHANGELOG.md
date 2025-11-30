# Changelog

All notable changes to DevFlow will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2025-11-30

### 🎉 Initial Release

DevFlow 1.0.0 is the first stable release of the Adaptive AI Environment Manager for Laravel projects.

### Added

**Core Features:**
- ✨ Intelligent Laravel project detection system
  - Automatic Laravel version detection (7, 8, 9, 10, 11, 12+)
  - PHP version detection
  - Project type detection (full-stack vs API-only)
- 🎯 Frontend framework detection
  - Vue.js 3 support with version detection
  - React support
  - Inertia.js support
  - Laravel Livewire support
  - Alpine.js support
  - Multiple framework detection (e.g., Vue + Inertia + Alpine)
- 🧪 Testing framework detection
  - Pest PHP support
  - PHPUnit support
  - Frontend testing (Vitest, Jest)
- 🗄️ Database detection
  - MySQL support
  - PostgreSQL support
  - SQLite support
- 🛠️ Build tool detection
  - Vite
  - Webpack
  - Laravel Mix
- 📊 Code quality tool detection
  - Laravel Pint
  - PHP-CS-Fixer
  - PHPStan
  - Larastan
  - Psalm

**Multi-Agent Support:**
- 🤖 Claude CLI configuration generation
  - CLAUDE.md with adaptive context
  - .claude/settings.json with MCP servers
- 🔮 Cursor IDE configuration generation
  - .cursorrules with project-specific rules
- 🎨 Simultaneous multi-agent setup

**Blueprint System:**
- 📋 Modular YAML-based blueprint templates
- 🔄 Template merging based on detected environment
- 📚 Comprehensive Laravel blueprints
  - Base conventions (all versions)
  - Version-specific features (v7-v12)
  - Frontend framework conventions (Vue, React, Inertia, Livewire, Alpine)
  - Testing framework conventions (Pest, PHPUnit)
- 🎯 Template-driven content generation (single source of truth)
- ✍️ Easy contribution - update YAML files without touching code

**Generated Content:**
- Laravel best practices and conventions
- Framework-specific patterns and examples
- Code quality standards
- Security guidelines
- Performance optimization tips
- AI skills and prompts for code generation
- MCP server configurations
- Project-specific coding standards

**CLI Commands:**
- `devflow init` - Initialize AI environment for current project
  - `--auto` - Skip prompts, use auto-detection
  - `--agent` - Specify agent (claude, cursor, both)
- `devflow --version` - Show version information
- `devflow --help` - Show help documentation

**Documentation:**
- 📖 Comprehensive README with quick start guide
- 🤝 Detailed CONTRIBUTING.md for blueprint contributions
- 📚 Quick start guide in docs/guides/
- 🏗️ Architecture documentation

**Blueprints Included:**
- `blueprints/laravel/base.yaml` - Core Laravel conventions
- `blueprints/laravel/versions/v7.yaml` - Laravel 7 features
- `blueprints/laravel/versions/v8.yaml` - Laravel 8 features
- `blueprints/laravel/versions/v9.yaml` - Laravel 9 features
- `blueprints/laravel/versions/v10.yaml` - Laravel 10 features
- `blueprints/laravel/versions/v11.yaml` - Laravel 11+ features
- `blueprints/laravel/frontend/vue.yaml` - Vue.js conventions
- `blueprints/laravel/frontend/react.yaml` - React conventions
- `blueprints/laravel/frontend/inertia.yaml` - Inertia.js conventions
- `blueprints/laravel/frontend/livewire.yaml` - Livewire conventions
- `blueprints/laravel/frontend/alpine.yaml` - Alpine.js conventions
- `blueprints/laravel/testing/pest.yaml` - Pest testing conventions
- `blueprints/laravel/testing/phpunit.yaml` - PHPUnit testing conventions

### Technical Details

**Architecture:**
- Go 1.21.5+
- Cobra CLI framework
- YAML v3 for blueprint parsing
- Modular detection system
- Template-based generation (no hardcoded content)

**Test Coverage:**
- 10 comprehensive tests covering detection and generation
- All tests passing
- Tested with real Laravel projects

**Supported Environments:**
- Laravel 7.x through 12.x
- PHP 7.2.5 through 8.3
- Vue.js 2.x and 3.x
- React 16.x through 18.x
- Inertia.js 1.x
- Livewire 2.x and 3.x
- Alpine.js 2.x and 3.x

### Contributors

Thank you to all contributors who made v1.0.0 possible!

---

## Future Roadmap

Planned for future releases:
- Support for more frameworks (Next.js, Nuxt.js, Remix)
- `devflow update` command for refreshing configurations
- Custom blueprint support from external repos
- VS Code extension support
- Support for other PHP frameworks (Symfony, CakePHP)
- CI/CD integration examples
- Docker configuration generation

---

## Installation

```bash
# Download latest release from GitHub
curl -L https://github.com/anthropics/devflow-cli/releases/latest/download/devflow-$(uname -s)-$(uname -m).tar.gz | tar xz

# Or use install script
curl -fsSL https://raw.githubusercontent.com/anthropics/devflow-cli/main/install.sh | bash
```

## Upgrading

Since this is the first release, no upgrade path is needed. Future versions will include upgrade documentation.

---

For more information, visit https://github.com/anthropics/devflow-cli
