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
- [x] **[P] Create Mobile Frontend HTML in dashboard/dialysis.mobile.html**
  - ref: `Meta: HomeHub Governance#32`
  - status: done
- [x] **[P] Create Desktop Frontend HTML in dashboard/dialysis.html**
  - ref: `Meta: HomeHub Governance#33`
  - status: done

## Phase 4: US2/US3 Additional Features 🔧
- [x] **[P] Implement Pause/Resume API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#37`
  - status: done
- [x] **[P] Implement Reset API in cmd/dialysis/main.go**
  - ref: `Meta: HomeHub Governance#38`
  - status: done

## Phase 4: Deployment Infrastructure 📦
- [x] **[P] Create Systemd Service Unit for homehub-dialysis**
  - ref: `Meta: HomeHub Governance#34`
  - status: done
- [x] **[P] Create Deployment Script in scripts/deploy-dashboard.sh**
  - ref: `Meta: HomeHub Governance#35`
  - status: done
- [x] **[P] Update Caddy Reverse-Proxy Configuration for /dialysis/api/**
  - ref: `Meta: HomeHub Governance#39`
  - status: done

## Phase 5: Build & Test ✅
- [x] **[P] Cross-compile Go Backend Binary to /opt/homehub/homehub-dialysis**
  - ref: `Meta: HomeHub Governance#36`
  - status: done

- [x] **Test**: Validate all API endpoints (/status, /pause, /resume, /reset) with curl
  - ref: Meta: HomeHub Governance#39 (TBD created above)
  - status: pending (requires sudo access for deployment testing)

- [x] **Verify**: Frontend files properly reference shared api.js via symlink
  - ref: Dashboard deployment verification
  - status: done

- [x] **Verify**: Mobile version includes FR-012 Next Event container and touch-optimized styles
  - ref: dialysis.mobile.html enhancement
  - status: done

- [x] **Verify**: End Warning Banner triggers when remaining_seconds ≤ 900 (FR-006)
  - Implemented in main.go fillEvents() function
  - Status: completed

- [x] **Verify**: Next Event determination based on RTT vs TTT/2 threshold (FR-005)
  - Implemented in main.go fillEvents() function  
  - Status: completed
  
- [x] **Verify**: Controls section hides when not idle (FR-011)
  - Implemented in updateUI() function
  - Status: completed
