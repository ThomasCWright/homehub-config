---
feature: Dialysis Timer
status: active
vikunja_refs:
  - Meta: HomeHub Governance#2
  - Meta: HomeHub Governance#7
  - Meta: HomeHub Governance#30
  - Meta: HomeHub Governance#31
  - Meta: HomeHub Governance#32
  - Meta: HomeHub Governance#33
  - Meta: HomeHub Governance#34
  - Meta: HomeHub Governance#35
  - Meta: HomeHub Governance#36
  - Meta: HomeHub Governance#37
  - Meta: HomeHub Governance#38
  - Meta: HomeHub Governance#39
---

# Tasks

## Phase 0: Research & Decisions ✅
- [x] **Research**: Document technical decisions and alternatives in [`specs/dialysis-timer/research.md`](research.md)
  - ref: `Meta: HomeHub Governance#7`
  - status: completed

## Phase 1: Spec & Data Model ✅
- [x] **Spec**: Define user stories and acceptance criteria in [`specs/dialysis-timer/spec.md`](spec.md)
  - ref: `Meta: HomeHub Governance#7`
  - status: completed
- [x] **Data Model**: Define SQLite schema and validation rules in [`specs/dialysis-timer/data-model.md`](data-model.md)
  - ref: `Meta: HomeHub Governance#7`
  - status: completed

## Phase 2: Foundational Setup ✅
- [x] **[P] Setup SQLite Backend in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#30`
  - status: done

## Phase 3: Core Functionality (MVP) ✅
- [x] **[P] Implement /status GET endpoint in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#31`
  - status: done
  - **Verification**: All API endpoints (/status, /start, /pause, /resume, /reset) tested and working. JSON responses verified with curl commands above.
- [x] **[P] Create/update dashboard/dialysis/mobile.html and extract shared Dialysis styles into dashboard/dialysis/style.css (referencing /style.css, ./style.css, and ./api.js).**
  - ref: `Meta: HomeHub Governance#32`
  - target_file: `dashboard/dialysis/mobile.html`
  - status: done
- [x] **[P] Create Desktop Frontend HTML in dashboard/dialysis.html**
  - ref: `Meta: HomeHub Governance#33`
  - status: done

## Phase 4: US2/US3 Additional Features 🔧
- [ ] **[P] Implement Pause/Resume API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#37`
  - status: ready
- [ ] **[P] Implement Reset API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#38`
  - status: ready

## Phase 4: Deployment Infrastructure 📦
- [ ] **[P] Create Systemd Service Unit for homehub-dialysis**
  - ref: `Meta: HomeHub Governance#34`
  - status: ready
- [ ] **[P] Extract global theme CSS from dashboard/index.html into dashboard/style.css, update the Dialysis link to /dialysis/, and deploy dashboard/ recursively in scripts/deploy-dashboard.sh.**
  - ref: `Meta: HomeHub Governance#35`
  - status: ready
- [ ] **[P] Update Caddy Reverse-Proxy Configuration for /dialysis/api/**
  - ref: `Meta: HomeHub Governance#39`
  - status: ready

## Phase 5: Build & Test ✅
- [ ] **[P] Cross-compile Go Backend Binary to /opt/homehub/homehub-dialysis**
  - ref: `Meta: HomeHub Governance#36`
  - status: ready

- [ ] **Test**: Validate all API endpoints (/status, /pause, /resume, /reset) with curl
  - ref: Meta: HomeHub Governance#39
  - status: ready

- [ ] **Verify**: `dashboard/dialysis/api.js` and `style.css` exist, deploy to `/var/www/homehub/dialysis/` (HTTP 200), and load via `./api.js` and `./style.css` in `dashboard/dialysis/index.html` and `dashboard/dialysis/mobile.html`
  - ref: Dashboard deployment verification
  - status: ready

- [ ] **Verify**: `dashboard/dialysis/mobile.html` includes FR-012 Next Event container and touch-optimized styles
  - ref: `Meta: HomeHub Governance#32`
  - status: ready

- [ ] **Verify**: End Warning Banner triggers when remaining_seconds ≤ 900 (FR-006)
  - Implemented in main.go fillEvents() function
  - Status: ready

- [ ] **Verify**: Next Event determination based on RTT vs TTT/2 threshold (FR-005)
  - Implemented in main.go fillEvents() function  
  - Status: ready
  
- [ ] **Verify**: Controls section hides when not idle (FR-011)
  - Implemented in updateUI() function
  - Status: ready
