#!/usr/bin/env bash
set -euo pipefail

# =============================================================================
# Deployment Script for HomeHub Dialysis Timer Dashboard
# =============================================================================
# Capability: Dialysis Timer (Meta: HomeHub Governance#7)
# Vikunja Ref: Meta: HomeHub Governance#35
# Description: Deploys dialysis.html and dialysis.mobile.html to /var/www/homehub/
#              with SELinux relabeling and verification.
# =============================================================================

readonly HOMEHUB_CONFIG_DIR="/home/thomaswright/homehub-config"
readonly DASHBOARD_SRC="${HOMEHUB_CONFIG_DIR}/dashboard"
readonly WEB_ROOT="/var/www/homehub"
readonly SELINUX_LABEL_SCRIPT="/usr/sbin/restorecon"
readonly DEPLOYED_FILES=("dialysis.html" "dialysis.mobile.html")

# Logging function
log() {
  echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*" >&2
}

# Color output (only if terminal supports it)
if [[ -t 1 ]]; then
  GREEN='\033[0;32m'
  YELLOW='\033[1;33m'
  RED='\033[0;31m'
  RESET='\033[0m'
else
  GREEN=''
  YELLOW=''
  RED=''
  RESET=''
fi

log "${GREEN}=== HomeHub Dashboard Deployment ===" || true

# =============================================================================
# Step 1: Ensure Web Root Exists
# =============================================================================
log "Ensuring web root exists: ${WEB_ROOT}"
if [[ ! -d "${WEB_ROOT}" ]]; then
  sudo mkdir -p "${WEB_ROOT}"
  log "${GREEN}Created web root directory: ${WEB_ROOT}" || true
else
  log "${YELLOW}Web root already exists: ${WEB_ROOT}" || true
fi

# =============================================================================
# Step 2: Copy Dashboard Files to Web Root
# =============================================================================
log "Copying dashboard files to ${WEB_ROOT}..." || true

for file in "${DEPLOYED_FILES[@]}"; do
  src_file="${DASHBOARD_SRC}/${file}"
  if [[ -f "${src_file}" ]]; then
    sudo cp -v "${src_file}" "${WEB_ROOT}/"
    log "${GREEN}✓ Copied: ${file} -> ${WEB_ROOT}/${file}" || true
  else
    log "${RED}✗ Source file not found: ${src_file}" || true
  fi
done

# =============================================================================
# Step 3: Apply SELinux Relabeling (if SELinux is enabled)
# =============================================================================
log "Applying SELinux relabeling to web root..." || true

if [[ "$(getenforce)" != "Disabled" ]]; then
  sudo "${SELINUX_LABEL_SCRIPT}" -Rv "${WEB_ROOT}" >/dev/null 2>&1 || \
    log "${YELLOW}Warning: restorecon may have logged warnings (check with 'sudo ${SELINUX_LABEL_SCRIPT} -Rv ${WEB_ROOT}') || true"
else
  log "${YELLOW}SELinux is disabled - skipping relabeling step" || true
fi

log "${GREEN}✓ SELinux relabeling complete for: ${WEB_ROOT}" || true

# =============================================================================
# Step 4: Verify Deployment
# =============================================================================
log "Verifying deployment..." || true

VERIFIED=0
for file in "${DEPLOYED_FILES[@]}"; do
  dest_file="${WEB_ROOT}/${file}"
  if [[ -f "${dest_file}" ]]; then
    VERIFIED=$((VERIFIED + 1))
    
    # Check permissions (should be readable by www)
    perms=$(stat -c "%a" "${dest_file}")
    log "${GREEN}✓ File exists: ${dest_file} (permissions: ${perms})" || true
    
    # Check ownership (usually root:root is fine for static assets)
    owner=$(stat -c "%U:%G" "${dest_file}")
    log "${GREEN}✓ Owner: ${owner}" || true
  else
    log "${RED}✗ Verification failed: ${dest_file} does not exist!" || true
    exit 1
  fi
done

if [[ ${VERIFIED} -eq ${#DEPLOYED_FILES[@]} ]]; then
  log "${GREEN}=== Deployment Verified Successfully ===" || true
else
  log "${RED}Partial deployment detected. Check for errors above." || true
  exit 1
fi

# =============================================================================
# Step 5: Display File Listing
# =============================================================================
log "Files deployed to ${WEB_ROOT}:" || true
ls -la "${WEB_ROOT}"/*.html 2>/dev/null || log "${YELLOW}No HTML files found (check deploy status above)" || true

# =============================================================================
# Completion Summary
# =============================================================================
log "${GREEN}=== Deployment Complete ===" || true
log "Dashboard is available at:" || true
log "  Desktop:     http://192.168.0.119/dialysis.html" || true
log "  Mobile:      http://192.168.0.119/dialysis.mobile.html" || true
log "${GREEN}Ensure Caddy is configured to serve /dialysis/* from ${WEB_ROOT}/" || true

exit 0
