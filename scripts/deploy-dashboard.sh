#!/usr/bin/env bash
set -euo pipefail
sudo mkdir -p /var/www/homehub
sudo cp -r /home/thomaswright/homehub-config/dashboard/* /var/www/homehub/
sudo restorecon -Rv /var/www/homehub >/dev/null
echo "Deployed dashboard to /var/www/homehub"
