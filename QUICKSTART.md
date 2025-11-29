# DevFlow CLI - Quick Start Guide

## Installation

### From Source (Current Method)

```bash
# Navigate to the devflow-cli directory
cd devflow-cli

# The binary is already built: devflow (3.5MB)
# You can use it directly or move it to your PATH

# Option 1: Use directly
./devflow --help

# Option 2: Move to PATH for global access
sudo cp devflow /usr/local/bin/
devflow --help
```

## Your First DevFlow Project

### Step 1: Navigate to Your Project

```bash
cd your-laravel-project
```

### Step 2: Initialize DevFlow

**Interactive Mode** (recommended for first-time users):
```bash
devflow init
```

You'll be asked:
1. What's your primary stack? → Select "laravel"
2. Continue? → Press Enter (default: yes)

**Quick Mode** (skip all prompts):
```bash
devflow init -s laravel -y
```

### Step 3: Verify the Setup

Check the generated files:
```bash
# View the AI context file
cat CLAUDE.md

# Check Claude CLI settings
cat .claude/settings.json

# List the skills
ls .claude/skills/

# View the manifest
cat .devflow/manifest.json
```

## What Just Happened?

DevFlow created:

1. **CLAUDE.md** - Your AI assistant now knows:
   - Your Laravel coding standards (PSR-12, resource controllers, etc.)
   - Testing practices (Pest for features, PHPUnit for units)
   - API design conventions
   - Project structure
   - How to behave when helping you code

2. **.claude/settings.json** - Configured:
   - Database MCP server (for AI to query your database schema)
   - Memory settings
   - Shell permissions

3. **.claude/skills/** - Three powerful skills:
   - `laravel-test-generator.md` - Generate comprehensive tests
   - `laravel-migration-builder.md` - Create migrations from natural language
   - `laravel-api-resource.md` - Scaffold complete API resources

4. **.devflow/manifest.json** - Tracking:
   - Blueprint name and version
   - Installation timestamp
   - Stack metadata

## Using Your Enhanced AI Environment

Now when you use Claude CLI or Cursor in this project:

### Example 1: Generate Tests
```
You: "Generate tests for the UserController"

Claude will now:
- Use Pest syntax (from CLAUDE.md standards)
- Create feature tests with HTTP assertions
- Include authentication checks
- Test validation scenarios
- Follow the exact format from the laravel-test-generator skill
```

### Example 2: Create Migrations
```
You: "Create a migration for posts table with user relationship"

Claude will now:
- Use proper foreign key constraints
- Add appropriate indexes
- Follow Laravel naming conventions
- Include timestamps
- Use the migration builder skill's best practices
```

### Example 3: Build API Resources
```
You: "Create a complete API resource for posts"

Claude will now generate:
- PostController with RESTful methods
- StorePostRequest and UpdatePostRequest validators
- PostResource transformer
- Complete test suite
- Route definition
```

## Common Commands

```bash
# Initialize DevFlow in current directory
devflow init

# Initialize with specific stack
devflow init -s laravel

# Skip all prompts (use defaults)
devflow init -y

# Use custom blueprint
devflow init -b ./custom-blueprint.yaml

# Show help
devflow --help

# Show version
devflow --version

# Get help for specific command
devflow init --help
```

## Next Steps

1. **Review CLAUDE.md** - Customize the coding standards if needed
2. **Test with your AI tool** - Run Claude CLI or Cursor and see the improvements
3. **Customize skills** - Edit `.claude/skills/*.md` to match your workflow
4. **Share feedback** - Open an issue if you find bugs or have suggestions

## Tips

- **Customize freely**: All generated files are yours to modify
- **Version control**: Commit the generated files (except `.devflow/` if you prefer)
- **Team sharing**: Share CLAUDE.md and skills with your team
- **Updates**: Run `devflow update` to get blueprint improvements (coming soon)

## Troubleshooting

### Blueprint not found
```bash
# Make sure you're running from the devflow-cli directory
# OR specify the full path to the blueprint
devflow init -b /full/path/to/blueprints/laravel-api.yaml
```

### Permission denied
```bash
# Make the binary executable
chmod +x devflow
```

### Wrong stack selected
```bash
# Just run init again - it will overwrite the files
# Or manually delete the generated files first
rm CLAUDE.md
rm -rf .claude .devflow
devflow init
```

## Support

- **Issues**: https://github.com/devflow/cli/issues
- **Discussions**: https://github.com/devflow/cli/discussions

---

Happy coding with your supercharged AI development environment!
