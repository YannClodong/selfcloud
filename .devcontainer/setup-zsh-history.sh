#!/bin/sh
set -eu

source_line='. /workspaces/selfcloud/.devcontainer/zsh-history.sh'
touch "$HOME/.zshrc"
if ! grep -Fxq "$source_line" "$HOME/.zshrc"; then
  printf '\n%s\n' "$source_line" >> "$HOME/.zshrc"
fi
