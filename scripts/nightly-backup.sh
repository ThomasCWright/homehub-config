#!/usr/bin/env bash
set -euo pipefail

USER_NAME="thomaswright"
REPO_DIR="/home/${USER_NAME}/homehub-config"
BACKUP_DIR="/mnt/media/backups/homehub"
RETENTION_DAYS=14
TIMESTAMP=$(date +"%Y-%m-%d_%H%M")
TMP_DB_DIR=$(mktemp -d)

cleanup() {
    rm -rf "$TMP_DB_DIR"
}
trap cleanup EXIT

mkdir -p "$BACKUP_DIR"

# 1. Sync plain-text system configs into the Git staging folders
cp -f /etc/containers/systemd/jellyfin.container "$REPO_DIR/containers/"
cp -f /etc/systemd/system/nextpvr-epg-refresh.* "$REPO_DIR/systemd/" 2>/dev/null || true
cp -f /etc/systemd/system/export-clean-epg.* "$REPO_DIR/systemd/" 2>/dev/null || true
cp -f /etc/samba/smb.conf "$REPO_DIR/samba/" 2>/dev/null || true
mkdir -p "$REPO_DIR/systemd/ollama.service.d" "$REPO_DIR/caddy"
cp -f /etc/systemd/system/homehub-refiner.service "$REPO_DIR/systemd/" 2>/dev/null || true
cp -f /etc/systemd/system/homehub-dialysis.service "$REPO_DIR/systemd/" 2>/dev/null || true
cp -f /etc/systemd/system/ollama.service.d/vulkan.conf "$REPO_DIR/systemd/ollama.service.d/" 2>/dev/null || true
cp -f /etc/caddy/Caddyfile "$REPO_DIR/caddy/" 2>/dev/null || true

# Export custom uk-Waltham DVB table from the running NextPVR container
docker exec nextpvr cat /usr/share/dvb/dvb-t/uk-Waltham > "$REPO_DIR/dvb/uk-Waltham"

# Export active firewalld rules
firewall-cmd --list-all > "$REPO_DIR/firewall/firewalld-status.txt"

# Fix ownership so thomaswright owns all synced config files
chown -R "${USER_NAME}:${USER_NAME}" "$REPO_DIR"

# 2. Commit any configuration changes to Git as thomaswright
sudo -u "$USER_NAME" bash -c "
    cd '$REPO_DIR'
    git add -A
    if ! git diff --cached --quiet; then
        git commit -m 'Auto-backup: config sync ${TIMESTAMP}'
        # Uncomment the line below once you add a remote origin:
        git push origin main
    fi
"

# 3. Safely snapshot SQLite databases & slim configs (excluding caches/transcodes)
mkdir -p "$TMP_DB_DIR/nextpvr" "$TMP_DB_DIR/jellyfin"

# NextPVR: safe hot-backup of npvr.db3 + XML configs
if [ -f "/home/${USER_NAME}/nextpvr/config/npvr.db3" ]; then
    sqlite3 "/home/${USER_NAME}/nextpvr/config/npvr.db3" ".backup '${TMP_DB_DIR}/nextpvr/npvr.db3'"
fi
cp -f "/home/${USER_NAME}/nextpvr/config/"*.xml "$TMP_DB_DIR/nextpvr/" 2>/dev/null || true

# Jellyfin: safe hot-backup of SQLite DBs + XML configs (skips metadata images/transcodes)
JF_CONFIG="/home/${USER_NAME}/.config/jellyfin"
if [ -d "$JF_CONFIG/data" ]; then
    for db in "$JF_CONFIG/data/"*.db; do
        [ -e "$db" ] && sqlite3 "$db" ".backup '${TMP_DB_DIR}/jellyfin/$(basename "$db")'"
    done
fi
cp -rf "$JF_CONFIG/config" "$TMP_DB_DIR/jellyfin/" 2>/dev/null || true

# Vikunja: safe hot-backup of SQLite DB + config
mkdir -p "$TMP_DB_DIR/vikunja"
if [ -f "$REPO_DIR/vikunja/vikunja.db" ]; then
    sqlite3 "$REPO_DIR/vikunja/vikunja.db" ".backup '${TMP_DB_DIR}/vikunja/vikunja.db'"
fi
cp -f "$REPO_DIR/vikunja/config.yml" "$TMP_DB_DIR/vikunja/" 2>/dev/null || true

# Idea Refiner: safe hot-backup of sessions.db + env secrets (kept out of Git)
mkdir -p "$TMP_DB_DIR/refiner"
if [ -f "$REPO_DIR/refiner/sessions.db" ]; then
    sqlite3 "$REPO_DIR/refiner/sessions.db" ".backup '${TMP_DB_DIR}/refiner/sessions.db'"
fi
cp -f /etc/homehub/refiner.env "$TMP_DB_DIR/refiner/" 2>/dev/null || true


# Dialysis Timer: safe hot-backup of dialysis.db
mkdir -p "$TMP_DB_DIR/dialysis"
if [ -f "$REPO_DIR/dialysis/dialysis.db" ]; then
    sqlite3 "$REPO_DIR/dialysis/dialysis.db" ".backup '${TMP_DB_DIR}/dialysis/dialysis.db'"
fi

# Compress and rotate archives
tar -czf "${BACKUP_DIR}/homehub-dbs_${TIMESTAMP}.tar.gz" -C "$TMP_DB_DIR" .
find "$BACKUP_DIR" -name "homehub-dbs_*.tar.gz" -type f -mtime +"$RETENTION_DAYS" -delete
