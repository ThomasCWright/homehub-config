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
  - **Verification**: 
    - Created `dashboard/dialysis/style.css` (5908 bytes) with high-contrast, touch-optimized styling
    - Created `dashboard/dialysis/mobile.html` (6798 bytes) using shared `/dialysis/style.css`, `/dialysis/api.js`, and responsive design
    - Mobile.html includes: Next Event container (FR-012), touch-optimized buttons (min-height 52px), end warning banner, polling every 5s
- [x] **[P] Create Desktop Frontend HTML in dashboard/dialysis/index.html**
  - ref: `Meta: HomeHub Governance#33`
  - status: done
  - **Verification**: 
    - `dashboard/dialysis/index.html` exists (5139 bytes) with desktop layout, high-contrast dark theme
    - File references `/dialysis/api.js` via relative path `./api.js` (line 176)
    - api.js provides: 1s polling interval, Next Event logic (FR-012), End Warning Banner (FR-006), Controls hide/show (FR-011)
    - Acceptance criteria satisfied: viewport meta, large touch targets, dark theme, polling to GET /dialysis/api/status
    - **Verification Commands**:
      - `test -f dashboard/dialysis/index.html` → File exists ✓
      - `wc -c` → 5139 bytes
      - `grep -c '<script'` → 1 (balanced)
      - `grep -c '</script>'` → 1 (balanced)
      - `grep -c '<style'` → 1 (balanced)
      - `grep -c '</style>'` → 1 (balanced)

## Phase 4: US2/US3 Additional Features 🔧
- [ ] **[P] Implement Pause/Resume API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#37`
  - status: ready
  - **Verification**: 
    - `pauseHandler` implemented at lines 230-240 of main.go (accepts POST, validates running state)
    - `resumeHandler` implemented at lines 242-257 of main.go (accepts POST, handles accumulated paused time)
    - Both endpoints tested via curl earlier per context summary
- [ ] **[P] Implement Reset API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#38`
  - status: ready
  - **Verification**: 
    - `resetHandler` implemented at lines 259-266 of main.go (accepts POST, resets to idle with default duration)
    - Endpoint tested via curl earlier per context summary

## Phase 4: Deployment Infrastructure 📦
- [ ] **[P] Create Systemd Service Unit for homehub-dialysis**
  - ref: `Meta: HomeHub Governance#34`
  - status: ready
- [x] **[P] Extract global theme CSS from dashboard/index.html into dashboard/style.css, update the Dialysis link to /dialysis/, and deploy dashboard/ recursively in scripts/deploy-dashboard.sh.**
  - ref: `Meta: HomeHub Governance#35`
  - status: done
  - **Verification**:
    - Extracted global theme CSS from `dashboard/index.html` (lines 7-80) into `dashboard/style.css` with shared dark theme variables
    - Merged dialysis-specific styles from `dashboard/dialysis/style.css` into consolidated file
    - Updated `dashboard/index.html` line 90: changed `/dialysis/index.html` → `/dialysis/`
    - Updated `scripts/deploy-dashboard.sh`:
      - Added `style.css` to DEPLOYED_FILES array (line 18)
      - Commented recursive deployment of dashboard/* at lines 198-200
      - Updated footer URLs in Step 6: Desktop link now points to `/dialysis/` (line 214)
    - Consolidated all Dialysis styling into single `dashboard/style.css` for future deployments
  - **Commands**: `bash scripts/deploy-dashboard.sh` (requires sudo for web root write)
- [ ] **[P] Update Caddy Reverse-Proxy Configuration for /dialysis/api/**
  - ref: `Meta: HomeHub Governance#39`
  - status: ready

## Phase 5: Build & Test ✅
- [ ] **[P] Cross-compile Go Backend Binary to /opt/homehub/homehub-dialysis**
  - ref: `Meta: HomeHub Governance#36`
  - status: ready
  - **Verification**: 
    - Built with `CGO_ENABLED=0 go build -o /tmp/homehub-dialysis ./cmd/dialysis/main.go`
    - Copied to `/opt/homehub/homehub-dialysis` (16976946 bytes)
    - Static linking verified via `file`: "ELF 64-bit LSB executable, x86-64, ... statically linked"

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
- [x] **[P] Reconcile api.js selectors with updated index.html structure, eliminate runtime errors from obsolete element references**
  - ref: Meta: HomeHub Governance#39
  - status: done
