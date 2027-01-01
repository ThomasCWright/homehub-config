=== DEPLOYMENT INSTRUCTIONS FOR HOMEHUB DIALYSIS TIMERS ===

## Deployment Status
- Backend binary: /opt/homehub/homehub-dialysis (running on port 8100)
- Caddy routes: Configured at /etc/caddy/Caddyfile with /dialysis/api/* -> localhost:8100
- Git repo updated with canonical dialysis/index.html structure (no legacy root-level HTML files)

## Files Deployed
1. style.css (consolidated shared styles)
2. /var/www/homehub/dialysis/ subdirectory with:
   - index.html (canonical desktop endpoint)
   - mobile.html (mobile version)
   - api.js and style.css (asset copies)

## Deployment Steps
Run the deployment script:
bash /home/thomaswright/homehub-config/scripts/deploy-dashboard.sh

Apply SELinux relabeling if enabled:
sudo restorecon -Rv /var/www/homehub/

Restart backend service:
sudo systemctl restart homehub-dialysis

## Verification
Test that canonical endpoint serves correctly:
curl http://localhost/dialysis/index.html | grep -q 'id="nextEvent"' && echo "PASS: Canonical endpoint working"

