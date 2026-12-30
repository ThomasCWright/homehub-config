# Infra#2: Remove Python from HomeHub - Task Registry

## Parent Reference: infra#2

### Atomic Tasks (Infra Core Control Plane)

| ID | Title | Description | Status |
|----|-------|-------------|--------|
| **Infra#3** | T001: Retire legacy scripts/refiner-server.py | Verify systemd/homehub-refiner.service uses /opt/homehub/homehub-refiner (Go) and remove scripts/refiner-server.py. | Ready |
| **Infra#4** | T002: Port scripts/export-clean-epg.py to Go | Create cmd/export-clean-epg/main.go (CGO_ENABLED=0 -> /opt/homehub/export-clean-epg), update systemd/export-clean-epg.service, and remove scripts/export-clean-epg.py. | Ready |
| **Infra#5** | T003: Port scripts/refresh-epg.py to Go | Create cmd/refresh-epg/main.go (CGO_ENABLED=0 -> /opt/homehub/refresh-epg), update systemd/nextpvr-epg-refresh.service, and remove scripts/refresh-epg.py. | Ready |
| **Infra#6** | T004: Final Python audit & docs update | Verify zero .py files remain in ~/homehub-config and update docs/ARCHITECTURE.md. | Ready |

## Execution Order
1. Infra#3 → Infra#4 → Infra#5 → Infra#6 (sequential dependency chain)
2. Each task must complete before proceeding to the next
3. All tasks reference parent `infra#2` for traceability

## Compliance Notes
- Zero Docker/Podman usage (Rule 1)
- Native systemd units only (Rule 1)
- Static Go binaries with CGO_ENABLED=0 (Rule 1)
- SQLite persistence in ~/homehub-config/<app>/ (Rule 2)
- Caddy reverse-proxy for all APIs (Rule 3)
- Elderly-accessible UIs (Rule 4)
- Tiered compute fallbacks (Rule 5)
- Vikunja traceability in commits (Rule 6)