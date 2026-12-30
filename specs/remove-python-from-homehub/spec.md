---
feature: remove-python-from-homehub
status: in-progress
vikunja_refs:
  - infra#2 (active)
---

# Spec: Remove Python from homehub

## Overview & Context (infra#2)

**Ticket:** [infra#2] - Remove Python from homehub  
**Status:** Backlog → In Progress  
**Project:** HomeHub Engineering  

### Background
The HomeHub platform currently has Python dependencies that violate the Zero-Docker & Native Execution principle. All services must run natively on Fedora via systemd with static Go binaries. This spec defines the migration path to eliminate all Python from the homehub codebase.

### Goals
- Remove all Python scripts, packages, and dependencies from `/home/thomaswright/homehub/`
- Migrate any Python functionality to Go equivalents using only standard library
- Update systemd units to reference Go binaries instead of Python interpreters
- Ensure backward compatibility during transition period
- Document migration decisions in `docs/MIGRATION.md`

### Constraints
- Must comply with Fedora HomeHub Engineering Constitution v6.4 Baseline
- All services must be static Go binaries (`CGO_ENABLED=0`)
- No Docker, Podman, or containerization allowed
- Database persistence via single-file SQLite (`modernc.org/sqlite`)
- Frontend assets deployed to `/var/www/homehub` with proper SELinux context

---

## User Scenarios & Testing

### Scenario 1: Legacy Python Script Migration
**Given** a Python script exists at `/home/thomaswright/homehub/scripts/legacy_task.py`  
**When** the system boots and systemd starts `legacy-task.service`  
**Then** the service fails to start with error message pointing to Go binary location  
**And** an alert is logged in `/var/log/homehub/system.log`

### Scenario 2: Go Binary Replacement
**Given** a Go binary exists at `/opt/homehub/legacy-task`  
**When** systemd starts `legacy-task.service`  
**Then** the service runs successfully and writes output to stdout/stderr  
**And** logs are captured in `/var/log/homehub/legacy-task.log`

### Scenario 3: Database Migration
**Given** Python app uses SQLite at `~/homehub-config/legacy-app/db.sqlite`  
**When** Go binary starts with same database path  
**Then** the application connects successfully to existing SQLite file  
**And** data integrity is preserved across migration

### Scenario 4: API Endpoint Continuity
**Given** Python backend served API at `localhost:8001/api/tasks`  
**When** Go binary replaces it and listens on same port  
**Then** HTTP requests return identical JSON responses  
**And** response times remain within acceptable thresholds (<50ms)

### Scenario 5: SELinux Context Preservation
**Given** frontend assets at `~/homehub-config/dashboard/`  
**When** `scripts/deploy-dashboard.sh` runs with `restorecon`  
**Then** files have correct `httpd_sys_content_t` context  
**And** Caddy can serve content without SELinux denials

---

## Edge Cases

### EC-001: Partial Migration State
**Condition:** Some Python services still running while Go binaries deployed  
**Handling:** Implement graceful shutdown scripts that wait for Python processes to terminate before starting Go equivalents  
**Mitigation:** Use `systemctl stop <service>` followed by `sleep 2` then `systemctl start <service>`

### EC-002: Database Lock Conflicts
**Condition:** Python app holds SQLite lock during migration  
**Handling:** Implement database health check endpoint that returns 503 if busy  
**Mitigation:** Add retry logic with exponential backoff (max 3 attempts, 1s intervals)

### EC-003: Configuration Drift
**Condition:** Python config files differ from Go expectations  
**Handling:** Use environment variables for all configuration instead of hardcoded paths  
**Mitigation:** Create `scripts/config-sync.sh` to normalize settings before migration

### EC-004: Network Timeouts During Migration
**Condition:** Tier 2 (win-desktop) unavailable during cutover  
**Handling:** Implement local fallback mode that queues requests locally  
**Mitigation:** Store queued requests in SQLite with TTL of 1 hour

### EC-005: SELinux Denial Recovery
**Condition:** `restorecon` fails due to incorrect context  
**Handling:** Log denial to `/var/log/homehub/selinux.log` and alert admin  
**Mitigation:** Provide manual recovery script with detailed error messages

---

## Functional Requirements

### FR-001: Python Dependency Audit
- **Description:** Scan entire homehub directory tree for Python files and dependencies  
- **Acceptance Criteria:**
  - Generate report at `specs/inbox-3-remove-python-from-homehub/python-audit-report.md`
  - List all `.py` files, `requirements.txt`, `pyproject.toml`, and pip cache entries
  - Include file paths, sizes, and last modification dates
  - Flag any Python subprocess calls in shell scripts

### FR-002: Go Binary Migration Framework
- **Description:** Create migration framework for converting Python services to Go  
- **Acceptance Criteria:**
  - Provide template Go service at `templates/go-service-template.go`
  - Include systemd unit template at `templates/legacy-task.service`
  - Document common Python-to-Go conversions in `docs/PYTHON_TO_GO_GUIDE.md`
  - Support both HTTP server and CLI tool patterns

### FR-003: Database Compatibility Layer
- **Description:** Ensure SQLite compatibility between Python and Go implementations  
- **Acceptance Criteria:**
  - Use `modernc.org/sqlite` for all database operations
  - Implement schema migration scripts in `scripts/migrate-database.sh`
  - Add data validation tests to verify integrity after migration
  - Document any schema changes required

### FR-004: Configuration Management
- **Description:** Replace Python config files with environment variables  
- **Acceptance Criteria:**
  - Create `.env.example` template at project root
  - Migrate all hardcoded paths to environment variables
  - Implement config validation on service startup
  - Provide migration guide for existing config files

### FR-005: Logging Standardization
- **Description:** Replace Python logging with Go standard library logging  
- **Acceptance Criteria:**
  - Use `log` package from Go standard library
  - Configure log rotation via `logrotate` configuration
  - Implement structured logging with JSON format option
  - Ensure logs are written to `/var/log/homehub/`

### FR-006: Health Check Endpoints
- **Description:** Add health check endpoints for monitoring  
- **Acceptance Criteria:**
  - Implement `/health` endpoint returning HTTP 200 when healthy
  - Include database connectivity check in health response
  - Return JSON with status, timestamp, and component checks
  - Configure Caddy to proxy health checks appropriately

### FR-007: Graceful Shutdown Handling
- **Description:** Ensure clean shutdown during migration  
- **Acceptance Criteria:**
  - Implement signal handlers for SIGTERM/SIGINT
  - Drain active connections before exiting
  - Wait for database transactions to complete
  - Log shutdown sequence with timestamps

### FR-008: Error Handling & Recovery
- **Description:** Implement robust error handling for migration scenarios  
- **Acceptance Criteria:**
  - Catch and log all panics with stack traces
  - Implement retry logic for transient failures
  - Provide fallback mechanisms for critical operations
  - Create alerting rules for repeated errors

---

## Success Criteria

### SC-001: Zero Python Footprint
- **Definition:** No `.py` files, `requirements.txt`, or pip installations remain in homehub  
- **Verification Command:** `find /home/thomaswright/homehub -name "*.py" | wc -l` should return 0  
- **Timeline:** Complete within 2 weeks of spec approval

### SC-002: All Services Running on Go
- **Definition:** Every systemd service references a Go binary in `/opt/homehub/`  
- **Verification Command:** `systemctl list-units --type=service | grep homehub` shows only Go binaries  
- **Timeline:** Complete within 3 weeks of spec approval

### SC-003: Database Migration Complete
- **Definition:** All SQLite databases accessible by Go applications without data loss  
- **Verification Method:** Run test queries against each database and compare row counts  
- **Timeline:** Complete within 1 week of spec approval

### SC-004: API Compatibility Maintained
- **Definition:** All existing API endpoints return identical responses  
- **Verification Method:** Automated tests comparing JSON payloads before/after migration  
- **Timeline:** Ongoing throughout migration process

### SC-005: SELinux Compliance Achieved
- **Definition:** All files have correct SELinux contexts and no denials logged  
- **Verification Command:** `ausearch -m avc --start today | grep homehub` returns no results  
- **Timeline:** Complete within 1 week of spec approval

### SC-006: Documentation Updated
- **Definition:** `docs/MIGRATION.md`, `docs/PYTHON_TO_GO_GUIDE.md`, and `ARCHITECTURE.md` updated  
- **Verification Method:** Review documentation for completeness and accuracy  
- **Timeline:** Complete within 2 weeks of spec approval

### SC-007: Vikunja Task Closure
- **Definition:** Ticket [infra#2] marked as done with all acceptance criteria met  
- **Verification Method:** Check Vikunja task status and associated Git commits  
- **Timeline:** Upon completion of all other success criteria

---

## Migration Plan Summary

1. **Week 1:** Audit Python dependencies, create migration framework
2. **Week 2:** Migrate first batch of services (CLI tools)
3. **Week 3:** Migrate second batch (HTTP services)
4. **Week 4:** Database migration and testing
5. **Week 5:** Final validation and documentation update
6. **Week 6:** Cleanup and handover to operations team

---

## References

- Fedora HomeHub Engineering Constitution v6.4 Baseline
- Vikunja Task: [infra#2] - Remove Python from homehub
- Go Standard Library Documentation: https://pkg.go.dev/std
- SQLite with modernc.org/sqlite: https://github.com/mattn/go-sqlite3

---

*Generated by GitHub Spec Kit /specify workflow for ticket infra#2*  
*Last updated: $(date +%Y-%m-%d)*  
*Status: In Progress*
## Current Repository Python Inventory (Ground Truth)
- `scripts/export-clean-epg.py`
- `scripts/refiner-server.py`
- `scripts/refresh-epg.py`
- `systemd/export-clean-epg.service`
- `systemd/homehub-dialysis.service`
- `systemd/homehub-refiner.service`
- `systemd/nextpvr-epg-refresh.service`
- `systemd/olivetin.service`
- `systemd/vikunja.service`
