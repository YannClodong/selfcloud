#!/bin/bash

chsh -s /bin/zsh vscode
chown -R vscode:vscode \
    /home/vscode/.copilot \
    /home/vscode/.vscode-server \
    /home/vscode/.vscode-server/data \
    /home/vscode/.vscode-server/data/User \
    /home/vscode/.bash-history
chmod 700 \
    /home/vscode/.copilot \
    /home/vscode/.vscode-server/data/User \
    /home/vscode/.bash-history

bash .devcontainer/setup-bash-history.sh
bash .devcontainer/setup-zsh-history.sh