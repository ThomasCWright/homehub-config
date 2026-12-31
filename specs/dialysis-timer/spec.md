---
feature: Dialysis Timer
status: active
vikunja_refs:
  - Meta: HomeHub Governance#2
  - Meta: HomeHub Governance#7
---

# Feature Specification: Dialysis Timer

**Feature Branch**: `[meta-7-refine-dialysis-timer]`

**Created**: 2026-12-31

**Status**: Draft → Active (with refinements)

## User Scenarios & Testing

<!--
  IMPORTANT: User stories should be PRIORITIZED as user journeys ordered by importance.
  Each user story/journey must be INDEPENDENTLY TESTABLE - meaning if you implement just ONE of them,
  you should still have a viable MVP (Minimum Viable Product) that delivers value.

  Assign priorities (P1, P2, P3, etc.) to each story, where P1 is the most critical.
  Think of each story as a standalone slice of functionality that can be:
  - Developed independently
  - Tested independently
  - Deployed independently
  - Demonstrated to users independently
-->

### User Story 1 — Start & Monitor Treatment (Priority: P1)

**As an elderly dialysis patient**, I want to input my remaining treatment time and see live updates on a big, simple screen so that I know when to take breaks and when treatment is ending.

**Why this priority**: This is the core feature—without it the system has no value. It directly serves the elderly user's need for clear timing information.

**Independent Test**: User enters 1 hour / 37 minutes (RTT = 97 min < TTT/2 = 97.5 min) → clicks Start → UI shows countdown, next event determined by comparing RTT to TTT/2 (97.5 min), and exact wall-clock time without requiring a page refresh.

**Acceptance Scenarios**:

1. **Given** the system is idle with input fields visible at the top,
   **When** the user enters hours=1 and minutes=20 (RTT = 140 min < TTT/2 = 97.5 min),
   **Then** clicking Start begins countdown and displays "Finish" as Next Event.

2. **Given** the system is idle with input fields visible at the top,
   **When** the user enters hours=6 and minutes=0 (RTT = 360 min > TTT/2 = 97.5 min),
   **Then** clicking Start begins countdown and displays "Half Time" as Next Event.


3. **Given** the system is idle with input fields visible at the top,
   **When** the user enters hours=2 and minutes=0 (RTT = 120 min > TTT/2 = 97.5 min),
   **Then** clicking Start begins countdown and displays "Half Time" as Next Event.

4. **Given** a timer is running with RTT < TTT/2,
   **When** the elapsed time exceeds remaining treatment time by 1 minute,
   **Then** the UI displays "Finish" as Next Event and triggers an alert.

5. **Given** a timer is running with RTT > TTT/2,
   **When** the elapsed time crosses TTT/2 − 7.5 minutes (90 min),
   **Then** the UI displays "Half Time" as Next Event and triggers an alert until 105 min elapsed.

6. **Given** a running timer on any device (mobile or desktop),
   **When** the user does not refresh the page,
   **Then** the display updates automatically via polling to reflect current countdown, next event label, and wall-clock time.


### User Story 2 — Pause & Resume Treatment (Priority: P2)

**As a dialysis patient**, I want to pause and resume my treatment timer so that I can stop for breaks while preserving accumulated pause time.

**Why this priority**: Provides flexibility for real-world interruptions without losing state.

**Independent Test**: Start → click Pause → wait 1 minute → click Resume → elapsed includes pause time correctly.

**Acceptance Scenarios**:

1. **Given** a timer is running,
   **When** the user clicks Pause,
   **Then** the timer stops and accumulates paused seconds until resumed.

2. **Given** a paused timer,
   **When** the user clicks Resume,
   **Then** countdown resumes from remaining time plus any extra elapsed during pause.


### User Story 3 — Reset to Default (Priority: P3)

**As an elderly patient**, I want to reset the timer back to a fresh session with RTT = TTT (3h 15m = 11700s) after finishing or pausing so that I can start another session easily.

**Why this priority**: Simplifies workflow between sessions without manual re-entry.

**Independent Test**: Click Reset → input fields restore to default 3/15, status becomes idle, total_seconds = 11700 (RTT = TTT).

**Acceptance Scenarios**:

1. **Given** a timer in any state (idle, running, paused, finished),
   **When** the user clicks Reset,
   **Then** the database resets to status=idle, total_seconds=11700 (RTT=TTT), and input fields show 3h / 15m.


## Edge Cases

