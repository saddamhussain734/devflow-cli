# Contributing to DevFlow

Thank you for your interest in contributing to DevFlow! This document provides guidelines for contributing to the project.

## How to Contribute

### Reporting Bugs

If you find a bug, please open an issue with:
- A clear, descriptive title
- Steps to reproduce the issue
- Expected behavior vs actual behavior
- Your environment (OS, Go version, etc.)
- Any relevant logs or error messages

### Suggesting Features

Feature suggestions are welcome! Please open an issue with:
- A clear description of the feature
- Why this feature would be useful
- Any implementation ideas you have

### Contributing Code

1. **Fork the repository**
2. **Create a feature branch**: `git checkout -b feature/your-feature-name`
3. **Make your changes**
4. **Test your changes**: Ensure the CLI builds and works as expected
5. **Commit your changes**: Use clear, descriptive commit messages
6. **Push to your fork**: `git push origin feature/your-feature-name`
7. **Open a Pull Request**

### Contributing Blueprints

Blueprints are the heart of DevFlow. To contribute a new blueprint or improve an existing one:

1. **Create or modify a blueprint YAML file** in the `blueprints/` directory
2. **Test the blueprint** by running `devflow init -b blueprints/your-blueprint.yaml`
3. **Verify all generated files** are correct and useful
4. **Document the blueprint** with clear descriptions and instructions
5. **Submit a PR** with your changes

#### Blueprint Guidelines

A good blueprint should:
- Follow the established YAML schema
- Include comprehensive coding standards
- Provide useful, actionable skills
- Configure relevant MCP servers
- Include clear, detailed instructions in skills
- Be well-tested with real projects

### Code Style

- Follow standard Go conventions
- Use `gofmt` to format your code
- Write clear, descriptive variable and function names
- Add comments for complex logic
- Keep functions focused and single-purpose

### Testing

Before submitting a PR:

```bash
# Build the CLI
go build -o devflow .

# Test with the Laravel blueprint
mkdir test-project
cd test-project
../devflow init -s laravel -y

# Verify generated files
cat CLAUDE.md
cat .claude/settings.json
ls .claude/skills/
cat .devflow/manifest.json
```

### Commit Messages

Use clear, descriptive commit messages:

- `feat: Add Node.js blueprint`
- `fix: Resolve blueprint parser error for missing fields`
- `docs: Update README with installation instructions`
- `refactor: Simplify writer module`

## Development Setup

### Prerequisites

- Go 1.21 or higher
- Git

### Setup

```bash
# Clone your fork
git clone https://github.com/saddamhussain734/devflow-cli.git
cd devflow-cli

# Install dependencies
go mod download

# Build
go build -o devflow .

# Run
./devflow --help
```

### Project Structure

```
devflow-cli/
├── cmd/devflow/          # CLI commands (init, update, contribute)
├── internal/
│   ├── blueprint/        # Blueprint parsing logic
│   ├── config/           # Interactive prompts
│   └── writer/           # File generation logic
├── pkg/types/            # Shared types (Blueprint, Manifest, etc.)
├── blueprints/           # Blueprint YAML files
├── main.go               # Entry point
└── README.md
```

## Community

### Code of Conduct

Be respectful, inclusive, and constructive. We're all here to build something useful together.

### Getting Help

- **Questions**: Open a GitHub Discussion
- **Issues**: Check existing issues before opening a new one
- **Pull Requests**: Provide context and explanation for your changes

## Recognition

Contributors will be recognized in:
- The project README
- Release notes
- A dedicated CONTRIBUTORS.md file

## License

By contributing to DevFlow, you agree that your contributions will be licensed under the MIT License.

---

Thank you for helping make AI development tools accessible to all developers!
