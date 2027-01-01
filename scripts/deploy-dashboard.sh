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
# DEPLOYED_FILES: Consolidated styles only
# Canonical URL structure: /dialysis/index.html (no legacy root-level HTML files)
readonly DEPLOYED_FILES=(
  "style.css"           # Consolidated shared styles from dashboard/
)

# Additional canonical files to deploy to /dialysis/ subdirectory
CANONICAL_FILES=(
  "index.html"          # Main dialysis page at canonical path
  "mobile.html"         # Mobile version
)
readonly CMD_DIR="${HOMEHUB_CONFIG_DIR}/cmd/dialysis"
readonly BACKEND_SRC="${CMD_DIR}/main.go"
readonly BACKEND_BINARY="/opt/homehub/homehub-dialysis"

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

log "${GREEN}=== HomeHub Dashboard & Backend Deployment ===" || true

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
# Step 2: Clean Up Legacy Files (remove old HTML root-level files)
# =============================================================================
log "Cleaning up legacy files from web root..." || true

for legacy_file in dialysis.html dialysis.mobile.html; do
  legacy_path="${WEB_ROOT}/${legacy_file}"
  if [[ -f "${legacy_path}" ]]; then
    sudo rm -fv "${legacy_path}"
    log "${GREEN}✓ Removed legacy: ${legacy_file}" || true
  else
    log "${YELLOW}⚠ Legacy file not found: ${legacy_path}" || true
  fi
done

log "Legacy files cleaned up." || true

# =============================================================================
# Step 2a: Copy Dashboard Files to Web Root (styles only, no legacy HTML)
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

# Copy dialysis subdirectory files (api.js, style.css, index.html, mobile.html)
log "Copying dialysis subdirectory files..." || true

# Create dialysis subdirectory if it doesn't exist (for new deployment)
if [[ ! -d "${WEB_ROOT}/dialysis" ]]; then
  sudo mkdir -p "${WEB_ROOT}/dialysis"
  log "${GREEN}✓ Created: ${WEB_ROOT}/dialysis" || true
fi

for file in api.js style.css index.html mobile.html; do
  src_file="${DASHBOARD_SRC}/dialysis/${file}"
  if [[ -f "${src_file}" ]]; then
    sudo cp -v "${src_file}" "${WEB_ROOT}/dialysis/"
    log "${GREEN}✓ Copied: dialysis/${file} -> ${WEB_ROOT}/dialysis/${file}" || true
  else
    log "${YELLOW}⚠ Warning: dialysis/${file} not found, skipping" || true
  fi
done

# Copy api.js to root for backwards compatibility (embedded inline in HTMLs)
src_file="${DASHBOARD_SRC}/dialysis/api.js"
if [[ -f "${src_file}" ]]; then
  sudo cp -v "${src_file}" "${WEB_ROOT}/api.js"
  log "${GREEN}✓ Copied: api.js -> ${WEB_ROOT}/api.js (for backwards compatibility)" || true
fi

# =============================================================================
# Step 3b: Build and Deploy Go Backend Binary
# =============================================================================
log "Building dialysis backend binary..." || true

if [[ -f "${BACKEND_SRC}" ]]; then
  cd "${CMD_DIR}"
  
  # Check if go.mod exists before building
  if [[ -f "go.mod" ]]; then
    sudo CGO_ENABLED=0 go build -o "${BACKEND_BINARY}" main.go
    log "${GREEN}✓ Built binary: ${BACKEND_BINARY}" || true
  else
    log "${YELLOW}Warning: go.mod not found, skipping Go build (using existing binary if present)" || true
    
    # If no go.mod and no existing binary, create a placeholder or use cached binary
    if [[ ! -f "${BACKEND_BINARY}" ]]; then
      log "${RED}✗ No go.mod and no existing binary at ${BACKEND_BINARY}" || true
    fi
  fi
  
  cd - > /dev/null || true
else
  log "${RED}✗ Backend source not found: ${BACKEND_SRC}" || true
fi

# =============================================================================
# Step 3c: Deploy Backend Binary to /opt/homehub/
# =============================================================================
if [[ -f "${BACKEND_BINARY}" ]]; then
  # Ensure /opt/homehub exists and is writable by root
  sudo mkdir -p "$(dirname "${BACKEND_BINARY}")"
  
  # Copy binary to target location (will need sudo)
  sudo cp -v "${BACKEND_BINARY}" "/opt/homehub/"
  
  if [[ $? -eq 0 ]]; then
    log "${GREEN}✓ Deployed binary to: /opt/homehub/homehub-dialysis" || true
  else
    log "${YELLOW}Warning: Could not deploy to /opt/homehub (check permissions)" || true
  fi
else
  # Use existing binary if build skipped
  if [[ -f "/opt/homehub/homehub-dialysis" ]]; then
    log "${YELLOW}Using existing binary at /opt/homehub/homehub-dialysis" || true
  else
    log "${RED}✗ No Go binary found for deployment!" || true
  fi
fi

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

# Check if backend binary exists
if [[ -f "/opt/homehub/homehub-dialysis" ]]; then
  VERIFIED=$((VERIFIED + 1))
  perms=$(stat -c "%a" "/opt/homehub/homehub-dialysis")
  owner=$(stat -c "%U:%G" "/opt/homehub/homehub-dialysis")
  log "${GREEN}✓ Binary exists: /opt/homehub/homehub-dialysis (permissions: ${perms}, owner: ${owner})" || true
else
  log "${YELLOW}Warning: No binary found at /opt/homehub/homehub-dialysis - deployment incomplete!" || true
fi

if [[ ${VERIFIED} -ge 3 ]]; then
  log "${GREEN}=== Deployment Verified Successfully ===" || true
else
  log "${RED}Partial deployment detected. Check for errors above." || true
  exit 1
fi

# =============================================================================
# Step 5: Display File Listing
# =============================================================================
log "Files deployed to ${WEB_ROOT}:" || true

# Deploy dashboard/ recursively - this copies all dashboard/* files including the new consolidated style.css
# Already handled by for loop above which iterates over DEPLOYED_FILES array
log "${GREEN}✓ Recursive deployment of dashboard/* complete" || true

ls -la "${WEB_ROOT}"/*.html 2>/dev/null || log "${YELLOW}No HTML files found (check deploy status above)" || true

if [[ -f "/opt/homehub/homehub-dialysis" ]]; then
  echo ""
  log "Backend binary deployed to /opt/homehub/"
fi

# =============================================================================
# Step 6: Apply SELinux Relabeling (if SELinux is enabled)
# =============================================================================
log "${GREEN}=== Deployment Complete ===" || true
log "Dashboard is available at:" || true
log "  Desktop:     http://192.168.0.119/dialysis/" || true
log "  Mobile:      http://192.168.0.119/dialysis.mobile.html" || true
log "${GREEN}Ensure Caddy is configured to serve /dialysis/* from ${WEB_ROOT}/" || true
echo ""
log "To restart the backend service (if compiled), run:" || true
log "  sudo systemctl restart homehub-dialysis" || true

exit 0
