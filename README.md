# DevFlow CLI

**Open-Source AI Developer Environment Manager**

DevFlow is a CLI tool that automates the setup of optimal AI development environments through intent-based configuration and community-driven blueprints.

Transform the complex, fragmented AI tool setup process into a single command that configures everything you need based on your stack, workflow, and intent.

## The Problem

Developers today have access to powerful AI coding assistants (Claude CLI, Cursor, Copilot), but the gap between basic usage and optimized workflows is enormous. Setting up proper context files, skills, MCP connections, and project-specific configurations requires deep knowledge of multiple systems.

**DevFlow solves this** by providing automated, stack-specific configuration that sets up your AI development environment in seconds.

## Features

- **Intent-Based Setup**: Answer a few questions, get a fully configured AI environment
- **Stack-Specific Blueprints**: Optimized configurations for Laravel, Node.js, Python, and more (coming soon)
- **Community-Driven**: Open-source blueprints that evolve with best practices
- **Tool-Agnostic**: Works with Claude CLI, Cursor, and other AI development tools
- **Zero Lock-In**: Generates standard configuration files you can modify freely

## Installation

### Quick Install (macOS/Linux)

```bash
# Coming soon
curl -fsSL https://devflow.dev/install.sh | sh
```

### Build from Source

```bash
# Clone the repository
git clone https://github.com/devflow/cli.git
cd cli

# Build
go build -o devflow .

# Move to PATH (optional)
sudo mv devflow /usr/local/bin/
```

## Quick Start

### Initialize a Laravel Project

```bash
cd your-laravel-project
devflow init
```

The CLI will ask you a few questions and generate:
- `CLAUDE.md` - Comprehensive AI context with coding standards
- `.claude/settings.json` - MCP server configurations
- `.claude/skills/` - Stack-specific AI skills (test generation, migration builder, etc.)
- `.devflow/manifest.json` - Tracks your configuration for updates

### Non-Interactive Mode

```bash
devflow init -s laravel -y
```

### Use a Custom Blueprint

```bash
devflow init -b ./path/to/blueprint.yaml
```

## What Gets Generated?

### CLAUDE.md
The primary context file that tells AI assistants:
- Your coding standards and conventions
- Project structure and architecture
- Behavioral instructions for the AI
- Available skills and capabilities

### .claude/settings.json
Tool configuration including:
- MCP server connections (database access, etc.)
- Memory settings
- Allowed shell commands
- Permission boundaries

### .claude/skills/
Stack-specific skills such as:
- **laravel-test-generator**: Generate comprehensive Pest/PHPUnit tests
- **laravel-migration-builder**: Create migrations from natural language
- **laravel-api-resource**: Scaffold complete API resources with controllers, requests, and tests

### .devflow/manifest.json
Tracks your installed blueprint version and customizations for intelligent updates.

## Available Commands

### `devflow init`
Initialize DevFlow in your project.

```bash
devflow init [flags]

Flags:
  -s, --stack string       Specify stack (laravel, node, python, etc.)
  -b, --blueprint string   Use specific blueprint file
  -y, --yes                Skip interactive prompts and use defaults
```

### `devflow update`
Check for blueprint updates (coming soon).

```bash
devflow update [flags]

Flags:
  -d, --dry-run   Show what would be updated without applying changes
  -f, --force     Force update even if local changes detected
```

### `devflow contribute`
Package your customizations to share with the community (coming soon).

```bash
devflow contribute [flags]

Flags:
  -n, --name string         Blueprint name
  -d, --description string  Blueprint description
  -p, --private             Create private blueprint for team use
```

## Blueprints

### Available Blueprints

#### Laravel API
Comprehensive setup for Laravel API development:
- Laravel 11+ conventions and PSR-12 standards
- Pest/PHPUnit testing guidelines
- API design best practices
- Three powerful skills (test generator, migration builder, API scaffolder)
- Database MCP integration

**More blueprints coming soon:**
- Node.js/Express
- Python/Django
- Ruby on Rails
- Go APIs

### Blueprint Structure

Blueprints are declarative YAML files that define your AI environment:

```yaml
name: laravel-api
version: 1.0.0
description: Optimal Laravel API development environment
stack: php/laravel

requires:
  claude-cli: ">=1.0"

context:
  coding_standards: |
    # Your coding standards here

skills:
  - name: example-skill
    description: What this skill does
    instructions: |
      Detailed instructions for the AI

mcp:
  - name: database
    command: npx
    args:
      - "-y"
      - "@modelcontextprotocol/server-sqlite"
```

## Contributing

DevFlow is open-source and community-driven. Contributions are welcome!

### How to Contribute

1. **Report Issues**: Found a bug or have a feature request? [Open an issue](https://github.com/devflow/cli/issues)

2. **Improve Blueprints**: Submit improvements to existing blueprints via Pull Request

3. **Add New Stacks**: Create blueprints for new frameworks/languages

4. **Improve the CLI**: Enhance the core functionality

### Development Setup

```bash
# Clone the repo
git clone https://github.com/devflow/cli.git
cd cli

# Install dependencies
go mod download

# Build
go build -o devflow .

# Test
./devflow init -s laravel -y
```

## Roadmap

### Phase 1: Foundation (Current)
- ✅ CLI core with Cobra framework
- ✅ Blueprint parser and validator
- ✅ File generator for CLAUDE.md, settings, skills
- ✅ Laravel API blueprint
- ⏳ Distribution (Homebrew, npm wrapper, installers)

### Phase 2: Registry (Next)
- Cloud-hosted blueprint registry
- `devflow update` functionality
- Blueprint versioning and search
- Update notifications

### Phase 3: Community
- Contribution workflow
- Node.js, Python, Django blueprints
- Community maintainers
- Blueprint validation CI/CD

### Phase 4: Teams & Intelligence
- Team blueprint sharing
- Smart suggestions based on usage
- `devflow doctor` for setup auditing
- Private blueprint hosting

## License

MIT License - see [LICENSE](LICENSE) file for details

## Support

- **Documentation**: [docs.devflow.dev](https://docs.devflow.dev) (coming soon)
- **Issues**: [GitHub Issues](https://github.com/devflow/cli/issues)
- **Discussions**: [GitHub Discussions](https://github.com/devflow/cli/discussions)
- **Twitter**: [@devflow_dev](https://twitter.com/devflow_dev) (coming soon)

## Acknowledgments

DevFlow is inspired by the need to make AI development tools accessible to all developers, not just those with the time to master complex configurations.

Special thanks to:
- Anthropic for Claude and the Claude CLI
- The Cursor team for advancing AI-assisted development
- The Laravel community for setting high standards for developer experience

---

**Made with ❤️ for developers who want to focus on building, not configuring.**
