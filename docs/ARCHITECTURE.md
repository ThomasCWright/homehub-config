# Fedora HomeHub — Living Architecture & Operations Baseline

**Current Baseline:** v6.4 (Updated: 22 December 2026)  
**Control Plane Host:** `192.168.0.119` — Minisforum UM890 Pro (Fedora, 24/7 native systemd, zero-Docker, living room next to TV)  
**Compute Worker:** `win-desktop` (Windows 11, on-demand SSH worker)  
**Configuration Repository:** `/home/thomaswright/homehub-config`

---

## 1. Host Hardware Specifications

| Node | Component | Specification & Operational Notes |
| :--- | :--- | :--- |
| **Fedora HomeHub**<br>(`192.168.0.119`) | **Chassis / Model** | **Minisforum UM890 Pro** Mini PC (Cold Wave 2.2 cooling, ~7–9W idle, living room beside TV) |
| **Fedora HomeHub** | **CPU** | AMD Ryzen 9 PRO 8945HS (8 Cores / 16 Threads, Zen 4, up to 5.2 GHz, 16 MB L3 cache) |
| **Fedora HomeHub** | **Memory (RAM)** | 32 GB DDR5-5600 dual-channel (`29 GiB` usable, `~25 GiB` available; `8.0 GiB` swap; expandable to 96 GB) |
| **Fedora HomeHub** | **Integrated GPU** | AMD Radeon 780M Graphics (RDNA 3, 12 CUs, up to 2800 MHz — supports VAAPI/Vulkan/ROCm media & local AI) |
| **Fedora HomeHub** | **Audio & Mic I/O** | AMD Radeon HD Audio (HDMI), AMD Audio Coprocessor (rev 63), Ryzen HD Audio, front `3.5mm` combo jack + built-in `DMIC` |
| **Fedora HomeHub** | **Expansion & Ports** | 2x `2.5GbE` RJ45, Wi-Fi 6E / BT 5.3, 2x `USB4` (40Gbps), 4x `USB 3.2 Gen 2 Type-A`, `HDMI 2.1`, `DP 1.4`, `OCuLink` |
| **Fedora HomeHub** | **Storage** | 814 GiB LUKS-encrypted NVMe (`/` and `/recordings`, `~765 GiB` free; 2x M.2 2280 PCIe 4.0 slots) |
| **Windows Worker**<br>(`win-desktop` / `DAW`) | **Hardware** | Windows 11 workstation (`RTX 4070 SUPER 12 GB VRAM`, native Ollama on port `11434` running `qwen2.5:14b` & `qwen2.5-coder:14b`) |

---

## 2. System Topology & Service Matrix

| Layer / Role | Service & Port | Paths & Storage | Function & Operational Notes |
| :--- | :--- | :--- | :--- |
| **Unified Entry Point** (Layer 3) | `caddy.service`<br>Port `80` (HTTP) | Web root: `/var/www/homehub`<br>Repo: `~/homehub-config/dashboard/` | Static HTML/CSS/JS dashboard with dynamic `window.location.hostname` links. Synced via `scripts/deploy-dashboard.sh`. |
| **Project Tracker** (Layer 1) | `vikunja.service`<br>Port `3456` | Config: `~/homehub-config/vikunja/config.yml`<br>DB: `~/homehub-config/vikunja/vikunja.db` | Native Go binary in single-file SQLite mode. DB and `files/` are git-ignored and backed up daily at `03:30`. |
| **Task Runner** (Layer 2 — Control) | `olivetin.service`<br>Port `1337` | Binary: `/opt/olivetin/OliveTin`<br>Config: `~/homehub-config/olivetin/config.yaml` | Native Go binary + built webui. Triggers local Fedora maintenance scripts and remote SSH jobs on Windows 11. |
| **Compute Worker** (Layer 2 — Muscle) | Windows 11 `sshd`<br>Alias: `win-desktop` | Key: `~/.ssh/id_ed25519`<br>Win ACL: `C:\ProgramData\ssh\administrators_authorized_keys` | Passwordless OpenSSH execution (`BatchMode yes`, `ConnectTimeout 4`) for GPU/CPU workloads when desktop is awake. |
| **Media & DVR** | Jellyfin (`8096`)<br>NextPVR (`8866`) | EPG: `/recordings/epg.xml`<br>Script: `scripts/export-clean-epg.py` | 7-day UK Freeview (`uk-Waltham`) + IPTV guide and DVR recording stack. |
| **Ollama (Tier 1 LLM)** | `ollama.service`<br>Port `11434` (localhost) | Binary: `/usr/local/bin/ollama`<br>Drop-in: `/etc/systemd/system/ollama.service.d/vulkan.conf` | Native Linux binary with `OLLAMA_VULKAN=1` + `OLLAMA_IGPU_ENABLE=1` (Mesa RADV on Radeon 780M, `qwen2.5:7b` @ 100% GPU, `30m` keep-alive). |
| **HomeHub Idea Refiner** | `homehub-refiner.service`<br>Port `8099` (via Caddy `/refine/api/*`) | Binary: `/opt/homehub/homehub-refiner`<br>Source: `cmd/refiner/main.go`<br>DB: `~/homehub-config/refiner/sessions.db`<br>Env: `/etc/homehub/refiner.env` | Static Go binary (`modernc.org/sqlite`) with live SSE token streaming (`/refine/api/session/stream`), `qwen2.5:3b` fast interactive turns, and `qwen2.5:7b` / `14b` spec synthesis. |
| **Dialysis Timer** | `homehub-dialysis.service`<br>Port `8100` (via Caddy `/dialysis/api/*`) | Binary: `/opt/homehub/homehub-dialysis`<br>Source: `cmd/dialysis/main.go`<br>DB: `~/homehub-config/dialysis/dialysis.db` | Static Go binary (`modernc.org/sqlite`) with live status updates, start, pause, resume, and reset controls. |

