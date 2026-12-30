#!/usr/bin/env bash
set -euo pipefail

SRC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OPT_DIR="/opt/homehub"
BIN_NAME="homehub-dialysis"
BIN_PATH="${OPT_DIR}/${BIN_NAME}"
TMP_BIN="/tmp/${BIN_NAME}.new"
SERVICE_NAME="homehub-dialysis.service"

cd "$SRC_DIR"

echo "Building static Go binary (${BIN_NAME})..."
CGO_ENABLED=0 go build -ldflags="-s -w" -o "$TMP_BIN" .

# Clean up any accidental local binary in the git directory
rm -f "${SRC_DIR}/${BIN_NAME}"

sudo mkdir -p "$OPT_DIR"
sudo install -m 0755 "$TMP_BIN" "$BIN_PATH"
rm -f "$TMP_BIN"
sudo restorecon -v "$BIN_PATH"

echo "Restarting ${SERVICE_NAME}..."
sudo systemctl restart "$SERVICE_NAME"
sudo systemctl is-active --quiet "$SERVICE_NAME" && echo "${SERVICE_NAME} is active and running!"

echo "Done! Installed at ${BIN_PATH}"
