#!/usr/bin/env bash
set -euo pipefail

REPO_DIR="/home/thomaswright/homehub-config"
SCRIPT_PATH="${REPO_DIR}/scripts/refiner-server.py"
ENV_DIR="/etc/homehub"
ENV_FILE="${ENV_DIR}/refiner.env"
SERVICE_FILE="/etc/systemd/system/homehub-refiner.service"

echo "=== Fedora HomeHub Interactive Refiner Setup ==="

# 1. Verify refiner-server.py exists
if [[ ! -f "${SCRIPT_PATH}" ]]; then
    echo "ERROR: ${SCRIPT_PATH} not found."
    echo "Please copy refiner-server.py to ${SCRIPT_PATH} first."
    exit 1
fi

chmod +x "${SCRIPT_PATH}"
mkdir -p "${REPO_DIR}/refiner"

# Ensure SQLite session DB is git-ignored
if [[ -f "${REPO_DIR}/.gitignore" ]]; then
    grep -qxF "refiner/*.db" "${REPO_DIR}/.gitignore" || echo "refiner/*.db" >> "${REPO_DIR}/.gitignore"
else
    echo "refiner/*.db" > "${REPO_DIR}/.gitignore"
fi

# 2. Prompt for Vikunja API token if env file doesn't exist yet
if [[ -f "${ENV_FILE}" ]]; then
    echo "Existing ${ENV_FILE} found; leaving secrets untouched."
else
    read -rsp "Paste your Vikunja API Token (input hidden): " VIKUNJA_TOKEN
    echo ""
    if [[ -z "${VIKUNJA_TOKEN}" ]]; then
        echo "ERROR: Token cannot be empty."
        exit 1
    fi

    sudo mkdir -p "${ENV_DIR}"
    sudo tee "${ENV_FILE}" > /dev/null << EOF
VIKUNJA_URL="http://localhost:3456/api/v1"
VIKUNJA_TOKEN="${VIKUNJA_TOKEN}"

OLLAMA_LOCAL_URL="http://localhost:11434/api/chat"
OLLAMA_LOCAL_MODEL="qwen2.5:7b"
OLLAMA_WIN_URL="http://win-desktop:11434/api/chat"
OLLAMA_WIN_MODEL="qwen2.5:14b"

BUCKET_BACKLOG_NAME="Backlog"
BUCKET_READY_NAME="Ready"
EOF

    sudo chmod 600 "${ENV_FILE}"
    sudo chown thomaswright:thomaswright "${ENV_FILE}"
    echo "Created ${ENV_FILE} (chmod 600)."
fi

# 3. Install and start homehub-refiner.service
sudo tee "${SERVICE_FILE}" > /dev/null << 'EOF'
[Unit]
Description=Fedora HomeHub Interactive Idea Refiner API
After=network-online.target vikunja.service ollama.service
Wants=vikunja.service ollama.service

[Service]
Type=simple
User=thomaswright
WorkingDirectory=/home/thomaswright/homehub-config
EnvironmentFile=/etc/homehub/refiner.env
ExecStart=/usr/bin/python3 /home/thomaswright/homehub-config/scripts/refiner-server.py
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable --now homehub-refiner.service

echo ""
echo "=== Service Status ==="
systemctl is-active homehub-refiner.service

echo ""
echo "=== Next Step: Add this block inside your :80 site in /etc/caddy/Caddyfile ==="
cat << 'EOF'
    handle /refine/api/* {
        reverse_proxy localhost:8099
    }
EOF
echo ""
echo "Then validate and reload Caddy:"
echo "  sudo caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy"
echo "  curl -s http://localhost/refine/api/backlog | python3 -m json.tool"
