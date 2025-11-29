# DevFlow CLI

**Open-Source AI Developer Environment Manager**

DevFlow automates the setup of optimal AI development environments through intent-based configuration and community-driven blueprints.

Transform hours of AI tool configuration into a single command.

[![License](https://img.shields.io/github/license/saddamhussain734/devflow-cli)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/saddamhussain734/devflow-cli)](go.mod)

## The Problem

Powerful AI coding assistants (Claude CLI, Cursor, Copilot) require complex setup: context files, skills, MCP connections, and project-specific configurations. Most developers use only 10% of these tools' capabilities due to setup friction.

**DevFlow solves this** with automated, stack-specific configuration that sets up your AI environment in seconds.

## Features

- ✨ **One-Command Setup**: `devflow init` configures everything
- 🎯 **Stack-Specific**: Optimized for Laravel (Node.js, Python coming soon)
- 🤝 **Community-Driven**: Open-source blueprints that evolve
- 🔧 **Tool-Agnostic**: Works with Claude CLI, Cursor, and more
- 🚀 **Zero Lock-In**: Standard config files you control

## Quick Start

### Installation

```bash
# macOS/Linux (coming soon)
curl -fsSL https://raw.githubusercontent.com/saddamhussain734/devflow-cli/main/install.sh | sh
```

Or [build from source](docs/guides/quickstart.md#installation).

### Usage

```bash
cd your-laravel-project
devflow init
```

That's it! DevFlow creates:
- `CLAUDE.md` - AI context with coding standards
- `.claude/settings.json` - MCP server configurations
- `.claude/skills/` - Stack-specific AI skills
- `.devflow/manifest.json` - Installation tracking

**[→ Full Quickstart Guide](docs/guides/quickstart.md)**

## What Gets Generated?

### For Laravel Projects

**CLAUDE.md** - Comprehensive AI context:
- Laravel 11+ conventions and PSR-12 standards
- Testing practices (Pest for features, PHPUnit for units)
- API design best practices
- Project structure and behavioral guidelines

**.claude/skills/** - Three powerful skills:
- `laravel-test-generator` - Generate comprehensive tests
- `laravel-migration-builder` - Create migrations from natural language
- `laravel-api-resource` - Scaffold complete API resources

**.claude/settings.json** - MCP integration:
- Database MCP for schema access
- Shell permissions
- Memory settings

## Documentation

- **[Quickstart Guide](docs/guides/quickstart.md)** - Get started in 5 minutes
- **[Full Documentation](docs/)** - All guides and references
- **[CHANGELOG](CHANGELOG.md)** - Version history
- **[CONTRIBUTING](CONTRIBUTING.md)** - How to contribute

## Commands

```bash
# Initialize project (interactive)
devflow init

# Initialize with specific stack
devflow init -s laravel

# Skip prompts, use defaults
devflow init -y

# Use custom blueprint
devflow init -b ./custom-blueprint.yaml

# Check for updates (coming soon)
devflow update

# Package customizations (coming soon)
devflow contribute
```

## Available Blueprints

- ✅ **Laravel API** - Complete Laravel development setup
- ⏳ **Node.js/Express** - Coming soon
- ⏳ **Python/Django** - Coming soon
- ⏳ **Ruby on Rails** - Coming soon

Want a blueprint for your stack? [Open an issue](https://github.com/saddamhussain734/devflow-cli/issues)!

## Contributing

We welcome contributions! Please see:
- **[Contributing Guide](CONTRIBUTING.md)** - How to contribute
- **[Architecture Docs](docs/development/architecture.md)** - Technical details
- **[Development Setup](docs/development/github-setup.md)** - For maintainers

## Roadmap

### ✅ Phase 1: Foundation (Current)
- CLI with Cobra framework
- Laravel API blueprint
- Blueprint parser and validator
- File generation system

### 🔄 Phase 2: Registry (Next)
- Cloud-hosted blueprint registry
- `devflow update` functionality
- Blueprint versioning

### 📋 Phase 3: Community
- More stack blueprints (Node.js, Python, Django)
- Community contribution workflow
- Blueprint validation CI/CD

### 🎯 Phase 4: Teams & Intelligence
- Team blueprint sharing
- Smart suggestions
- `devflow doctor` for auditing

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support & Community

- **[Issues](https://github.com/saddamhussain734/devflow-cli/issues)** - Bug reports and feature requests
- **[Discussions](https://github.com/saddamhussain734/devflow-cli/discussions)** - Questions and ideas
- **[Documentation](docs/)** - Guides and references

## Acknowledgments

Built with ❤️ for developers who want to focus on building, not configuring.

Thanks to:
- [Anthropic](https://www.anthropic.com) for Claude and Claude CLI
- The [Cursor](https://cursor.sh) team for advancing AI-assisted development
- The Laravel community for developer experience excellence

---

**Made by developers, for developers.**
