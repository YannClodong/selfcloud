#!/bin/sh
set -eu

source_line='. /workspaces/selfcloud/.devcontainer/bash-history.sh'
if ! grep -Fxq "$source_line" "$HOME/.bashrc"; then
  printf '\n%s\n' "$source_line" >> "$HOME/.bashrc"
fi
