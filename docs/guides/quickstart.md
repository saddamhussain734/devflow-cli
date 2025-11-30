# DevFlow CLI - Quick Start Guide

Get started with DevFlow in 5 minutes and transform your AI development environment.

## Installation

### From Releases (Recommended)

```bash
# macOS/Linux
curl -fsSL https://raw.githubusercontent.com/saddamhussain734/devflow-cli/main/install.sh | sh

# Or download directly from GitHub releases
# https://github.com/saddamhussain734/devflow-cli/releases
```

### From Source

```bash
# Clone the repository
git clone https://github.com/saddamhussain734/devflow-cli.git
cd devflow-cli

# Build
go build -o devflow

# Install globally
sudo mv devflow /usr/local/bin/

# Verify installation
devflow --version
# Output: devflow version 1.0.0
```

## Your First DevFlow Project

### Step 1: Navigate to Your Laravel Project

```bash
cd your-laravel-project
```

**Important**: DevFlow needs to be run from the root of your Laravel project (where `composer.json` is located).

### Step 2: Initialize DevFlow

**Interactive Mode** (Recommended - Shows detection):

```bash
devflow init
```

You'll see:

```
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
│ Framework:  Vue.js 3.4.21                   │
│ Build Tool: Vite 5.1.0                      │
│ TypeScript: Yes                             │
│                                             │
│ Testing                                     │
├─────────────────────────────────────────────┤
│ Backend:    Pest                            │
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
  - CLAUDE.md
  - .claude/settings.json

✅ DevFlow setup complete!
```

**Auto Mode** (No prompts - uses detection):

```bash
devflow init --auto
```

**Specify Agent**:

```bash
# For Claude CLI only
devflow init --agent=claude

# For Cursor only
devflow init --agent=cursor

# For both
devflow init --agent=both
```

### Step 3: Verify the Setup

Check the generated files:

```bash
# View the AI context file
cat CLAUDE.md

# Check MCP server configuration
cat .claude/settings.json

# If you chose Cursor
cat .cursorrules
```

### Step 4: Start Using Your AI Assistant

**For Claude CLI:**

```bash
# Start Claude CLI in your project
claude

# Try a command based on your detected stack
# Example: "Create a new User model with factory and migration"
# Claude now knows you're using Laravel 10, Pest, Vue, etc.
```

**For Cursor:**

```bash
# Open project in Cursor
cursor .

# Cursor will automatically use .cursorrules
# Ask it to generate code matching your stack
```

## Understanding Generated Files

### CLAUDE.md

Your AI assistant's context file. Contains:

- **Environment section**: Your detected stack
- **Laravel conventions**: Version-specific (e.g., Laravel 10 features)
- **Frontend guidelines**: Framework-specific (Vue Composition API, React hooks, etc.)
- **Testing patterns**: Your framework's syntax (Pest vs PHPUnit)
- **Code examples**: Matching your actual tools

Example for Laravel 10 + Vue + Pest:

```markdown
## Environment

- Backend: Laravel 10.48.20 (PHP 8.2.12)
- Frontend: Vue.js 3.4.21
- Build Tool: Vite 5.1.0
- TypeScript: Yes
- Testing: Pest

## Testing with Pest

```php
it('creates a new user', function () {
    $user = User::factory()->create();

    expect($user)->toBeInstanceOf(User::class);
});
```
```

### .claude/settings.json

MCP server configurations:

```json
{
  "mcpServers": {
    "database": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-postgres", "postgres://..."]
    },
    "filesystem": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-filesystem", "."]
    },
    "memory": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-memory"]
    }
  }
}
```

### .cursorrules (if generated)

Cursor-specific AI rules matching your stack.

## Common Workflows

### Updating Configuration

If you change your stack (e.g., add Pest, switch to Tailwind):

```bash
# Re-run init to regenerate with new detection
devflow init --auto
```

### Override Detection

If detection is incorrect:

```bash
# Override specific detections
devflow init --frontend=react --testing=phpunit

# Or edit generated files manually
```

### Generate for Multiple Agents

```bash
# Generate for both Claude and Cursor
devflow init --agent=both

# Creates:
# - CLAUDE.md
# - .claude/settings.json
# - .cursorrules
```

## What DevFlow Detects

### Backend
- Laravel version (7.x through 12.x)
- PHP version
- Full-stack vs API-only
- Laravel Volt (11+)

### Frontend
- Vue.js (2.x or 3.x)
- React
- Inertia.js
- Livewire
- Alpine.js
- TypeScript
- Build tools (Vite, Webpack, Mix)

### Testing
- Backend: Pest or PHPUnit
- Frontend: Vitest or Jest
- E2E: Dusk, Playwright, Cypress

### Styling
- Tailwind CSS
- Bootstrap
- SASS/PostCSS

### Database
- MySQL, PostgreSQL, SQLite
- Database name
- Seeders and factories

### Tools
- Laravel Pint or PHP-CS-Fixer
- Larastan or PHPStan
- Queue and cache drivers

## Troubleshooting

### Detection Issues

**Problem**: Wrong Laravel version detected

**Solution**: Check `composer.lock` exists and has exact version. DevFlow reads from `composer.lock` for accuracy.

**Problem**: Frontend framework not detected

**Solution**: Ensure `package.json` exists with dependencies. Run `npm install` if needed.

### Generated Files

**Problem**: CLAUDE.md shows wrong testing framework

**Solution**:
```bash
# Check what was detected
devflow init --auto  # Will show detection results

# Override if needed
devflow init --testing=pest
```

### Missing Features

**Problem**: My Laravel version not supported

**Solution**: DevFlow supports Laravel 7-12. For older versions, it uses Laravel 10 conventions as fallback.

## Next Steps

1. **Review CLAUDE.md** - Understand what your AI assistant knows
2. **Try Claude CLI** - Ask it to generate code matching your stack
3. **Customize** - Edit generated files if needed
4. **Share feedback** - Help improve detection at [GitHub Issues](https://github.com/saddamhussain734/devflow-cli/issues)

## Advanced Usage

### Custom Blueprints (Coming Soon)

```bash
# Use custom blueprint template
devflow init --blueprint=./my-custom-blueprint.yaml
```

### Team Sharing (Coming Soon)

```bash
# Export your configuration
devflow export > team-config.yaml

# Team members can import
devflow init --config=team-config.yaml
```

## Getting Help

- **[GitHub Issues](https://github.com/saddamhussain734/devflow-cli/issues)** - Bug reports
- **[Discussions](https://github.com/saddamhussain734/devflow-cli/discussions)** - Questions
- **[Documentation](../)** - Full docs

---

**Ready to supercharge your AI development workflow!** 🚀
