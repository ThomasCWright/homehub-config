#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OPT_DIR="/opt/homehub"
BIN_PATH="${OPT_DIR}/vikunja-sync"
TMP_BIN="/tmp/vikunja-sync.new"

cd "$SRC_DIR"

if [ ! -f go.mod ]; then
  go mod init vikunja-sync
fi

echo "Building static Go binary (CGO_ENABLED=0)..."
CGO_ENABLED=0 go build -ldflags="-s -w" -o "$TMP_BIN" .

sudo mkdir -p "$OPT_DIR"
sudo mv "$TMP_BIN" "$BIN_PATH"
sudo chmod +x "$BIN_PATH"
sudo restorecon -v "$BIN_PATH"


# Keep /usr/local/bin/vikunja-sync symlinked if anything invokes it via PATH
if [ ! -e /usr/local/bin/vikunja-sync ] || [ -L /usr/local/bin/vikunja-sync ]; then
  sudo ln -sfn "$BIN_PATH" /usr/local/bin/vikunja-sync
fi

echo "Restarting vikunja-mcp.service..."
sudo systemctl restart vikunja-mcp.service
sudo systemctl is-active --quiet vikunja-mcp.service && echo "vikunja-mcp.service is running!"
