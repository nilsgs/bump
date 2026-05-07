#!/usr/bin/env bash
set -euo pipefail

repo_dir="$(cd "$(dirname "$0")/.." && pwd)"
install_dir="$HOME/.bump/bin"
artifact="$repo_dir/dist/bump"

if [ ! -f "$artifact" ]; then
  echo "Build artifact not found: $artifact. Run scripts/build.sh first." >&2
  exit 1
fi

echo "Installing to $install_dir..."
mkdir -p "$install_dir"
cp "$artifact" "$install_dir/bump"
chmod +x "$install_dir/bump"
