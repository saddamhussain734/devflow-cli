# GitHub Repository Setup Guide

This guide will walk you through setting up the DevFlow CLI GitHub repository and creating your first release.

## Step 1: Create GitHub Repository

### Option A: Using GitHub Web Interface

1. Go to https://github.com/new
2. Repository name: `devflow-cli`
3. Description: `Open-source AI developer environment manager - auto-configure Claude CLI, Cursor, and other AI tools`
4. Visibility: **Public**
5. **DO NOT** initialize with README, .gitignore, or license (we already have these)
6. Click "Create repository"

### Option B: Using GitHub CLI (gh)

```bash
# Install gh if you don't have it: brew install gh
gh auth login
gh repo create devflow-cli --public --description "Open-source AI developer environment manager" --source=. --remote=origin --push
```

## Step 2: Push Your Code to GitHub

If you created the repo via web interface, run these commands:

```bash
cd /Users/saddamhussain/Data/Projects/claude/devflow-cli

# Add remote (replace saddamhussain734 with your GitHub username)
git remote add origin https://github.com/saddamhussain734/devflow-cli.git

# Verify remote
git remote -v

# Push code
git push -u origin main
```

## Step 3: Update Repository Settings

### Update install.sh with your username

```bash
# Edit install.sh and replace saddamhussain734 with your actual GitHub username
# Line 9: REPO="saddamhussain734/devflow-cli"
```

### Update CHANGELOG.md

```bash
# Edit CHANGELOG.md and replace saddamhussain734 with your actual GitHub username
# Bottom line: [0.1.0]: https://github.com/saddamhussain734/devflow-cli/releases/tag/v0.1.0
```

### Commit these changes

```bash
git add install.sh CHANGELOG.md
git commit -m "Update repository URLs with GitHub username"
git push
```

## Step 4: Configure Repository Settings on GitHub

1. Go to your repository: `https://github.com/saddamhussain734/devflow-cli`
2. Click **Settings** tab
3. Under **General**:
   - Add topics: `ai`, `developer-tools`, `cli`, `laravel`, `claude`, `automation`, `devtools`
   - Add website (if you have one): `https://devflow.dev` or your docs URL

4. Under **Features**:
   - ✅ Enable Issues
   - ✅ Enable Discussions (optional but recommended for community)

## Step 5: Create Your First Release

### Prepare for release

1. Make sure all your changes are committed and pushed
2. Verify the code builds:

```bash
cd /Users/saddamhussain/Data/Projects/claude/devflow-cli
export PATH="/tmp/go/bin:$PATH"
go build -o devflow .
./devflow --version
```

### Create and push the release tag

```bash
# Create tag
git tag -a v0.1.0 -m "Release v0.1.0 - Initial public release

Features:
- Complete CLI with Laravel blueprint
- Interactive project initialization
- 3 powerful Laravel skills
- MCP server integration
- Comprehensive documentation

This is the first public release of DevFlow CLI.
Ready for beta testing and community feedback."

# Push the tag
git push origin v0.1.0
```

### What happens next

The GitHub Actions workflow will automatically:
1. Build binaries for macOS (Intel & ARM) and Linux (AMD64 & ARM64)
2. Create checksums
3. Create a GitHub release with all binaries attached
4. Add installation instructions to the release notes

**This takes about 2-3 minutes.**

### Monitor the build

1. Go to: `https://github.com/saddamhussain734/devflow-cli/actions`
2. You should see a workflow running for tag `v0.1.0`
3. Click on it to watch the progress
4. When it's done, go to: `https://github.com/saddamhussain734/devflow-cli/releases`
5. You should see release `v0.1.0` with 5 files attached

## Step 6: Test the Installation

Once the release is published, test the install script:

```bash
# Test in a clean environment
cd ~
curl -fsSL https://raw.githubusercontent.com/saddamhussain734/devflow-cli/main/install.sh | sh

# Or manually download
curl -L https://github.com/saddamhussain734/devflow-cli/releases/download/v0.1.0/devflow-darwin-amd64 -o devflow
chmod +x devflow
./devflow --version
```

## Step 7: Update README Badges (Optional)

Add badges to your README.md for a more professional look:

```markdown
# DevFlow CLI

[![Release](https://img.shields.io/github/v/release/saddamhussain734/devflow-cli)](https://github.com/saddamhussain734/devflow-cli/releases)
[![License](https://img.shields.io/github/license/saddamhussain734/devflow-cli)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/saddamhussain734/devflow-cli)](go.mod)
```

## Step 8: Set Up Issue Templates (Optional)

Create `.github/ISSUE_TEMPLATE/bug_report.md`:

```markdown
---
name: Bug report
about: Create a report to help us improve
title: '[BUG] '
labels: bug
assignees: ''
---

**Describe the bug**
A clear description of what the bug is.

**To Reproduce**
Steps to reproduce the behavior:
1. Run command '...'
2. See error

**Expected behavior**
What you expected to happen.

**Environment:**
- OS: [e.g., macOS 14.0, Ubuntu 22.04]
- DevFlow version: [run `devflow --version`]
- Stack: [e.g., Laravel 11]

**Additional context**
Any other context about the problem.
```

## Verification Checklist

Before announcing your release, verify:

- [ ] Repository is public
- [ ] Code is pushed to main branch
- [ ] Release v0.1.0 exists with binaries
- [ ] Install script works
- [ ] All download links use your correct username
- [ ] README is complete and accurate
- [ ] Topics/tags are added to repository
- [ ] License is visible
- [ ] Issues are enabled

## Next Steps After Setup

1. **Test thoroughly**: Try the install script on different machines
2. **Recruit beta testers**: Share with 5 Laravel developers
3. **Gather feedback**: Create a feedback issue or discussion
4. **Prepare for launch**: Write launch posts for HN, Reddit, Twitter
5. **Monitor issues**: Respond to any problems quickly

## Troubleshooting

### GitHub Actions failing?

- Check the Actions tab for error logs
- Common issues:
  - Go version mismatch
  - Permission denied (check GITHUB_TOKEN permissions)
  - Syntax errors in workflow YAML

### Install script not working?

- Verify the release files were uploaded correctly
- Check the download URLs in install.sh match your username
- Test the manual download commands first

### Binary not running?

- Make sure you downloaded the correct platform binary
- Check it's executable: `chmod +x devflow`
- On macOS, you may need to allow it in Security & Privacy settings

## Support

If you encounter issues:
1. Check existing issues: `https://github.com/saddamhussain734/devflow-cli/issues`
2. Create a new issue with details
3. Join discussions: `https://github.com/saddamhussain734/devflow-cli/discussions`

---

**You're ready to share DevFlow with the world!** 🚀
