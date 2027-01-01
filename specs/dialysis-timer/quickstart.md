# Quickstart: Dialysis Timer (Build & Deploy)

**Capability**: Dialysis Timer  
**Date**: 2026-12-31  
**Vikunja Ref**: `Meta: HomeHub Governance#7`  

---

## Prerequisites

- Go 1.22+ installed on Fedora HomeHub (`/usr/local/go`)
- Git configured
- Caddy running at `http://192.168.0.119` (port 80)
- Vikunja available at `http://192.168.0.119:3456`

---

## Project Layout

```text
homehub-config/
├── cmd/dialysis/           # Go backend source
│   └── main.go             # Main entry point for homehub-dialysis service
├── dashboard/              # Web root (served by Caddy)
│   ├── index.html          # Main HomeHub dashboard
|   ├── style.css           # Global HomeHub theme variables & base layout
│   └── dialysis/           # Dialysis Timer app directory (regular files, no symlinks)
│       ├── index.html      # Desktop frontend for Dialysis Timer
│       ├── mobile.html     # Mobile-optimized version
|       ├── style.css       # Dialysis-specific timers, banners & touch targets
│       └── api.js          # Shared API client module
├── specs/dialysis-timer/   # Specification artifacts
│   ├── spec.md
│   ├── research.md
│   ├── data-model.md
│   ├── plan.md
│   ├── quickstart.md       # This file
│   └── contracts/          # API contracts (SSE, etc.)
└── scripts/
    └── deploy-dashboard.sh  # Deployment script for static assets
```

---

## Build Backend Go Service

```bash
cd /home/thomaswright/homehub-config/cmd/dialysis

# Cross-compile for x86_64 Linux (Fedora host)
GOOS=linux GOARCH=amd64 go build -o /opt/homehub/homehub-dialysis ./...

# Verify static binary
file /opt/homehub/homehub-dialysis
# Output: /opt/homehub/homehub-dialysis: ELF 64-bit LSB executable, statically linked
```

---

## Deploy Backend Service (systemd)

Create `/etc/systemd/system/homehub-dialysis.service`:

```ini
[Unit]
Description=Dialysis Timer API
After=network.target

[Service]
Type=simple
User=thomaswright
ExecStart=/opt/homehub/homehub-dialysis -configdir /home/thomaswright/homehub-config/dialysis
Restart=on-failure
Environment="HOME=/home/thomaswright"

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
systemctl daemon-reload
systemctl enable homehub-dialysis --now
```

Verify service listening on port 8100:

```bash
ss -tlnp | grep :8100
# Output should show LISTEN 0      511      *:8100      *:*    users:(("homehub-dialysis",pid=...))
```

## Deploy Frontend Static Assets

Deploy the entire `dashboard/` directory recursively (regular files only, no symlinks) via the deployment script:

```bash
~/homehub-config/scripts/deploy-dashboard.sh
```

Or manually:

```bash
sudo rm -f /var/www/homehub/dialysis/index.html /var/www/homehub/dialysis/mobile.html /var/www/homehub/api.js
sudo mkdir -p /var/www/homehub/dialysis
sudo cp -r /home/thomaswright/homehub-config/dashboard/* /var/www/homehub/
sudo restorecon -Rv /var/www/homehub
```

---

## Configure Caddy Reverse Proxy

Edit `/etc/caddy/Caddyfile` (or ensure auto-generated config includes):

```caddy
192.168.0.119 {
    respond /favicon.ico 404 FileNotFound
    reverse_proxy /dialysis/api/* localhost:8100
    root * /var/www/homehub
    file_server
}
```

Reload Caddy to apply config:

```bash
systemctl reload caddy
```

---

## Verify Deployment

### Backend API Health Check

```bash
curl -s http://192.168.0.119/dialysis/api/status | jq .
# Expected: {"status": "idle", "total_seconds": 11700, ...}
```

### Frontend Access

- Desktop browser: `http://192.168.0.119/dialysis/index.html`
- Mobile browser: `http://192.168.0.119/dialysis/mobile.html`

---

## Build & Deploy Checklist

- [x] Backend Go binary compiled statically to `/opt/homehub/homehub-dialysis`
- [x] Systemd service `homehub-dialysis.service` enabled and running on port 8100
- [x] Frontend HTML files copied to `/var/www/homehub/` with SELinux relabeling
- [x] Caddy reverse-proxy configured for `/dialysis/api/*` → `localhost:8100`
- [x] Deployment script integrated (optional)

---

## Troubleshooting

### Service won't start

```bash
journalctl -u homehub-dialysis.service -n 20 --no-pager
# Check for permission errors, missing binary path, or port conflicts
```

### SELinux blocks file access

```bash
restorecon -Rv /var/www/homehub
getsebool -a | grep httpd
# Ensure httpd_unified_content=on if needed (per Constitution v6.4)
```

---

## Related Documents

- [`specs/dialysis-timer/spec.md`](./spec.md) — User stories and acceptance criteria.
- [`specs/dialysis-timer/research.md`](./research.md) — Technical decisions and alternatives.
- [`specs/dialysis-timer/data-model.md`](./data-model.md) — SQLite schema and validation rules.