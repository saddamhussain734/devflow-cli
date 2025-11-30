# DevFlow CLI Documentation

Welcome to the DevFlow CLI documentation! DevFlow v1.0.0 brings intelligent detection and adaptive configuration for your Laravel projects.

## 🚀 Key Features

- **Intelligent Detection**: Automatically detects Laravel version, frontend frameworks, testing tools, and more
- **Multi-Agent Support**: Generate for Claude CLI, Cursor, or both
- **Adaptive Configuration**: Get configs that match YOUR actual stack, not generic templates
- **Blueprint-Based Architecture**: All generated content comes from modular YAML templates

## 📚 Documentation Structure

### For Users

#### Getting Started
- **[Quickstart Guide](guides/quickstart.md)** - Get up and running in 5 minutes
  - Installation methods (from releases or source)
  - Interactive vs auto mode
  - Understanding detection
  - Generated files explained
  - Common workflows and troubleshooting

### For Contributors

#### Development
- **[Architecture](development/architecture.md)** - Technical overview and design decisions
  - System components
  - Project structure
  - Code organization
  - Technology stack

- **[GitHub Setup](development/github-setup.md)** - Setting up the repository
  - Creating the GitHub repository
  - Configuring settings
  - Setting up Actions
  - Issue templates

- **[Release Process](development/ready-for-release.md)** - How to create releases
  - Pre-release checklist
  - Release automation
  - Publishing to GitHub
  - Post-release steps

- **[Technical Architecture](development/V0.2.0_PLAN.md)** - System design and architecture
  - Detection system design
  - Multi-agent support
  - Adaptive template system
  - Blueprint architecture

### Blueprints
- **[Laravel Blueprint](blueprints/laravel.md)** - Laravel API configuration details _(coming soon)_
- **Node.js Blueprint** _(coming soon)_
- **Python/Django Blueprint** _(coming soon)_

## 🔗 Quick Links

### Main Documentation Files (Root Level)
- [README.md](../README.md) - Project overview and features
- [CONTRIBUTING.md](../CONTRIBUTING.md) - How to contribute
- [CHANGELOG.md](../CHANGELOG.md) - Version history
- [LICENSE](../LICENSE) - MIT License

### External Resources
- [GitHub Repository](https://github.com/saddamhussain734/devflow-cli)
- [Issue Tracker](https://github.com/saddamhussain734/devflow-cli/issues)
- [Discussions](https://github.com/saddamhussain734/devflow-cli/discussions)

## 📝 Documentation Guidelines

When creating new documentation:

### File Naming
- Use lowercase with hyphens: `my-new-guide.md`
- Be descriptive but concise: `installation.md` not `how-to-install.md`

### Directory Organization
```
docs/
├── README.md                    # This file - documentation hub
├── guides/                      # User-facing guides
│   ├── quickstart.md           # Getting started
│   ├── installation.md         # Installation methods
│   └── usage.md                # Usage examples
├── development/                 # Developer/maintainer docs
│   ├── architecture.md         # Technical details
│   ├── github-setup.md         # Repository setup
│   └── ready-for-release.md    # Release process
└── blueprints/                  # Blueprint-specific docs
    ├── laravel.md              # Laravel blueprint
    ├── nodejs.md               # Node.js blueprint
    └── python.md               # Python blueprint
```

### Content Structure
Each documentation file should include:
1. **Title** (h1)
2. **Brief overview** (what this doc covers)
3. **Table of contents** (for longer docs)
4. **Main content** with clear headings
5. **Next steps or related docs** at the end

### Writing Style
- **Be concise**: Get to the point quickly
- **Use examples**: Show, don't just tell
- **Add code blocks**: Use proper syntax highlighting
- **Include screenshots**: When helpful (keep them small)
- **Link between docs**: Help users navigate
- **Keep it current**: Update docs when code changes

## 🤝 Contributing to Documentation

Documentation improvements are always welcome!

### How to Contribute
1. Identify gaps or outdated content
2. Fork the repository
3. Make your changes
4. Submit a pull request

### Documentation Review Checklist
- [ ] Spelling and grammar checked
- [ ] Code examples tested
- [ ] Links work correctly
- [ ] Follows the style guide
- [ ] Added to this index if new file

## 📖 Need Help?

- **Questions**: Open a [Discussion](https://github.com/saddamhussain734/devflow-cli/discussions)
- **Bugs in docs**: Open an [Issue](https://github.com/saddamhussain734/devflow-cli/issues)
- **Suggestions**: We'd love to hear them!

---

**Last Updated**: 2025-11-30
