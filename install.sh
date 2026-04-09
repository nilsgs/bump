#!/usr/bin/env bash
set -euo pipefail

INSTALL_DIR="$HOME/.bump/bin"
REPO_DIR="$(cd "$(dirname "$0")" && pwd)"
VERSION=$(cat "$REPO_DIR/VERSION")
COMMIT=$(git -C "$REPO_DIR" rev-parse --short HEAD 2>/dev/null || echo "unknown")

echo "Building bump v${VERSION}+${COMMIT}..."
cd "$REPO_DIR/src"
go build -ldflags "-s -w -X bump/cmd.version=${VERSION} -X bump/cmd.commit=${COMMIT}" -o "$REPO_DIR/bump" .

echo "Installing to $INSTALL_DIR..."
mkdir -p "$INSTALL_DIR"
mv "$REPO_DIR/bump" "$INSTALL_DIR/bump"
chmod +x "$INSTALL_DIR/bump"

add_to_path() {
    local profile="$1"
    if [ -f "$profile" ] && grep -q 'bump/bin' "$profile"; then
        return
    fi
    echo '' >> "$profile"
    echo '# bump CLI' >> "$profile"
    echo 'export PATH="$HOME/.bump/bin:$PATH"' >> "$profile"
    echo "Added to $profile"
}

if echo "$PATH" | tr ':' '\n' | grep -q "$INSTALL_DIR"; then
    echo "PATH already contains $INSTALL_DIR"
else
    shell_name="$(basename "${SHELL:-/bin/bash}")"
    case "$shell_name" in
        zsh)  add_to_path "$HOME/.zshrc" ;;
        bash)
            if [ -f "$HOME/.bash_profile" ]; then
                add_to_path "$HOME/.bash_profile"
            else
                add_to_path "$HOME/.bashrc"
            fi
            ;;
        fish)
            fish_conf="$HOME/.config/fish/conf.d/bump.fish"
            if [ ! -f "$fish_conf" ]; then
                mkdir -p "$(dirname "$fish_conf")"
                echo 'fish_add_path $HOME/.bump/bin' > "$fish_conf"
                echo "Added to $fish_conf"
            fi
            ;;
        *)
            echo "Unknown shell '$shell_name'. Add $INSTALL_DIR to your PATH manually."
            ;;
    esac
    echo "Restart your shell or run: export PATH=\"$INSTALL_DIR:\$PATH\""
fi

echo "Done. Run 'bump --help' to get started."
