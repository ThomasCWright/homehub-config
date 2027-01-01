---
feature: Dialysis Timer
status: completed
vikunja_refs:
  - Meta: HomeHub Governance#7
---

# Research & Technical Decisions — Dialysis Timer

## Overview
This document records technical decisions, alternatives considered, and rationale for the Dialysis Timer implementation.

## Decision Log

### D-001: Backend Language Selection
**Decision**: Use Go (statically compiled)  
**Alternatives**: Python Flask, Node.js, Rust  
**Rationale**: 
- Go compiles to a single static binary (no runtime dependencies)
- Easy deployment via systemd service
- Memory-efficient for embedded/server environments
- Simple concurrency model for polling-based status updates

### D-002: Database Choice
**Decision**: SQLite with modernc.org/sqlite  
**Alternatives**: PostgreSQL, MySQL, in-memory Go database  
**Rationale**:
- No server setup required (single binary)
- Sufficient for single-session state (no complex queries)
- WAL mode prevents write issues during frequent updates
- File-based storage fits HomeHub constraints

### D-003: Frontend Architecture
**Decision**: Shared `dashboard/api.js` client imported by `dialysis/index.html` and `dialysis/mobile.html`
**Rationale**:
- Keeps HTML files small so LLM edits never truncate closing `<script>` tags
- Single source of truth for polling (`/dialysis/api/status`) and control calls (`/start`, `/pause`, `/resume`, `/reset`)
- Copied directly to `/var/www/homehub/api.js` by `scripts/deploy-dashboard.sh` (no symlinks)

### D-004: Auto-Update Mechanism
**Decision**: Client-side polling every 1 second  
**Alternatives**: WebSocket, Server-Sent Events (SSE), long-polling  
**Rationale**:
- Polling is simple and reliable over Caddy reverse proxy
- 1-second interval balances responsiveness vs network load
- Works on low-end mobile browsers without WebRTC/WS support

### D-005: Next Event Determination Logic
**Decision**: Compare RTT (Remaining Treatment Time) to TTT/2 threshold  
**Alternatives**: 
- Fixed time-based alerts (e.g., 90 min, 105 min elapsed)
- Client-side calculation only
  
**Rationale**:
- Backend calculates and returns Next Event in JSON response
- Prevents drift from server clock
- Clear boundary: If RTT ≤ TTT/2 → "Finish"; else → "Half Time"

### D-006: End Warning Trigger
**Decision**: When remaining_seconds ≤ 900 (15 minutes)  
**Alternatives**: 
- Fixed elapsed time window (e.g., 90 min from start)
- Percentage-based (e.g., last 20% of TTT)

**Rationale**:
- Consistent behavior regardless of session length variations
- Matches clinical need: alert users treatment ending soon
- Simple threshold comparison in backend JSON response

### D-007: Mobile Optimization Strategy
**Decision**: Touch-friendly HTML with viewport meta + numeric-only inputs  
**Alternatives**: 
- Separate mobile app
- Responsive web app with media queries only
  
**Rationale**:
- Viewport meta tag enables proper scaling on phones
- Numeric-only `tel` inputs prevent keyboard popups on touchscreens
- Large touch targets (48px+) for elderly users

### D-008: UI Layout Priority
**Decision**: Next Event Display at top when in progress  
**Alternatives**:
- Fixed position overlay
- Bottom-right badge
  
**Rationale**:
- Elderly users scan from top of page
- Natural reading flow (F-pattern)
- Clear visual hierarchy: most important info first

### D-009: Input Field Visibility
**Decision**: Show input controls at top when idle  
**Alternatives**:
- Always visible
- Hidden in footer with "Start Session" link
  
**Rationale**:
- Immediate visibility of actions when waiting for next session
- Reduces cognitive load (less searching)
- Follows standard UX pattern for "empty state"

### D-010: Timezone Handling
**Decision**: Europe/London wall-clock time  
**Alternatives**: UTC, user's local timezone from browser  
**Rationale**:
- Consistent display across all devices
- Matches UK clinical documentation standards
- Simpler to reason about (no DST complexity in UI)

## Open Questions (Resolved)
- [X] Q: Should we support multiple concurrent sessions?  
  A: No—single treatment at a time; single-session state is sufficient.
  
- [X] Q: What happens if user enters invalid input (e.g., > TTT)?  
  A: Clamp to max value (11700s = 3h 15m); show error or limit display.

## References
- [Feature Spec](./spec.md) — User stories and acceptance criteria
- [Data Model](./data-model.md) — SQLite schema and validation rules