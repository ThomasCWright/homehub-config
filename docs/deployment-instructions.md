=== DEPLOYMENT INSTRUCTIONS FOR HOMEHUB DIALYSIS TIMERS ===

## Current Status
- Backend binary: /opt/homehub/homehub-dialysis (running on port 8100)
- Caddy routes: Configured at /etc/caddy/Caddyfile with /dialysis/api/* -> localhost:8100
- Git repo updated with corrected mobile.html (commit c9cc91c)
- Desktop dialysis.html deployed correctly at /var/www/homehub/dialysis.html

## Files Needing Deployment Update
1. /var/www/homehub/dialysis.mobile.html - Needs content update (currently has old alertBanner id)

## Deployment Steps
Run the following commands to deploy corrected mobile.html:

  # Clone git repo (if not already done)
  cd /tmp && git clone --depth 1 https://github.com/ThomasCWright/homehub-config.git homehub-sync

  # Copy files to web root (requires sudo)
  sudo cp /tmp/homehub-sync/dashboard/dialysis.mobile.html /var/www/homehub/dialysis.mobile.html

  # Apply SELinux relabeling if enabled
  sudo restorecon -Rv /var/www/homehub/

## Verification
Test that mobile.html has correct element IDs:
  curl http://localhost/dialysis.mobile.html | grep -q "id=\"endWarningBanner\"" && echo \"PASS: mobile.html has correct IDs\"

