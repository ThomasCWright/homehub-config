# Requirements Checklist: Dialysis Timer Refinement (meta#7)

This document tracks validation of requirements from `spec.md` before handoff to `/speckit-plan`.

## Capabilities by Feature Type

### Mobile & Desktop Web Interface (Capability: `web-interface`)

#### Requirement Validation

- [ ] **FR-001** Next Event Label ("Half Time" or "Finish") displayed in real-time
- [ ] **FR-002** Countdown to Next Event shown in large Minutes format
- [ ] **FR-003** Wall-clock time of Next Event in Europe/London (HH:MM)
- [ ] **FR-004** Remaining Treatment Time Countdown displayed in H:M:S format
- [ ] **FR-005** Next Event determined by comparing RTT to TTT/2 (97.5 min) threshold: displays "Half Time" when RTT > 97.5 min, "Finish" otherwise
- [ ] **FR-006** End Warning alert triggered when remaining time ≤ 15 minutes
- [ ] **FR-007** Input fields disabled during running/paused states
- [ ] **FR-008** Input fields enabled only in idle state
- [ ] **FR-009** UI auto-updates every second via polling (no manual refresh)
- [ ] **FR-010** Hours/Minutes inputs use numeric-only interaction on mobile
- [ ] **FR-011** Input controls visible at top of page when idle
- [ ] **FR-012** Next Event Display positioned above inputs when in progress

#### Non-Functional Validation

- [ ] **NFR-001** Mobile responsive design with viewport meta tag
- [ ] **NFR-002** 95%+ contrast ratio on dark theme backgrounds
- [ ] **NFR-003** Auto-poll every second for real-time updates


### Backend Implementation (Capability: `backend-go`)

#### Database & API Requirements

- [ ] SQLite schema supports states: idle, running, paused, finished
- [ ] Columns: id, status, total_seconds, started_at, paused_at, accumulated_paused_seconds
  - `total_seconds` stores remaining treatment time (RTT) from user input or default TTT on reset
- [ ] Endpoint for GET `/status` returning JSON with countdown, Next Event label (Half Time/Finish), and wall-clock time
- [ ] Endpoint for POST `/reset` to restore total_seconds = 11700 (TTT) and enable input fields
### Content Validation

<!--
  Fill out checklists based on `specs/<capability>/spec.md` sections.
  Each capability (web-interface, backend-go, etc.) gets its own checklist.
-->

#### Review Sign-offs

- [ ] All functional requirements reviewed and marked complete
- [ ] Non-functional requirements validated against constraints
- [ ] Success criteria measurable and achievable
- [ ] Edge cases documented with handling strategies
- [ ] Assumptions reasonable and documented


### Handoff Checklist

<!--
  Complete these before moving to /speckit-plan phase.
-->

- [ ] `spec.md` has YAML frontmatter with feature name and Vikunja refs
- [ ] User stories prioritized (P1/P2/P3) with testable acceptance criteria
- [ ] Requirements section includes functional and non-functional items
- [ ] Key entities defined with database schema or model contracts
- [ ] Success criteria are measurable without technology references
- [ ] Assumptions document reasonable defaults for unspecified details
- [ ] Next steps documented with clear action items
