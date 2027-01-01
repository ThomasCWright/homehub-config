# Fedora HomeHub — System Vision, Functional Specification & Gap Pipeline

**Document Status:** Active Roadmap (v7 Planning)  
**Companion Baseline:** `docs/ARCHITECTURE.md` (v6.4)  
**Execution Board:** Vikunja (`http://192.168.0.119:3456`)

---

## 1. Executive Mission & Core Principles

**Fedora HomeHub** unifies household media broadcasting, personal task management, local AI inference, and accessible voice-driven home orchestration under a lean, self-hosted architecture:

1. **Zero-Docker Simplicity:** Control-plane services run natively via `systemd` without container daemon overhead.
2. **Tiered Local-First Compute:** The living-room Fedora server (`Ryzen 9 PRO 8945HS`, `29 GiB RAM`, `Radeon 780M`) runs 24/7 and handles Tier 1 voice processing + compact local LLM inference (`3B–8B` models) independently; `win-desktop` provides Tier 2 heavy GPU compute on demand.
3. **Accessibility First (Elderly Parents):** Living-room voice workflows prioritize clarity, acoustic echo cancellation near the TV, zero-screen-navigation shortcuts, and resilient local fallbacks when `win-desktop` is asleep.
4. **Docs-as-Code + Execution Board:** Architecture and goals live in Git (`~/homehub-config/docs/`); actionable tasks live in Vikunja.

---

## 2. Target Functional Pillars

* **Pillar 1 — Unified Household Portal:** Zero-friction browser dashboard on port 80 with dynamic LAN/mDNS routing, plus optional high-contrast visual confirmation cards for living-room voice queries.
* **Pillar 2 — Resilient Live TV & DVR:** Reliable UK Freeview (`uk-Waltham`) + IPTV playback and 7-day guide in Jellyfin, with voice-accessible programme lookups, recording triggers, and automated post-recording processing.
* **Pillar 3 — Personal & Household Project Tracker:** Private Vikunja instance backing both system engineering tasks and everyday household shopping/reminder lists.
* **Pillar 4 — Web-Driven Ops & Power-Managed Compute:** One-click OliveTin actions capable of waking `win-desktop` via Wake-on-LAN (WoL), running batch/GPU workloads, and allowing clean idle sleep.
* **Pillar 5 — Two-Tier Voice Assistant & Local LLM Pipeline:**
  * **Tier 1 (Fedora Control Plane — Always-On):** Living-room USB Acoustic Echo Cancellation (AEC) speakerphone -> native Wake-Word (`openWakeWord`) -> fast local STT (`whisper.cpp` `base.en`/`small.en`) -> deterministic Intent Router + local Ollama fallback (`Qwen 2.5 3B` / `Llama 3.2 3B` or `7B` Q4) -> local neural TTS (`Piper`).
  * **Tier 2 (Windows 11 Worker — On-Demand):** Escalates complex reasoning, large-context summarization, or heavy media/AI jobs to `win-desktop` Ollama when awake (or wakes on demand).

---

## 3. Priority Living-Room Workflows (Elderly Parents)

1. **Plain-English TV Guide & Recording:** Query `/recordings/epg.xml` by voice (*"What's on BBC One tonight?"*, *"When is Countryfile on?"*, *"Record the news at six"*).
2. **Hands-Free Shopping Lists & Reminders:** Dictate items directly into a dedicated Vikunja household list (*"Add tea bags and milk to the shopping list"*, *"Read back my reminders"*).
3. **One-Phrase Self-Healing Ops:** Trigger safe maintenance routines without touching a phone or PC (*"Fix the TV guide"* -> runs sanitized EPG refresh and speaks confirmation).

---

## 4. Gap-Closing Pipeline (Current vs. Target State)

Every item in the **Gap / Next Action** column maps directly to an actionable task in Vikunja.

| Domain | Current State (`ARCHITECTURE.md` v6.4) | Target State (`VISION.md` v7+) | Gap / Closing Action | Vikunja Project |
| :--- | :--- | :--- | :--- | :--- |

