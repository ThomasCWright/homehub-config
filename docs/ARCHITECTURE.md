# Fedora HomeHub — Living Architecture & Operations Baseline

**Current Baseline:** v6 (Updated: 20 December 2026)  
**Control Plane Host:** `192.168.0.119` (Fedora, 24/7 native systemd, zero-Docker)  
**Compute Worker:** `win-desktop` (Windows 11, on-demand SSH worker)  
**Configuration Repository:** `/home/thomaswright/homehub-config`

---

## 1. System Topology & Service Matrix

| Layer / Role | Service & Port | Paths & Storage | Function & Operational Notes |
| :--- | :--- | :--- | :--- |
| **Unified Entry Point** (Layer 3) | `caddy.service`<br>Port `80` (HTTP) | Web root: `/var/www/homehub`<br>Repo: `~/homehub-config/dashboard/` | Static HTML/CSS/JS dashboard with dynamic `window.location.hostname` links. Synced via `scripts/deploy-dashboard.sh`. |
| **Project Tracker** (Layer 1) | `vikunja.service`<br>Port `3456` | Config: `~/homehub-config/vikunja/config.yml`<br>DB: `~/homehub-config/vikunja/vikunja.db` | Native Go binary in single-file SQLite mode. DB and `files/` are git-ignored and backed up daily at `03:30`. |
| **Task Runner** (Layer 2 — Control) | `olivetin.service`<br>Port `1337` | Binary: `/opt/olivetin/OliveTin`<br>Config: `~/homehub-config/olivetin/config.yaml` | Native Go binary + built webui. Triggers local Fedora maintenance scripts and remote SSH jobs on Windows 11. |
| **Compute Worker** (Layer 2 — Muscle) | Windows 11 `sshd`<br>Alias: `win-desktop` | Key: `~/.ssh/id_ed25519`<br>Win ACL: `C:\ProgramData\ssh\administrators_authorized_keys` | Passwordless OpenSSH execution (`BatchMode yes`, `ConnectTimeout 4`) for GPU/CPU workloads when desktop is awake. |
| **Media & DVR** | Jellyfin (`8096`)<br>NextPVR (`8866`) | EPG: `/recordings/epg.xml`<br>Script: `scripts/export-clean-epg.py` | 7-day UK Freeview (`uk-Waltham`) + IPTV guide and DVR recording stack. |

---

## 2. Service Configuration & Deployment Notes

### 2.1 Caddy Web Server (Port 80)
* **Systemd Sandbox:** Fedora's `caddy.service` enforces `ProtectHome=true`, blocking reads from `/home`. Active web root is `/var/www/homehub` (SELinux type `httpd_sys_content_t`).
* **Deployment Workflow:** Edit `~/homehub-config/dashboard/index.html`, then run `~/homehub-config/scripts/deploy-dashboard.sh` to copy assets and run `restorecon`.

### 2.2 OliveTin Task Runner (Port 1337)
* **Service Unit:** Runs as user `thomaswright` via `/etc/systemd/system/olivetin.service` with `-configdir /home/thomaswright/homehub-config/olivetin`.
* **Configured Actions:**
  * `Refresh & Sanitize EPG Now`
  * `Check EPG & Storage Health`
  * `Check Systemd Timers`
  * `Check Desktop Reachability`
  * `Desktop Worker: Status & Load`
  * `Desktop Worker: List Local Ollama Models`
  * `Desktop Worker: Run Custom Command`

### 2.3 Vikunja Project Tracker (Port 3456)
* **Service Unit:** Installed via official x86_64 RPM; runs natively as `thomaswright` via `/etc/systemd/system/vikunja.service` with `VIKUNJA_CONFIG=/home/thomaswright/homehub-config/vikunja/config.yml`.
* **Security Note:** Ensure `enableregistration: false` is set in `config.yml` once primary admin registration is complete.

### 2.4 Windows 11 Compute Worker (`win-desktop`)
* **Windows Setup:** Native OpenSSH Server enabled (`Automatic`), Fedora's `ed25519` public key registered in `administrators_authorized_keys` (`Administrators:F` and `SYSTEM:F` ACLs).
* **SSH Config (`~/.ssh/config`):** Configured with `BatchMode yes` and `ConnectTimeout 4` so OliveTin actions fail fast when the desktop is asleep.

---

## 3. Daily Automation Schedule (GMT)

| Time (GMT) | Component / Timer | Action & Guardrails |
| :--- | :--- | :--- |
| **02:30** | NextPVR Automatic EPG Update | Scans UK Freeview multiplexes `562 MHz` & `586 MHz` at `120s` per frequency + updates IPTV XMLTV. |
| **03:00** | `export-clean-epg.timer` | Fetches `channel.xmltv.x`, strips illegal XML/C1/replacement chars, escapes raw `&`, verifies `>= 100` programmes, writes `/recordings/epg.xml`. |
| **03:10** | Jellyfin *Refresh Guide* Task | Ingests sanitized `/recordings/epg.xml` (~26,450 programmes) into Jellyfin Live TV. |
| **03:30** | `homehub-backup.timer` | Backs up `~/homehub-config` (dashboard, OliveTin config, systemd units, Vikunja SQLite DB & files). |
| **14:00** | `nextpvr-epg-refresh.timer` | Runs `scripts/refresh-epg.py` (authenticates via PIN `0000` and triggers afternoon guide refresh). |
| **14:10** | `export-clean-epg.timer` | Afternoon XMLTV export and sanitization pass to `/recordings/epg.xml`. |
| **14:15** | Jellyfin *Refresh Guide* Task | Afternoon Jellyfin guide ingestion. |

---

## 4. Quick Recovery Procedures

* **Jellyfin XMLTV Channel Mapping Recovery:** If Jellyfin clears channel-to-XMLTV mappings after an empty guide read, delete `/recordings/epg.xml` under *Dashboard -> Live TV* and re-add `/recordings/epg.xml`. Matching `tvg-id` values between NextPVR's M3U and XMLTV auto-map all channels immediately.
* **Dashboard Redeploy:** Run `~/homehub-config/scripts/deploy-dashboard.sh` whenever files in `dashboard/` are updated.

---

## 5. Change Log

* **v6 (19 Dec 2026):** Deployed 3-layer Control Plane vs. Compute Worker architecture (Caddy port 80 dashboard, native OliveTin port 1337, native Vikunja SQLite port 3456, passwordless OpenSSH dispatch to `win-desktop`).
* **v5 (Dec 2026):** Hardened EPG pipeline (`02:30` DVB scan, `export-clean-epg.timer`, ampersand escaping, `<100` programme guard).
* **v1-v4 (Prior Baseline):** Initial Fedora host setup, NextPVR DVB-T/T2 & IPTV backend, Jellyfin Live TV/DVR, and `03:30` system backups.
