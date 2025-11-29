# Changelog

All notable changes to DevFlow CLI will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2025-11-27

### Added
- Initial release of DevFlow CLI
- `devflow init` command for project initialization
- Interactive and non-interactive modes (with `-y` flag)
- Laravel API blueprint (v1.0.0) with comprehensive configuration
- Three Laravel skills:
  - `laravel-test-generator`: Generate Pest/PHPUnit tests
  - `laravel-migration-builder`: Create migrations from natural language
  - `laravel-api-resource`: Scaffold complete API resources
- Blueprint parser with YAML validation
- File generators for:
  - CLAUDE.md (AI context and coding standards)
  - .claude/settings.json (MCP server configurations)
  - .claude/skills/ (Individual skill files)
  - .devflow/manifest.json (Installation tracking)
- Database MCP server integration for Laravel
- Comprehensive documentation:
  - README.md with features and usage
  - QUICKSTART.md with step-by-step guide
  - CONTRIBUTING.md with contribution guidelines
  - PROJECT_SUMMARY.md with technical details
- MIT License
- Multi-platform build support (macOS Intel/ARM, Linux AMD64/ARM64)

### Technical Details
- Built with Go 1.21.5
- Cobra framework for CLI
- YAML v3 for blueprint parsing
- Modular architecture with separate packages for blueprint, config, writer, types

[0.1.0]: https://github.com/saddamhussain734/devflow-cli/releases/tag/v0.1.0
