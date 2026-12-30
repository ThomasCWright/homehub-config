---
feature: dialysis-timer
status: active
vikunja_refs:
  - meta#2 (initial Dialysis Timer - done)
  - meta#7 (timing calculations, mobile UI & test harness - active)
---

# Specification: Dialysis Timer

## Overview & Context
The Dialysis Timer (`homehub-dialysis.service`) provides living-room and mobile timing support for dialysis sessions on Fedora HomeHub (`192.168.0.119`). This living specification tracks both the baseline timer capability (`meta#2`) and ongoing refinements (`meta#7`) for timing calculation accuracy, mobile usability, and an automated test harness.

### Existing Workspace Files
- `cmd/dialysis/main.go` (existing Go backend on port 8100, routes under `/dialysis/api/*`)
- `cmd/dialysis/main_test.go` (Go automated test suite)
- `dashboard/dialysis.html` (existing frontend HTML/JS)
- `systemd/homehub-dialysis.service`

## Revision History
- **Baseline (`meta#2`):** Initial Dialysis Timer service and UI.
- **Refinement 1 (`meta#7`):** Address timing calculation issues, improve mobile responsiveness/touch targets, and add a verification test harness.

## User Scenarios & Testing
- **US-001 (Idle State):** When no session is active (`status: "idle"`), the UI places dial selectors prominently at the top, reports `next_event: "Idle"`, and leaves `next_event_time` and `finish_time` empty.
- **US-002 (Starting a Session on Mobile):** An elderly user sets remaining hours/minutes using large (`≥48x48px`) dial selectors without a keyboard and starts the session; the UI switches priority to show the countdown, next event, and `Europe/London` wall-clock target times at the top.
- **US-003 (Mid-Session & Pre-Alerts):** During a 195-minute session, `"Half Time"` triggers at 97.5 minutes remaining with a 5-minute pre-alert, and `"Dialysis Treatment Ends"` triggers at 0 minutes remaining with a 15-minute pre-alert (70% audio + high-contrast visual modal with mute toggle).
- **US-004 (Background/Foreground Mobile Polling):** Mobile browser polls `/dialysis/api/status` every 5 seconds when visible and every 30 seconds when backgrounded using the Page Visibility API.

## Functional Requirements
- **FR-001:** Run natively on Fedora via `homehub-dialysis.service` (`CGO_ENABLED=0` static Go binary in `/opt/homehub/homehub-dialysis`) with frontend assets deployed to `/var/www/homehub` (`httpd_sys_content_t`).
- **FR-002:** Provide high-contrast, elderly-accessible UI controls with wall-clock times (`Europe/London`), responsive mobile layout (360px, 768px, 1024px), dynamic layout priority (controls on top when idle; active countdown/next event on top when running), and dial-based time input (no keyboard, `≥48x48px` touch targets). Mobile page auto-refreshes every 5 seconds when visible and every 30 seconds when backgrounded.
- **FR-003:** Implement timing calculations for a 3-hour 15-minute full session duration (195 minutes):
  - User enters remaining time via dial selectors (hours/minutes).
  - If `remaining_time > 97.5 minutes` (before halfway point of 1h 37.5m): `next_event = "Half Time"`.
  - If `remaining_time <= 97.5 minutes` (at or past halfway point): `next_event = "Dialysis Treatment Ends"`.
  - Pre-alerts trigger at 5 minutes before `"Half Time"` and 15 minutes before `"Dialysis Treatment Ends"`.
- **FR-004:** Provide a repeatable Go automated test harness (`go test` in `cmd/dialysis/main_test.go`) covering timing calculations, boundary conditions (zero/negative inputs, midnight crossings, `Europe/London` DST transitions), and `idle` state handling across 20+ test cases.
- **FR-005:** When the timer status is `idle`, there are no active or upcoming events. `next_event` must be set to `"Idle"` and both `next_event_time` and `finish_time` must remain empty strings (`""`) until a session starts.

## Alert Delivery
- **ALERT-001:** Audio alert at 70% system volume + visual notification (high-contrast modal).
- **ALERT-002:** Optional mute toggle with visual-only fallback for hearing-impaired users.
- **ALERT-003:** Alerts respect `Europe/London` timezone and wall-clock display.

## Non-Functional Requirements
- **NFR-001:** All services run natively on Fedora via `systemd` units (`/etc/systemd/system/homehub-dialysis.service`).
- **NFR-002:** Frontend assets deployed to `/var/www/homehub` via `scripts/deploy-dashboard.sh` (`restorecon` applied for `httpd_sys_content_t`).
- **NFR-003:** Caddy reverse-proxy configured via `/dialysis/api/*` routing to `localhost:8100`.
- **NFR-004:** SELinux context maintained throughout deployment pipeline.
- **NFR-005:** Mobile viewport adapts cleanly across portrait and landscape orientations.

## Edge Cases
- **EC-001:** If the timer status is `idle`, `next_event` must be `"Idle"` and `next_event_time` and `finish_time` must be empty strings (`""`), even if no sessions exist in SQLite or session data is corrupted.
- **EC-002:** Sessions crossing midnight (`23:59` -> `00:00`) or `Europe/London` BST/GMT clock transitions compute accurate remaining duration and wall-clock target times.

## Success Criteria
- **SC-001:** `go test ./...` in `cmd/dialysis/` passes 100% of timing and state scenarios (20+ test cases) without manual intervention.
- **SC-002:** Mobile and living-room UI layouts render cleanly without overflow or overlapping controls across breakpoints (360px, 768px, 1024px).
- **SC-003:** Dial-based time input provides accessible control for elderly users with large touch targets (`≥48x48px`).
- **SC-004:** Mobile page automatically reflects real-time state changes without manual refresh (polling interval: 5s visible, 30s backgrounded).
