# HomeHub Media & DVR Server (`192.168.0.119`)

Configuration repository and disaster-recovery documentation for the **Minisforum UM890 Pro** home media/DVR server running **Fedora Linux** (SELinux enforcing).

---

## 1. Hardware & Network Overview

| Component | Details |
| :--- | :--- |
| **Host Machine** | Minisforum UM890 Pro (`192.168.0.119`) |
| **OS & User** | Fedora Linux (SELinux enabled) — primary user `thomaswright` (`UID/GID 1000`) |
| **TV Tuner** | Hauppauge WinTV-dualHD USB dual DVB-T/T2 (`/dev/dvb/adapter0` & `adapter1`) |
| **Transmitter** | **uk-Waltham** (East Midlands) — post-700MHz-clearance frequencies: `538`, `554`, `562`, `578`, `586` (DVB-T2), `602` MHz |
| **Primary Client** | LG Smart TV (webOS) running native Jellyfin app |

### Firewall Rules (`firewalld`)

| Port / Protocol | Service | Purpose |
| :--- | :--- | :--- |
| `8096/tcp` | Jellyfin | Web UI & LG webOS client streaming |
| `8866/tcp` | NextPVR | Web UI, EPG API & live TV backend |
| `16891/udp` | NextPVR | Local network device discovery |

---

## 2. Active Services & Storage Paths

### Jellyfin (Podman Quadlet via systemd)
* **Image:** `lscr.io/linuxserver/jellyfin:latest` (`Network=host`, `/dev/dri` hardware transcoding)
* **Quadlet Unit:** `/etc/containers/systemd/jellyfin.container`
* **Config & DBs:** `/home/thomaswright/.config/jellyfin`
* **Mounts:** `/mnt/media:/media` and `/recordings:/recordings:z`

### NextPVR (Docker Container `nextpvr`)
* **Config & DB (`npvr.db3`):** `/home/thomaswright/nextpvr/config`
* **Shared DVR Storage:** `/recordings`
* **Custom Scan Table (in container):** `/usr/share/dvb/dvb-t/uk-Waltham`
* **EPG & Channel Sources:** UK Freeview HD aerial + Samsung TV Plus UK (`https://mjh.nz`)

---

## 3. Repository Layout & Automation

```text
~/homehub-config/
├── containers/       # Synced Podman Quadlet files (jellyfin.container)
├── systemd/          # Synced systemd service & timer units
├── dvb/              # Custom uk-Waltham DVB-T/T2 scan table
├── firewall/         # Active firewalld rule snapshot
├── docs/             # Additional notes & documentation
└── scripts/
    ├── refresh-epg.py      # Triggers NextPVR EPG update via API (PIN: 0000)
    └── nightly-backup.sh   # Syncs configs to Git & archives live SQLite DBs
```

### Active Systemd Timers

| Timer | Schedule | Action |
| :--- | :--- | :--- |
| `nextpvr-epg-refresh.timer` | Daily at `14:00` | Runs `refresh-epg.py` to pull updated TV guide data |
| `homehub-backup.timer` | Daily at `03:30` | Syncs configs, commits/pushes to GitHub, and saves `.tar.gz` DB snapshots to `/mnt/media/backups/homehub/` (14-day retention) |

---

## 4. Disaster Recovery & Restore Steps

### A. Restore System Configs & SELinux Contexts
1. Clone this repository to `/home/thomaswright/homehub-config`.
2. Restore Quadlet and systemd units:
   ```bash
   sudo cp ~/homehub-config/containers/jellyfin.container /etc/containers/systemd/
   sudo cp ~/homehub-config/systemd/* /etc/systemd/system/
   sudo systemctl daemon-reload
   ```
3. Restore SELinux `bin_t` context so systemd can execute scripts in `/home`:
   ```bash
   sudo semanage fcontext -a -t bin_t "/home/thomaswright/homehub-config/scripts(/.*)?"
   sudo restorecon -Rv /home/thomaswright/homehub-config/scripts
   ```
4. Re-apply firewall ports if rebuilding from a fresh Fedora install:
   ```bash
   sudo firewall-cmd --permanent --add-port=8096/tcp --add-port=8866/tcp --add-port=16891/udp
   sudo firewall-cmd --reload
   ```

### B. Restore SQLite Databases (`npvr.db3` & Jellyfin)
1. Stop the running containers before overwriting databases:
   ```bash
   systemctl stop jellyfin.service
   docker stop nextpvr
   ```
2. Extract the latest archive from `/mnt/media/backups/homehub/`:
   ```bash
   mkdir -p /tmp/homehub-restore
   tar -xzf /mnt/media/backups/homehub/homehub-dbs_YYYY-MM-DD_HHMM.tar.gz -C /tmp/homehub-restore
   ```
3. Copy the restored files back into place:
   ```bash
   cp -f /tmp/homehub-restore/nextpvr/* ~/nextpvr/config/
   cp -f /tmp/homehub-restore/jellyfin/*.db ~/.config/jellyfin/data/
   cp -rf /tmp/homehub-restore/jellyfin/config/* ~/.config/jellyfin/config/
   ```
4. Restore the custom `uk-Waltham` DVB table into the NextPVR container and restart services:
   ```bash
   docker start nextpvr
   docker cp ~/homehub-config/dvb/uk-Waltham nextpvr:/usr/share/dvb/dvb-t/uk-Waltham
   systemctl start jellyfin.service
   rm -rf /tmp/homehub-restore
   ```
