---
name: plan
description: Generate technical plan.md from spec.md and move Vikunja ticket to Ready
alwaysApply: false
---
You are running the GitHub Spec Kit `/plan` workflow.

User input:
{{{ input }}}

Follow these steps in order:

1. **Read Template, Spec & Existing Code (Continue Built-in File Tools):**
   - Extract the feature folder or Vikunja ref (plus any extra user instructions) from the user input above.
   - Read `.specify/templates/plan-template.md` (if present) and the active `specs/<feature_dir>/spec.md`.
   - Read any existing source files referenced in `spec.md` so the technical plan is 100% grounded in real code.

2. **Technical Completeness Check:**
   - If `spec.md` has unresolved `[NEEDS CLARIFICATION]` markers or critical architectural choices cannot be determined from existing files, **STOP** and ask 2–4 concise questions with recommended defaults before writing `plan.md`. Otherwise, proceed immediately.

3. **Write `plan.md` (Continue Built-in File Tool):**
   - Use Continue's built-in `create_new_file` tool to write a complete technical plan into `specs/<feature_dir>/plan.md` obeying the HomeHub Constitution (standard-library Go, `CGO_ENABLED=0`, `/opt/homehub/`, native `systemd`, zero Docker/Python).
   - Cover Architecture & File Impact, Data Models/Interfaces, Implementation Phases, and Verification Strategy.

4. **Update Vikunja (Vikunja MCP):**
   - Call `vikunja_push` (`ref` from `spec.md`, `bucket: "Ready"`, `comment: "Technical plan generated in Spec Kit"`).
   - Stop immediately after writing `plan.md` and summarize the architecture in 3 bullet points.