| **Docs & Governance** | `ARCHITECTURE.md` & `VISION.md` initialized; 5 domain projects created in Vikunja; interactive Go Idea Refiner (`/refine.html` + `/opt/homehub/homehub-refiner` with live SSE token streaming) and Git `post-commit` Vikunja sync deployed. | Complete hardware baselines (including `win-desktop`) and active DoD tracking. | Record `win-desktop` specs when next awake; maintain DoD updates across `ARCHITECTURE.md` and `VISION.md`. | `Meta: HomeHub Governance` |
| **Security & Hardening** | Plain HTTP on LAN; OliveTin custom command exposed; Vikunja registration toggle pending. | Locked-down Vikunja registration; authenticated OliveTin; local HTTPS via Caddy. | Disable Vikunja open registration; add Caddy Basic Auth / TLS internal; restrict custom SSH commands. | `Infra: Core Control Plane` |
| **Observability & Backups** | Manual timer/storage checks in OliveTin; local-only `03:30` backups. | Automated push alerts on timer/EPG failure; verified off-site backup copy. | Add systemd `OnFailure=` webhook (ntfy/Discord) for EPG & backup units; configure off-site sync. | `Infra: Core Control Plane` |
| **Compute Power Lifecycle** | SSH fails fast (`4s`) if `win-desktop` is asleep; manual wake required. | Automated Wake-on-LAN (WoL) before compute dispatch + idle sleep policy. | Create WoL + SSH readiness wrapper script in `scripts/` and wire into OliveTin actions. | `Compute: Windows Worker` |
| **Voice & Tier 1 Local LLM** | **Phase 3B Active:** Native Ollama (`ollama.service`, `qwen2.5:7b` @ 100% GPU via Mesa RADV Vulkan `OLLAMA_IGPU_ENABLE=1`) deployed on Fedora; **Phase 3A/3C** (USB AEC speakerphone, STT/TTS, voice skills) not yet implemented. | Always-on living-room AEC speakerphone + native STT/TTS + local Ollama (`3B`/`7B`) fallback + parent skills (EPG, Vikunja lists, TV guide fix). | **Phase 3A:** Connect USB AEC speakerphone & test wake-word/STT/TTS.<br>**Phase 3B:** Wire automated Tier 1/Tier 2 voice router (Ollama already live on Fedora).<br>**Phase 3C:** Build EPG Q&A, Vikunja list, and EPG-fix voice skills. | `AI & Voice: Local Assistant` |
| **Dialysis Timer** | **Completed:** Binary: `/opt/homehub/homehub-dialysis` (built from `cmd/dialysis/main.go`, static CGO_ENABLED=0 Go binary with modernc.org/sqlite); Systemd unit: `homehub-dialysis.service` (localhost:8100); Caddy route: `/dialysis/api/*` -> localhost:8100; Database: `~/homehub-config/dialysis/dialysis.db` (added to scripts/nightly-backup.sh hot-backup list and .gitignore); Frontend: `dashboard/dialysis/index.html` + featured card on `dashboard/index.html` (high-accessibility elderly-friendly UI showing Next Event Half Time / Finish, countdown in minutes + MM:SS, exact Europe/London HH:MM wall-clock times, and 15-min End Warning banner). | N/A | N/A | N/A |

---

## 5. Vikunja Execution Workflow (Definition of Done)

To keep `ARCHITECTURE.md`, `VISION.md`, and Vikunja synchronized:

1. **Kanban Stages:** `Backlog` -> `Ready` -> `In Progress` -> `Verify & Document` -> `Done`.
2. **Traceability:** Reference the Vikunja task ID (e.g., `[#14]`) in Git commit messages inside `~/homehub-config`.
3. **Definition of Done (DoD):** A task moves to **Done** only when:
   * Configuration/scripts are tested and committed to `~/homehub-config`.
   * `docs/ARCHITECTURE.md` is updated if hardware, ports, timers, or paths changed.
   * `docs/VISION.md` Gap Table row is updated to reflect the new baseline.
