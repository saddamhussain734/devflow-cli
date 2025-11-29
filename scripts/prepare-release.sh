#!/bin/bash
set -e

# DevFlow Release Preparation Script
# Usage: ./scripts/prepare-release.sh <version>
# Example: ./scripts/prepare-release.sh 0.1.0

VERSION=$1

if [ -z "$VERSION" ]; then
    echo "Usage: ./scripts/prepare-release.sh <version>"
    echo "Example: ./scripts/prepare-release.sh 0.1.0"
    exit 1
fi

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo "🚀 Preparing DevFlow CLI v$VERSION for release"
echo ""

# Check if we're on main branch
BRANCH=$(git rev-parse --abbrev-ref HEAD)
if [ "$BRANCH" != "main" ]; then
    echo -e "${RED}Error: You must be on the main branch to create a release${NC}"
    echo "Current branch: $BRANCH"
    exit 1
fi

# Check for uncommitted changes
if ! git diff-index --quiet HEAD --; then
    echo -e "${RED}Error: You have uncommitted changes${NC}"
    echo "Please commit or stash your changes before releasing"
    git status --short
    exit 1
fi

# Pull latest changes
echo "Pulling latest changes from origin..."
git pull origin main

# Run tests (build the binary)
echo ""
echo "Building and testing..."
export PATH="/tmp/go/bin:$PATH"
go build -o devflow .

if [ ! -f "./devflow" ]; then
    echo -e "${RED}Error: Build failed${NC}"
    exit 1
fi

# Verify version works
./devflow --version
echo -e "${GREEN}✓ Build successful${NC}"

# Update CHANGELOG
echo ""
echo "Please update CHANGELOG.md with release notes for v$VERSION"
echo "Press Enter when done..."
read -r

# Show current changelog
if command -v bat &> /dev/null; then
    bat CHANGELOG.md
elif command -v less &> /dev/null; then
    less CHANGELOG.md
else
    cat CHANGELOG.md
fi

echo ""
echo "Does the CHANGELOG look correct? (y/n)"
read -r confirm
if [ "$confirm" != "y" ]; then
    echo "Please update CHANGELOG.md and run this script again"
    exit 1
fi

# Commit changelog if changed
if ! git diff-index --quiet HEAD -- CHANGELOG.md; then
    git add CHANGELOG.md
    git commit -m "docs: Update CHANGELOG for v$VERSION"
    echo -e "${GREEN}✓ CHANGELOG committed${NC}"
fi

# Create and push tag
echo ""
echo "Creating release tag v$VERSION..."
git tag -a "v$VERSION" -m "Release v$VERSION

See CHANGELOG.md for details."

echo -e "${GREEN}✓ Tag created${NC}"

echo ""
echo "Pushing tag to origin..."
git push origin "v$VERSION"

echo ""
echo -e "${GREEN}🎉 Release v$VERSION prepared!${NC}"
echo ""
echo "Next steps:"
echo "1. Monitor GitHub Actions: https://github.com/saddamhussain734/devflow-cli/actions"
echo "2. Wait for build to complete (~2-3 minutes)"
echo "3. Check release: https://github.com/saddamhussain734/devflow-cli/releases/tag/v$VERSION"
echo "4. Test the install script"
echo "5. Announce the release!"
echo ""
