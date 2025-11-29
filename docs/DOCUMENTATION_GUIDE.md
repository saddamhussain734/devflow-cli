# Documentation Structure Guide

This guide defines the documentation structure and standards for DevFlow CLI. **Follow this when creating new documentation.**

## Directory Structure

```
docs/
├── README.md                       # Documentation index (you are here)
├── DOCUMENTATION_GUIDE.md          # This file - standards and guidelines
│
├── guides/                         # User-facing documentation
│   ├── quickstart.md              # Getting started (required)
│   ├── installation.md            # Installation methods
│   ├── usage.md                   # Detailed usage examples
│   └── troubleshooting.md         # Common issues and solutions
│
├── development/                    # Developer/maintainer documentation
│   ├── architecture.md            # Technical design
│   ├── github-setup.md            # Repository setup
│   ├── ready-for-release.md       # Release process
│   ├── testing.md                 # Testing guidelines
│   └── contributing-code.md       # Code contribution guide
│
└── blueprints/                     # Blueprint-specific documentation
    ├── laravel.md                 # Laravel blueprint details
    ├── nodejs.md                  # Node.js blueprint (when added)
    ├── python.md                  # Python blueprint (when added)
    └── creating-blueprints.md     # How to create blueprints
```

## File Naming Conventions

### ✅ DO
- Use lowercase with hyphens: `my-guide.md`
- Be descriptive: `github-setup.md`
- Use singular nouns: `blueprint.md` not `blueprints.md` (unless it's about multiple)
- Keep filenames concise: `installation.md` not `how-to-install-devflow.md`

### ❌ DON'T
- Use uppercase or camelCase: `GitHub-Setup.md`, `githubSetup.md`
- Use underscores: `github_setup.md`
- Use spaces: `github setup.md`
- Be vague: `guide.md`, `info.md`

## Document Structure Template

Every documentation file should follow this structure:

```markdown
# Document Title

<!-- Brief description of what this document covers -->
A one-sentence description of this document.

## Table of Contents (for long docs only)

- [Section 1](#section-1)
- [Section 2](#section-2)

## Section 1

Content here with clear headings.

### Subsection

More specific content.

## Examples

Always include examples when relevant:

` ``bash
# Example command
devflow init -s laravel
` ``

## Next Steps

- Related documentation links
- What to read next

---

**Last Updated**: YYYY-MM-DD
```

## Content Guidelines

### Writing Style

**✅ DO:**
- Write in second person: "You can install..." not "One can install..."
- Be concise and direct
- Use active voice: "Run the command" not "The command should be run"
- Include code examples
- Add screenshots/diagrams when helpful (keep < 500KB)
- Link to related documentation
- Update the "Last Updated" date when making changes

**❌ DON'T:**
- Use overly formal language
- Include outdated information
- Assume prior knowledge (or link to explanations)
- Use acronyms without defining them first

### Code Blocks

Always specify the language for syntax highlighting:

````markdown
```bash
devflow init
```

```go
func main() {
    // Go code
}
```

```yaml
name: laravel-api
version: 1.0.0
```
````

### Links

**Internal links** (within docs):
```markdown
[Quickstart Guide](guides/quickstart.md)
[Architecture](development/architecture.md)
```

**Root-level files**:
```markdown
[README](../README.md)
[Contributing](../CONTRIBUTING.md)
```

**External links**:
```markdown
[GitHub](https://github.com/saddamhussain734/devflow-cli)
```

## When to Create New Documentation

### Add to `docs/guides/` when:
- Explaining a user-facing feature
- Providing step-by-step instructions
- Answering "How do I...?" questions
- Writing tutorials or walkthroughs

### Add to `docs/development/` when:
- Documenting internal architecture
- Explaining the codebase structure
- Writing maintainer guides
- Describing release/deployment processes
- Technical design decisions

### Add to `docs/blueprints/` when:
- Documenting a specific blueprint
- Explaining blueprint creation process
- Detailing blueprint customization

## Documentation Checklist

Before committing new documentation:

- [ ] File follows naming conventions
- [ ] Placed in correct directory (guides/ or development/ or blueprints/)
- [ ] Follows the document structure template
- [ ] Includes table of contents (if > 200 lines)
- [ ] Code examples are tested and work
- [ ] All links are valid
- [ ] Spelling and grammar checked
- [ ] Added to docs/README.md index
- [ ] "Last Updated" date is current
- [ ] References to other docs use relative paths

## Maintaining Documentation

### When Code Changes
- Update relevant documentation in the **same PR/commit**
- Add note in PR description: "Docs updated: [file]"
- Review docs/README.md to ensure index is current

### Regular Reviews
- Monthly review of all documentation
- Check for broken links
- Verify code examples still work
- Update screenshots if UI changed
- Archive outdated guides

### Version-Specific Docs
For version-specific documentation:
```markdown
> **Note**: This guide applies to DevFlow v1.0.0+
> For older versions, see [v0.x docs](./legacy/v0.x.md)
```

## Examples of Good Documentation

### Good Title and Description
```markdown
# Installation Guide

Learn how to install DevFlow CLI on macOS, Linux, and Windows.
Multiple installation methods are covered including package managers,
binary downloads, and building from source.
```

### Good Section Structure
```markdown
## Installation

### macOS

#### Using Homebrew
` ``bash
brew install devflow
` ``

#### Manual Download
1. Download the binary
2. Make it executable
3. Move to PATH
```

### Good Example Block
```markdown
## Example: Initialize Laravel Project

Here's how to set up DevFlow in an existing Laravel project:

` ``bash
# Navigate to your project
cd ~/projects/my-laravel-app

# Initialize DevFlow
devflow init -s laravel

# Verify the setup
ls -la .claude/
` ``

This will generate:
- `CLAUDE.md` - AI context
- `.claude/settings.json` - Configuration
- `.claude/skills/` - Laravel skills
```

## Common Mistakes to Avoid

### ❌ Bad: No Context
```markdown
## Installation

Run `devflow install`.
```

### ✅ Good: With Context
```markdown
## Installation

DevFlow CLI can be installed using the install script or by downloading
pre-built binaries. Choose the method that works best for your environment.

### Quick Install (Recommended)

```bash
curl -fsSL https://raw.githubusercontent.com/.../install.sh | sh
```

This script automatically detects your platform and installs the latest version.
```

## Documentation Review Process

1. **Self-review** - Check against this guide
2. **Test** - Verify all commands and examples work
3. **Commit** - Follow commit message format:
   ```
   docs: Add installation guide for Windows

   - Cover installation via Scoop
   - Include manual download instructions
   - Add troubleshooting section
   ```
4. **Update index** - Add to docs/README.md if new file

## Getting Help

- **Questions about documentation**: Open a Discussion
- **Found an error**: Open an Issue or submit a PR
- **Want to contribute docs**: See [CONTRIBUTING.md](../CONTRIBUTING.md)

---

**Remember**: Good documentation is as important as good code. Take time to write clear, helpful docs that future users (and your future self) will appreciate!

**Last Updated**: 2025-11-29