---

## 3. Service Configuration & Deployment Notes

### 3.1 Caddy Web Server (Port 80)
* **Systemd Sandbox:** Fedora's `caddy.service` enforces `ProtectHome=true`, blocking reads from `/home`. Active web root is `/var/www/homehub` (SELinux type `httpd_sys_content_t`).
* **Deployment & Routing:** Edit files in `~/homehub-config/dashboard/` (`index.html`, `refine.html`, `dialysis/index.html`), then run `~/homehub-config/scripts/deploy-dashboard.sh` to copy assets to `/var/www/homehub` and run `restorecon`. Caddy also reverse-proxies `/refine/api/*` to `localhost:8099` (`homehub-refiner.service`) and `/dialysis/api/*` to `localhost:8100` (`homehub-dialysis.service`).

### 3.2 OliveTin Task Runner (Port 1337)
* **Service Unit:** Runs as user `thomaswright` via `/etc/systemd/system/olivetin.service` with `-configdir /home/thomaswright/homehub-config/olivetin`.
* **Configured Actions:**
  * `Refresh & Sanitize EPG Now`
  * `Check EPG & Storage Health`
  * `Check Systemd Timers`
  * `Check Desktop Reachability`
  * `Desktop Worker: Status & Load`
  * `Desktop Worker: List Local Ollama Models`
  * `Desktop Worker: Run Custom Command`

### 3.3 Vikunja Project Tracker (Port 3456)
* **Service Unit:** Installed via official x86_64 RPM; runs natively as `thomaswright` via `/etc/systemd/system/vikunja.service` with `VIKUNJA_CONFIG=/home/thomaswright/homehub-config/vikunja/config.yml`.
* **Security Note:** Ensure `enableregistration: false` is set in `config.yml` once primary admin registration is complete.

### 3.4 Windows 11 Compute Worker (`win-desktop`)
* **Windows Setup:** Native OpenSSH Server enabled (`Automatic`), Fedora's `ed25519` public key registered in `administrators_authorized_keys` (`Administrators:F` and `SYSTEM:F` ACLs).
* **SSH Config (`~/.ssh/config`):** Configured with `BatchMode yes` and `ConnectTimeout 4` so OliveTin actions fail fast when the desktop is asleep.

### 3.5 Git-to-Vikunja Hook (`.git/hooks/post-commit`)
* **Automated Vikunja Sync (`/opt/homehub/vikunja-sync`):**
  * Static Go binary compiled from `cmd/vikunja-sync/main.go` (`CGO_ENABLED=0`, standard library only), invoked by `.git/hooks/post-commit`.
  * Commits referencing `[project#index]` automatically log the short commit hash, subject, and modified files to the Vikunja task and advance the card to `Verify & Document` (or `Done` when tagged `[done project#index]`).

---

## 4. Daily Automation Schedule (GMT)

| Time (GMT) | Component / Timer | Action & Guardrails |
| :--- | :--- | :--- |
| **02:30** | NextPVR Automatic EPG Update | Scans UK Freeview multiplexes `562 MHz` & `586 MHz` at `120s` per frequency + updates IPTV XMLTV. |
| **03:00** | `export-clean-epg.timer` | Fetches `channel.xmltv.x`, strips illegal XML/C1/replacement chars, escapes raw `&`, verifies `>= 100` programmes, writes `/recordings/epg.xml`. |
| **03:10** | Jellyfin *Refresh Guide* Task | Ingests sanitized `/recordings/epg.xml` (~26,450 programmes) into Jellyfin Live TV. |
| **03:30** | `homehub-backup.timer` | Runs `scripts/nightly-backup.sh`: commits config changes to Git and hot-backups NextPVR, Jellyfin, Vikunja (`vikunja.db`), Refiner (`refiner/sessions.db` + `refiner.env`), and Dialysis (`dialysis.db`) to `/mnt/media/backups/homehub`. |
| **14:00** | `nextpvr-epg-refresh.timer` | Runs `scripts/refresh-epg.py` (authenticates via PIN `0000` and triggers afternoon guide refresh). |
| **14:10** | `export-clean-epg.timer` | Afternoon XMLTV export and sanitization pass to `/recordings/epg.xml`. |
| **14:15** | Jellyfin *Refresh Guide* Task | Afternoon Jellyfin guide ingestion. |

