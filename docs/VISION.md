# Fedora HomeHub — System Vision, Functional Specification & Gap Pipeline

**Document Status:** Active Roadmap (v7 Planning)  
**Companion Baseline:** `docs/ARCHITECTURE.md` (v6)  
**Execution Board:** Vikunja (`http://192.168.0.119:3456`)

---

## 1. Executive Mission & Core Principles

**Fedora HomeHub** unifies household media broadcasting, personal task management, local AI inference, and voice-driven home orchestration under a lean, self-hosted architecture:

1. **Zero-Docker Simplicity:** Control-plane services run natively via `systemd` without container daemon overhead.
2. **Split Power & Compute:** The low-power Fedora server (`192.168.0.119`) runs 24/7 as the always-on orchestrator; the Windows 11 workstation (`win-desktop`) serves as on-demand GPU/CPU muscle.
3. **Self-Healing Automation:** Pipelines enforce input sanitization, safety thresholds, and failure alerts.
4. **Docs-as-Code + Execution Board:** Architecture and goals live in Git (`~/homehub-config/docs/`); actionable tasks live in Vikunja.

---

## 2. Target Functional Pillars

* **Pillar 1 — Unified Household Portal:** Zero-friction browser dashboard on port 80 with dynamic LAN/mDNS routing, plus optional read-only docs/status views.
* **Pillar 2 — Resilient Live TV & DVR:** Reliable UK Freeview (`uk-Waltham`) + IPTV playback and 7-day guide in Jellyfin, with automated post-recording media processing (optional ad-skipping/transcoding on `win-desktop`).
* **Pillar 3 — Personal & Household Project Tracker:** Private Vikunja instance backing a structured gap-closing workflow between current capabilities and target vision.
* **Pillar 4 — Web-Driven Ops & Power-Managed Compute:** One-click OliveTin actions capable of waking `win-desktop` via Wake-on-LAN (WoL), running batch/GPU workloads, and allowing clean idle sleep.
* **Pillar 5 — Local LLM & Voice Activation Pipeline:** Always-listening low-power voice wake/intent routing on the control plane (or satellite mic) that dispatches heavy STT/LLM/TTS inference to `win-desktop` Ollama models—and triggers HomeHub actions (OliveTin scripts, Vikunja tasks, media controls).

---

## 3. Gap-Closing Pipeline (Current vs. Target State)

Every item in the **Gap / Next Action** column maps directly to an actionable task in Vikunja.

| Domain | Current State (`ARCHITECTURE.md` v6) | Target State (`VISION.md` v7+) | Gap / Closing Action | Vikunja Project |
| :--- | :--- | :--- | :--- | :--- |
| **Docs & Governance** | Static PDFs (`docs/`); ad-hoc task creation. | Living Markdown (`ARCHITECTURE.md` + `VISION.md`) linked to a structured Vikunja board. | Commit Markdown specs, set up Vikunja Kanban pipeline, enforce Definition of Done. | `Meta: HomeHub Governance` |
| **Security & Hardening** | Plain HTTP on LAN; OliveTin custom command exposed; Vikunja registration toggle pending. | Locked-down Vikunja registration; authenticated OliveTin; local HTTPS via Caddy. | Disable Vikunja open registration; add Caddy Basic Auth / TLS internal; restrict custom SSH commands. | `Infra: Core Control Plane` |
| **Observability & Backups** | Manual timer/storage checks in OliveTin; local-only `03:30` backups. | Automated push alerts on timer/EPG failure; verified off-site backup copy. | Add systemd `OnFailure=` webhook (ntfy/Discord) for EPG & backup units; configure off-site sync. | `Infra: Core Control Plane` |
| **Compute Power Lifecycle** | SSH fails fast (`4s`) if `win-desktop` is asleep; manual wake required. | Automated Wake-on-LAN (WoL) before compute dispatch + idle sleep policy. | Create WoL + SSH readiness wrapper script in `scripts/` and wire into OliveTin actions. | `Compute: Windows Worker` |
| **Local LLM Workflows** | Manual OliveTin button (`List Local Ollama Models`) and raw custom SSH command. | Curated, repeatable Ollama pipelines (e.g., document summarization, DVR metadata/cleanup, API endpoint). | Standardize Ollama API reachability from Fedora (`192.168.0.119` -> `win-desktop:11434`) and build first automated workflow. | `AI & Voice: Local Assistant` |
| **Voice Activation** | Not yet implemented. | Hands-free voice wake-word & intent pipeline connected to local LLMs and OliveTin/Vikunja actions. | Define hardware/mic topology, deploy lightweight wake-word/Wyoming listener on Fedora, route heavy STT/LLM/TTS to `win-desktop`. | `AI & Voice: Local Assistant` |

---

## 4. Vikunja Execution Workflow (Definition of Done)

To keep `ARCHITECTURE.md`, `VISION.md`, and Vikunja synchronized:

1. **Kanban Stages:** `Backlog (Ideas)` -> `Ready (Next Up)` -> `In Progress` -> `Verify & Document` -> `Done`.
2. **Traceability:** Reference the Vikunja task ID (e.g., `[#14]`) in Git commit messages inside `~/homehub-config`.
3. **Definition of Done (DoD):** A task moves to **Done** only when:
   * Configuration/scripts are tested and committed to `~/homehub-config`.
   * `docs/ARCHITECTURE.md` is updated if system behavior, ports, timers, or paths changed.
   * `docs/VISION.md` Gap Table row is updated to reflect the new baseline.
