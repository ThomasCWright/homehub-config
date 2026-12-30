---
feature: dialysis-timer
status: active
vikunja_refs:
  - meta#2 (initial Dialysis Timer - done)
  - meta#7 (timing calculations, mobile UI & test harness - active)
---

# Technical Plan: Dialysis Timer

## Architecture & File Impact

### System Components
- **Backend:** Go service (`homehub-dialysis.service`) running on `localhost:8100` with routes under `/dialysis/api/*`.
- **Frontend:** HTML/JS in `dashboard/dialysis.html` deployed to `/var/www/homehub` with SELinux context `httpd_sys_content_t`.
- **Test Harness:** Go unit tests in `cmd/dialysis/main_test.go` covering timing logic, edge cases, and idle state handling.
- **Systemd Unit:** `systemd/homehub-dialysis.service` for native Fedora deployment (`CGO_ENABLED=0` static binary in `/opt/homehub/homehub-dialysis`).

### File Changes
- **`cmd/dialysis/main.go`:** Extend backend logic for timing calculations, idle state handling, and event triggering.
- **`cmd/dialysis/main_test.go`:** Add 20+ test cases for timing logic, edge cases, and idle state behavior.
- **`dashboard/dialysis.html`:** Update UI for mobile responsiveness, large touch targets, and dynamic layout priority (idle vs. active).
- **`systemd/homehub-dialysis.service`:** Ensure Go binary is compiled with `CGO_ENABLED=0` and deployed to `/opt/homehub/homehub-dialysis`.

## Data Models & Interfaces

### Session State
- **`status`:** `"idle"` or `"active"`.
- **`remaining_time`:** Integer in minutes (user input via dial selectors).
- **`next_event`:** `"Idle"`, `"Half Time"`, or `"Dialysis Treatment Ends"`.
- **`next_event_time`:** `Europe/London` wall-clock time (string, empty if `status: "idle"`).
- **`finish_time`:** `Europe/London` wall-clock time (string, empty if `status: "idle"`).

### API Endpoints
- **`/dialysis/api/status`:** Returns current session state, `next_event`, `next_event_time`, and `finish_time`.
- **`/dialysis/api/start`:** Accepts `remaining_time` (minutes) and starts a session.
- **`/dialysis/api/stop`:** Stops the current session and resets state to `idle`.

## Implementation Phases

### Phase 1: Backend Timing Logic
- Implement timing calculations for `remaining_time` and event triggering (`"Half Time"`, `"Dialysis Treatment Ends"`).
- Ensure `next_event`, `next_event_time`, and `finish_time` are computed correctly based on `remaining_time` and `Europe/London` timezone.
- Handle edge cases (zero/negative inputs, midnight crossings, DST transitions).

### Phase 2: Frontend UI Enhancements
- Update `dashboard/dialysis.html` for mobile responsiveness and large touch targets (`≥48x48px`).
- Implement dynamic layout priority (controls on top when idle; active countdown/next event on top when running).
- Add mobile polling logic (`5s` visible, `30s` backgrounded) using the Page Visibility API.

### Phase 3: Test Harness
- Add 20+ test cases in `cmd/dialysis/main_test.go` for timing logic, edge cases, and idle state handling.
- Ensure tests cover boundary conditions (zero/negative inputs, midnight crossings, DST transitions).

## Verification Strategy

### Unit Tests
- **`cmd/dialysis/main_test.go`:** 20+ test cases for timing logic, edge cases, and idle state behavior.
- **Test Coverage:** 100% of timing and state scenarios must pass without manual intervention.

### UI Testing
- **Mobile & Living-Room Layouts:** Ensure UI renders cleanly without overflow or overlapping controls across breakpoints (360px, 768px, 1024px).
- **Dial-Based Time Input:** Verify large touch targets (`≥48x48px`) and accessibility for elderly users.

### System Integration
- **`homehub-dialysis.service`:** Ensure Go binary is compiled with `CGO_ENABLED=0` and deployed to `/opt/homehub/homehub-dialysis`.
- **Frontend Assets:** Deploy `dashboard/dialysis.html` to `/var/www/homehub` with `httpd_sys_content_t` SELinux context.
- **Caddy Reverse-Proxy:** Configure `/dialysis/api/*` routing to `localhost:8100`.

### Edge Case Validation
- **Idle State:** Ensure `next_event` is `"Idle"` and `next_event_time` and `finish_time` are empty strings (`""`) when `status: "idle"`.
- **Midnight & DST Transitions:** Validate accurate remaining duration and wall-clock target times for sessions crossing midnight or `Europe/London` BST/GMT clock transitions.