---

## 5. Quick Recovery Procedures

* **Jellyfin XMLTV Channel Mapping Recovery:** If Jellyfin clears channel-to-XMLTV mappings after an empty guide read, delete `/recordings/epg.xml` under *Dashboard -> Live TV* and re-add `/recordings/epg.xml`. Matching `tvg-id` values between NextPVR's M3U and XMLTV auto-map all channels immediately.
* **Dashboard Redeploy:** Run `~/homehub-config/scripts/deploy-dashboard.sh` whenever files in `dashboard/` are updated.

---

## 6. Change Log
* **v6.4 (22 Dec 2026):** Replaced Python Idea Refiner with static Go binary (`/opt/homehub/homehub-refiner`, `cmd/refiner/main.go`, `modernc.org/sqlite`) adding live SSE token streaming (`/refine/api/session/stream`) and `qwen2.5:3b` fast chat turns. Added Dialysis Timer (`homehub-dialysis.service`, `cmd/dialysis/main.go`, `modernc.org/sqlite`) with live status updates, start, pause, resume, and reset controls.
* **v6.3 (21 Dec 2026):** Deployed native Ollama (`ollama.service`, Vulkan RADV on Radeon 780M), interactive Idea Refiner (`homehub-refiner.service` + `dashboard/refine.html`), and Git `post-commit` Vikunja sync (`scripts/post-commit-vikunja.py`).
* **v6.2 (20 Dec 2026):** Identified control plane chassis as **Minisforum UM890 Pro** (dual 2.5GbE, USB4, HDMI 2.1, OCuLink, built-in DMIC + USB audio I/O).
* **v6.1 (20 Dec 2026):** Added Host Hardware Specifications (AMD Ryzen 9 PRO 8945HS, 32 GB DDR5 / 29 GiB usable, Radeon 780M, 814 GiB LUKS NVMe, living-room placement).
* **v6 (19 Dec 2026):** Deployed 3-layer Control Plane vs. Compute Worker architecture (Caddy port 80 dashboard, native OliveTin port 1337, native Vikunja SQLite port 3456, passwordless OpenSSH dispatch to `win-desktop`).
* **v5 (Dec 2026):** Hardened EPG pipeline (`02:30` DVB scan, `export-clean-epg.timer`, ampersand escaping, `<100` programme guard).
* **v1-v4 (Prior Baseline):** Initial Fedora host setup, NextPVR DVB-T/T2 & IPTV backend, Jellyfin Live TV/DVR, and `03:30` system backups.

---

## Local AI & Spec-Driven Workflow Update (v6.5)

### Compute Nodes
- **Tier 1 (Always-On Control Plane):** Fedora (`192.168.0.119`, Ryzen 9 PRO 8945HS / Radeon 780M) running native `ollama.service` bound to `0.0.0.0:11434` (`qwen2.5:7b`, `qwen2.5:3b`, `qwen2.5-coder:3b`).
- **Tier 2 (On-Demand Heavy Worker):** `DAW` (`win-desktop`, RTX 4070 SUPER 12 GB VRAM) running native Ollama on port `11434` (`qwen2.5:14b` for Spec Kit Agent planning, `qwen2.5-coder:14b` for code edits).

### Spec Kit & Bi-Directional Vikunja Sync (`vikunja-sync`)
- **Zero-Python Spec Kit:** `.specify/` (templates, Bash scripts, `memory/constitution.md`) paired with `.continue/prompts/` (`specify`, `clarify`, `plan`, `tasks`, `implement`) and `.continue/rules/homehub-constitution.md` inside VS Code Continue.
- **Static Go CLI (`/opt/homehub/vikunja-sync`):** Compiled from `cmd/vikunja-sync/main.go` (`CGO_ENABLED=0`, standard library only), replacing the legacy `scripts/post-commit-vikunja.py` script.
  - `vikunja-sync commit`: Invoked by `.git/hooks/post-commit`; parses composite `[project#index]` and `[done project#index]` tags to append commit summaries and move Vikunja Kanban cards (`Verify & Document` or `Done`).
  - `vikunja-sync pull <project#index>` / `push <project#index> <bucket> [comment]` / `board`: Keeps Vikunja Kanban columns and Spec Kit slash commands synced bi-directionally.