- What happens when the user enters 0 hours and 0 minutes? → Invalid; do not allow starting with zero duration.
- How does system handle network interruption during polling? → Continue local state; next successful poll fetches fresh data.
- What if the user changes input fields while running? → Fields are disabled automatically to prevent invalid state changes.
- How does the UI behave on mobile browsers? → No manual refresh required; automatic updates via 1s polling.
- **Next Event Determination**: System calculates Next Event at startup based on RTT vs TTT/2 threshold (97.5 min). If RTT > 97.5 min, Next Event = "Half Time"; if RTT < 97.5 min, Next Event = "Finish".
- **Threshold Behavior**: The boundary between Half Time and Finish events occurs exactly at elapsed = TTT/2 (97.5 min). Alerts trigger during the ±7.5 minute window [90 min, 105 min].

## Requirements

### Functional Requirements

- [ ] **FR-001**: System MUST display a label indicating "Half Time" or "Finish" as the Next Event, updated in real-time.
- [ ] **FR-002**: System MUST display the countdown to Next Event in large Minutes (e.g., "35 min").
- [ ] **FR-003**: System MUST display exact wall-clock time of Next Event in Europe/London format (HH:MM).
- [ ] **FR-004**: System MUST display Remaining Treatment Time Countdown in H:M:S (e.g., "1h 55m 20s").
- [ ] **FR-005**: System MUST determine Next Event by comparing RTT to TTT/2 (97.5 min): If RTT > TTT/2, display "Half Time" with alert from elapsed=90 min to 105 min; if RTT < TTT/2, display "Finish".
- [ ] **FR-006**: System MUST trigger an End Warning alert when remaining time ≤ 15 minutes.
- [ ] **FR-007**: System MUST disable input fields and buttons during running/paused states to prevent invalid state changes.
- [ ] **FR-008**: System MUST enable input fields and Start button only when the timer is idle.
- [ ] **FR-009**: System MUST automatically update the UI every second via polling (no manual refresh required).
- [ ] **FR-010**: Hours/Minutes input fields MUST use numeric-only interaction (avoid keyboard entry on mobile touchscreens).
- [ ] **FR-011**: When idle, input fields and buttons for starting a new Timer MUST appear at the top of the page.
- [ ] **FR-012**: When in progress, the Next Event Display MUST be moved to the top of the page above input controls.


### Non-Functional Requirements

- **NFR-001**: System MUST support mobile browsers (responsive design with viewport meta tag).
- **NFR-002**: System MUST render at 95%+ contrast ratio on dark theme backgrounds.
- **NFR-003**: System MUST auto-poll status updates every second for real-time UI updates.


### Key Entities

- **Timer State** (SQLite table `dialysis`):
  - Columns: `id`, `status` (idle|running|paused|finished), `total_seconds`, `started_at`, `paused_at`, `accumulated_paused_seconds`
  - Represents the single active treatment session.
  - **total_seconds**: Stores Remaining Treatment Time (RTT) from user input when starting, or TTT (11700s) on reset. Decrements as countdown progresses.


### Success Criteria

<!--
  ACTION REQUIRED: Define measurable success criteria.
  These must be technology-agnostic and measurable.
-->

#### Measurable Outcomes

- **SC-001**: Users can complete a full treatment countdown from start to finish within RTT=TTT (3h 15m = 11700s) with correct Next Event determination and End Warning alert.
- **SC-002**: The UI updates automatically every second on mobile devices without requiring manual refresh.
- **SC-003**: All elderly users can operate the timer using large touch targets (>48px) and high-contrast colors.
- **SC-004**: Next Event logic correctly compares RTT to TTT/2 (97.5 min): If RTT > 97.5 min, display "Half Time"; if RTT < 97.5 min, display "Finish".
- **SC-005**: Half Time alert triggers when elapsed crosses threshold [TTT/2 − 7.5min, TTT/2 + 7.5min] = [90 min, 105 min].


### Assumptions

<!--
  ACTION REQUIRED: Fill out assumptions based on reasonable defaults
  chosen when the feature description did not specify certain details.
-->

- Users have stable local network connectivity to HomeHub (Caddy serving at http://192.168.0.119:80).
- Mobile browsers support `fetch` API for polling status updates.
- Existing dialysis timer Go backend (`/opt/homehub/homehub-dialysis`) is compiled statically with CGO_ENABLED=0 and uses SQLite via modernc.org/sqlite.
- Total Treatment Time (TTT) is fixed at 3h 15m = 11700 seconds; users enter Remaining Treatment Time (RTT) up to this maximum.
- Reset action restores total_seconds to TTT (11700s) and enables input fields for a new session.


### Next Steps

<!--
  ACTION REQUIRED: Document the immediate next steps after this spec document.
-->

1. Review and sign-off on `spec.md` with feature owner.
2. Create checklists in `checklists/requirements.md` for content validation.
3. Move to `/speckit-plan` phase for implementation planning.

