---
description: Create or update the feature specification from a natural language feature description or Vikunja ticket ref.
handoffs:
  - label: Build Technical Plan
    agent: speckit-plan
    prompt: Create a plan for the spec.
    send: false
  - label: Clarify Spec Requirements
    agent: speckit-clarify
    prompt: Clarify specification requirements
    send: false
---

## User Input

Look at the accompanying text in the user's message outside this workflow block—that text (e.g., `meta#7` or `inbox#9`) is the target Vikunja ticket reference or feature description.
- **If a Vikunja ref or feature text is present anywhere in the user's message:** Stay in **Act** mode and immediately proceed to Step 1 without asking the user to repeat it.
- **Only if no ticket ref or description exists anywhere in the message:** Ask the user for one.
- **STRICT SCOPE GUARD — NO APPLICATION CODE:** Do **NOT** create, edit, or scaffold any Go, HTML, JS, CSS, or bash application files (`cmd/`, `dashboard/`, `scripts/`, `speckit-backend/`). You may ONLY read existing source files for context and write `.specify/feature.json`, `specs/<capability>/spec.md`, and `specs/<capability>/checklists/requirements.md`.


## Outline
**Execution Mode:** Stay in **Act** mode and execute all steps end-to-end without pausing to ask for confirmation or clarification. Use informed defaults grounded in `docs/CONSTITUTION.md` and existing workspace files (`cmd/`, `dashboard/`), and only stop if a mandatory external action fails.

### Step 1: Mandatory Grounding, Parent Lineage & Project Triage
1. **Read `docs/CONSTITUTION.md`** using `read_file` and call `list_files` on `specs/` before creating any directory or file.
2. **Pull Active Ticket & Walk Parent Lineage (`vikunja` MCP):**
   - Call `pull` on the target Vikunja ref from the user's message.
   - Inspect the `lineage` array returned by `pull`. If `lineage` is non-empty, its **last entry** is the **root parent capability**—call `pull` on that root parent ref as well so you have the original baseline requirements.
   - If `lineage` is empty, call `search` using the **single core domain noun** from the ticket title to find any completed baseline (`Done`) or overlapping `Backlog`/`Ready` cards, and call `relate` (`ref`, `other_ref`, `kind: "related"`) if refining an earlier card.
3. **Project Triage (`vikunja` MCP):**
   - If the active card is in `Inbox`, call `projects` and move it to the best-fitting existing project via `move_project`, using the returned `<project#index>` ref going forward.
   - If no existing project fits, **STOP** and propose a new project name for approval before calling `create_project`.

### Step 2: Resolve Permanent Capability Directory & `.specify/feature.json`
1. **Determine `<capability>` (`docs/CONSTITUTION.md` Sections 8 & 9):**
   - If a root parent ticket or existing directory under `specs/` matches the domain (even if empty), you **MUST** reuse that exact parent capability slug (`specs/<capability>/`). **NEVER** create a sub-folder like `specs/<capability>-mobile/` for refinements or enhancements.
   - Only generate a new 2–4 word kebab-case capability slug when introducing a brand-new standalone capability with no existing parent or folder in `specs/`.
2. **Persist `.specify/feature.json` Immediately (`write_to_file`):**
   - Write `.specify/feature.json` right now so all downstream commands (`/speckit-clarify`, `/speckit-plan`, `/speckit-tasks`, `/speckit-implement`) locate `specs/<capability>` automatically:
     ```json
     {
       "feature_directory": "specs/<capability>"
     }
     ```
3. **Load Spec Template (`read_file`):**
   - Read `.specify/templates/spec-template.md` using `read_file` (do not run shell scripts just to read the template).

### Step 3: Inspect Existing Code & Write `specs/<capability>/spec.md`
1. **Inspect Existing Implementation (`read_file`):**
   - Call `list_files` on `cmd/` and `dashboard/`, then call `read_file` on any existing Go backend (`cmd/<app>/main.go`) and web frontend (`dashboard/<app>.html`) for this capability **before** writing `spec.md`.
2. **Write Complete `specs/<capability>/spec.md` (`write_to_file`):**
   - **Never run `touch` to create empty files**—use `write_to_file` directly.
   - Start with YAML frontmatter listing both the active ref and root parent ref (if any):
     ```yaml
     ---
     feature: <capability>
     status: active
     vikunja_refs:
       - <active project#index>
       - <root parent project#index>
     ---
     ```
   - **If `specs/<capability>/spec.md` does not exist yet (or is empty) while a `Done` parent ticket exists:** First reverse-engineer the baseline requirements from the `Done` parent ticket and live code (`cmd/`, `dashboard/`), then append clearly labeled refinement requirements (`FR-*`) for the active ticket in the same `write_to_file` pass.
   - **If `specs/<capability>/spec.md` already exists:** Preserve the baseline requirements, append the active ref to `vikunja_refs`, and add the new refinement requirements.
   - Keep `spec.md` focused on **WHAT** and **WHY** (no implementation code), using informed defaults (max 3 `[NEEDS CLARIFICATION]` markers only where no safe default exists).

### Step 4: Specification Quality Validation
1. **Create Spec Quality Checklist (`write_to_file`):** Generate `specs/<capability>/checklists/requirements.md` validating Content Quality, Requirement Completeness, and Feature Readiness.
2. **Validate & Resolve Clarifications:**
   - Review `spec.md` against `docs/CONSTITUTION.md` and the checklist; fix any non-clarification gaps via `replace_in_file`.
   - If `[NEEDS CLARIFICATION]` markers remain (max 3), present them sequentially (`Q1`, `Q2`, `Q3`) with suggested options (`A`, `B`, `C`, `Custom`) and recommended defaults, wait for user answers, integrate them into `spec.md`, and update `checklists/requirements.md`.

## Completion Report

Report completion to the user with:
- Active Vikunja ref and resolved root parent ref (if any)
- `SPECIFY_FEATURE_DIRECTORY` (`specs/<capability>`) and `.specify/feature.json` confirmation
- `SPEC_FILE` (`specs/<capability>/spec.md`) and `checklists/requirements.md` summary
- Confirmation that **zero application source files** (`cmd/`, `dashboard/`, `scripts/`) were modified
- Readiness for `/speckit-clarify` or `/speckit-plan` — **STOP here and wait for user instruction; do NOT auto-run handoffs.**
