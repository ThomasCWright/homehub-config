# Caddy Configuration for HomeHub

This directory contains the main Caddyfile configuration used by Caddy web server.

## Current Configuration

The `/etc/caddy/Caddyfile` (and this backup copy) provides:

```caddyfile
:80 {
    root * /var/www/homehub
    file_server
    
    # Proxy dialysis API endpoints to local service on port 8100
    handle /dialysis/api/* {
        reverse_proxy localhost:8100
    }
    
    # To reload Caddy after configuration changes:
    #   systemctl reload caddy
    
    handle /refine/api/* {
        reverse_proxy localhost:8099
    }
}
```

## Deployment Procedure

### After Making Configuration Changes:

1. Update `/etc/caddy/Caddyfile` (or create/update this file and deploy)
2. Validate the configuration:
   ```bash
   sudo caddy validate --config /etc/caddy/Caddyfile
   ```
3. Reload Caddy to apply changes:
   ```bash
   sudo systemctl reload caddy
   ```
4. Verify the proxy is working:
   ```bash
   curl -s 'http://192.168.0.119/dialysis/api/status'
   ```

## Related Tasks

- [Phase 4: Deployment] [P] Update Caddy Reverse-Proxy Configuration for /dialysis/api/* (Meta: HomeHub Governance#39)

## See Also

- `/home/thomaswright/homehub-config/specs/dialysis-timer/spec.md` - Feature specification
- `/home/thomaswright/homehub-config/scripts/deploy-dashboard.sh` - Dashboard deployment script