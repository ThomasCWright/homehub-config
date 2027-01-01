# Deployment & Build Lessons Learned

## Overview
This document captures build, process management, and deployment practices for Go services on Fedora HomeHub (`192.168.0.119`).

## 1. Preventing Stale Binaries
- **Always check which binary is running** before assuming code changes took effect:
  ```bash
  ps aux | grep homehub-dialysis
  ss -tlnp | grep :8100
  ```
- **Build to `/tmp/` first** for unprivileged smoke testing, then promote to `/opt/homehub/` and restart `systemd`.

## 2. Building Without Elevated Privileges
Build static Go binaries (`CGO_ENABLED=0`) into `/tmp/` first:
```bash
cd /home/thomaswright/homehub-config
# Use ./cmd/<app> when building from the root go.mod (or cd cmd/<app> && go build . if it has a local go.mod)
CGO_ENABLED=0 go build -ldflags="-s -w" -o /tmp/homehub-dialysis ./cmd/dialysis
```

## 3. Debug Logging Discipline
- Temporary `log.Printf` traces may be added when diagnosing runtime state transitions, but **must be removed** before final build and commit.

## 4. Process & Port Management
- When testing a binary in `/tmp/` before `systemd` deployment, stop any running instance cleanly so port `8100` is free:
  ```bash
  sudo systemctl stop homehub-dialysis 2>/dev/null || true
  fuser -k 8100/tcp 2>/dev/null || true
  sleep 2
  ss -tlnp | grep :8100 || echo "Port 8100 free"
  ```

## 5. Acceptance Criteria Verification Matrix
Every endpoint and threshold must be verified against the live process before moving a ticket to `Done`:

| Scenario | Expected Result | Verification Command |
| :--- | :--- | :--- |
| Short session (`RTT < TTT/2`) | `"next_event": "Finish"` | `curl -sf -X POST "http://127.0.0" \| jq .next_event` |
| Long session (`RTT > TTT/2`) | `"next_event": "Half Time"` | `curl -sf -X POST "http://127.0.0" \| jq .next_event` |
| End warning (`RTT <= 900s`) | `"end_warning": true` | `curl -sf http://127.0.0 \| jq .end_warning` |

## 6. Production Installation (`/opt/homehub/` & `systemd`)
Never point `systemd` units at `/tmp/` (wiped on reboot). Once `/tmp/homehub-dialysis` passes all Acceptance Criteria tests, install it into `/opt/homehub/` and restart the service:
```bash
sudo install -o root -g root -m 0755 /tmp/homehub-dialysis /opt/homehub/homehub-dialysis
rm -f /tmp/homehub-dialysis
sudo systemctl daemon-reload
sudo systemctl restart homehub-dialysis
sudo systemctl status homehub-dialysis --no-pager
```

## 7. Git Commit Standards
- Never commit compiled binaries (`*.exe`, `/opt/homehub/*`, `/tmp/*`) or SQLite databases (`*.db`).
- Always include the Vikunja reference (`[<project>#<index>]` or `[done <project>#<index>]`) in commit messages.

## 8. Related Documentation
- `docs/CONSTITUTION.md` — Core governance rules
- `docs/ARCHITECTURE.md` — System architecture
- `docs/VISION.md` — Product vision and goals
