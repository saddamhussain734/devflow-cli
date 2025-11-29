#!/bin/bash
set -e

# DevFlow CLI Installation Script
# Usage: curl -fsSL https://raw.githubusercontent.com/saddamhussain734/devflow-cli/main/install.sh | sh

REPO="saddamhussain734/devflow-cli"
VERSION="${DEVFLOW_VERSION:-latest}"
INSTALL_DIR="${DEVFLOW_INSTALL_DIR:-/usr/local/bin}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "🚀 DevFlow CLI Installer"
echo ""

# Detect OS and architecture
detect_platform() {
    OS="$(uname -s)"
    ARCH="$(uname -m)"

    case "$OS" in
        Darwin*)
            PLATFORM="darwin"
            ;;
        Linux*)
            PLATFORM="linux"
            ;;
        *)
            echo -e "${RED}Error: Unsupported operating system: $OS${NC}"
            exit 1
            ;;
    esac

    case "$ARCH" in
        x86_64|amd64)
            ARCH="amd64"
            ;;
        arm64|aarch64)
            ARCH="arm64"
            ;;
        *)
            echo -e "${RED}Error: Unsupported architecture: $ARCH${NC}"
            exit 1
            ;;
    esac

    echo "Detected platform: $PLATFORM-$ARCH"
}

# Get latest release version
get_latest_version() {
    if [ "$VERSION" = "latest" ]; then
        VERSION=$(curl -s "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | cut -d'"' -f4)
        if [ -z "$VERSION" ]; then
            echo -e "${RED}Error: Failed to fetch latest version${NC}"
            exit 1
        fi
    fi
    echo "Installing version: $VERSION"
}

# Download and install
install_devflow() {
    BINARY_NAME="devflow-${PLATFORM}-${ARCH}"
    DOWNLOAD_URL="https://github.com/$REPO/releases/download/$VERSION/$BINARY_NAME"

    echo ""
    echo "Downloading from: $DOWNLOAD_URL"

    # Create temp directory
    TMP_DIR=$(mktemp -d)
    trap "rm -rf $TMP_DIR" EXIT

    # Download binary
    if ! curl -fsSL "$DOWNLOAD_URL" -o "$TMP_DIR/devflow"; then
        echo -e "${RED}Error: Failed to download DevFlow binary${NC}"
        echo "URL: $DOWNLOAD_URL"
        exit 1
    fi

    # Make executable
    chmod +x "$TMP_DIR/devflow"

    # Install to directory
    echo ""
    if [ -w "$INSTALL_DIR" ]; then
        mv "$TMP_DIR/devflow" "$INSTALL_DIR/devflow"
    else
        echo "Installing to $INSTALL_DIR requires sudo privileges..."
        sudo mv "$TMP_DIR/devflow" "$INSTALL_DIR/devflow"
    fi

    echo -e "${GREEN}✓ DevFlow installed successfully!${NC}"
}

# Verify installation
verify_installation() {
    if ! command -v devflow &> /dev/null; then
        echo -e "${YELLOW}Warning: devflow not found in PATH${NC}"
        echo "You may need to add $INSTALL_DIR to your PATH"
        echo ""
        echo "Add this to your ~/.bashrc or ~/.zshrc:"
        echo "  export PATH=\"$INSTALL_DIR:\$PATH\""
        return 1
    fi

    echo ""
    echo "Verifying installation..."
    devflow --version

    echo ""
    echo -e "${GREEN}🎉 Installation complete!${NC}"
    echo ""
    echo "Get started:"
    echo "  cd your-laravel-project"
    echo "  devflow init"
    echo ""
    echo "For help:"
    echo "  devflow --help"
    echo ""
    echo "Documentation: https://github.com/$REPO"
}

# Main installation flow
main() {
    detect_platform
    get_latest_version
    install_devflow
    verify_installation
}

main
