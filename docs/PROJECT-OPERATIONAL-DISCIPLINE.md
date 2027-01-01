# Project Operational Discipline

**Vikunja State Management Guide for Fedora HomeHub Engineering**

**Status:** Baseline Reference (v1)  
**Companion Documents:** [`docs/ARCHITECTURE.md`](../docs/ARCHITECTURE.md), [`docs/VISION.md`](../docs/VISION.md), [`docs/CONSTITUTION.md`](../docs/CONSTITUTION.md)  
**Purpose:** Prevent state drift between Vikunja buckets and `tasks.md` completion states

---

## 📋 Executive Summary

This guide provides best practices for keeping Vikunja ticket buckets aligned with the actual task completion states defined in feature `tasks.md` files. Following these guidelines prevents:
- Parent tickets marked `Done` while child tasks remain incomplete
- Tickets incorrectly placed in `Backlog`, `Ready`, or `Done` buckets
- Inconsistent state between documentation and project tracking system

---

## ✅ Core Principle: Match Bucket to Task Status

**A ticket's Vikunja bucket must match its completion status in the corresponding `tasks.md` file.**

The mapping is:

| Vikunja Bucket | `tasks.md` Pattern | Meaning |
|---------------|-------------------|----------|
| `Backlog` | Task listed in Backlog section OR not yet referenced in active phase | Work pending initial planning/research |
| `Ready` | `- [ ] #<ref>` in active development phase (Phase 3+) | Planned but implementation pending |
| `Done` | `- [x] #<ref>` with `status: done` | Implementation complete, verified & documented |

---

## 🔑 Key Rules

### **1. Parent-Child Relationship Rule (Most Critical)**

**A parent ticket cannot be `Done` until ALL of its descendant subtasks are complete and properly aligned.**

Before moving a parent ticket:
1. List all lineage entries in the parent ticket (`vikunja pull <parent-ref>`)
2. Verify each child's bucket matches its status in `tasks.md`
3. If any child is incomplete or misaligned, move that child first
4. Only then can the parent reach its target bucket state

**Example violation (what we just fixed):**
- Parent #7 was marked `Done` in Vikunja
- But children #32, #34, #35, #39 were still incomplete with status `ready`
- **Fix:** Move children to their target buckets first, THEN adjust parent if needed

---

### **2. Per-Feature Context Matters**

Each feature capability (e.g., `dialysis-timer`, future features) may have different bucket expectations:

```
## Completed Phases (✅)
  → Tickets can be in Done bucket
  → tasks.md shows [x] and status: done

## Active Phases (🟡/⚙️/📦)
  → Tickets should be in Ready bucket  
  → tasks.md shows [] with status: ready
```

**Never assume a feature's completion based on partial work.**

### ✅ Step 2.5: Mandatory Acceptance Criteria Verification (Required for `Done`)
Before moving any ticket to `Done`:
1. Pull the ticket (`vikunja pull "<ticket-ref>"`) and read its Acceptance Criteria (AC).
2. Execute concrete, non-mocked checks against the live service/UI for **every** AC item:
   - **Backend/API:** `curl -sf` status codes, JSON payload validation, SQLite persistence checks.
   - **Frontend/UI:** Balanced HTML/CSS/JS tag check, live Caddy HTTP `200` check, and visual/DOM confirmation that no raw code or broken layout renders.
3. Post the exact test command and passing result as a comment on the Vikunja ticket.
4. **If any AC fails or cannot be tested:** Leave the ticket in `Verify & Document` (or `Ready`), log the failure, and halt.


---

### **3. Update Documentation Before Moving Ticket**

The correct order when completing ANY task:

1. ✅ First: Update `tasks.md` → change `- [ ] #ref` to `- [x] #ref`, set `status: done`
2. ✅ Second: Move Vikunja ticket with correct target bucket (`Done` or `Ready`)
3. ✅ Third: Verify alignment with checklist below
4. ✅ Fourth: Update parent if needed (only after all children aligned)
5. ✅ Fifth: If new capability → update `docs/ARCHITECTURE.md` and `docs/VISION.md`

**Never move a Vikunja ticket before updating `tasks.md` first!**

---

## 🔍 Pre-Move Checklist (Before Each `vikunja__push`)

Use this checklist before making ANY bucket change:

### ✅ Step 1: Locate Task Definition
```bash
grep -r "\*\*[<title-or-ref>]" specs/<feature-name>/tasks.md
```

Confirm the ticket title/ref exists in the feature's `tasks.md`.

### ✅ Step 2: Determine Target Status
Check `tasks.md` for this exact ref (e.g., `Meta: HomeHub Governance#34`):
- **Found `- [x] ... #N`** → Target bucket = `Done`
- **Found `- [ ] ... #N`** → Target bucket = `Ready`

### ✅ Step 3: Check Parent Lineage (For Subtasks)
```bash
vikunja pull "<ticket-ref>"
grep -A50 'lineage'
```
Verify parent ticket is not marked `Done` unless all children are complete and aligned.

**If parent shows `Done` but children show `- [ ]` status → parent must move first!**

### ✅ Step 4: Validate Against Siblings (For Parent Tickets)
1. List all immediate children of this parent ticket
2. Confirm each child's bucket matches its status in `tasks.md`
3. Only mark parent as complete when ALL descendants are aligned

---

## 🛠️ Common Mistakes & Fixes

### ❌ Mistake 1: Moving Parent Before Children Complete
**Scenario:** Marking parent ticket `Done` while children still have `ready` status

**Fix:**
```bash
# 1. Check all lineage entries first
vikunja pull "<parent-ref>" | grep -A50 'lineage'

# 2. Move each child to target bucket
vikunja push "<child-ref-1>" bucket="Ready"
vikunja push "<child-ref-2>" bucket="Ready"

# 3. NOW move parent (if appropriate)
vikunja push "<parent-ref>" bucket="Done"  # or Keep as Ready
```

### ❌ Mistake 2: Leaving in Backlog During Active Development
**Scenario:** Ticket has `ready` status in `tasks.md` but remains in `Backlog` bucket

**Fix:**
```bash
vikunja push "<ref>" bucket="Ready"
```

Move immediately upon reaching planning completion (Phase 3+).

### ❌ Mistake 3: Updating Vikunja Before tasks.md
**Scenario:** Moving ticket in Vikunja without updating `tasks.md` first

**Fix:** **Always reverse order.**
1. Update `tasks.md` with `- [x] #ref` and `status: done`
2. THEN move Vikunja ticket
3. If you already moved the ticket, update `tasks.md` before proceeding further

---

## 📊 Expected Bucket Distribution by Phase

For any feature under active development:

```
Done:     Completed phases (Phase 0-2 typically)
           └── Subtasks with [x] status and status: done

Ready:    Active implementation phases (Phase 3+)
           └── Subtasks with [] status and status: ready  ← Most common state

Backlog:  New feature proposals, initial research phase, or waiting on external dependencies
```

**Note:** Not every feature needs all three buckets. Use based on the actual development stage.

---

## 🔄 Post-Task Workflow (Standard Procedure)

After completing ANY work item:

1. **Update `tasks.md`**: Change `- [ ] #ref` to `- [x] #ref`, set `status: done`
2. **Move Vikunja ticket** with correct bucket from checklist above
3. **Verify alignment** using the pre-move checklist
4. **Update parent** if needed (only after all children aligned)
5. **Update documentation**: If new capability, update `docs/ARCHITECTURE.md` and `docs/VISION.md`

---

## 📝 Documentation Requirements (HomeHub Constitution v6.4 §6.2)

When completing a task:

1. ✅ Mark in `tasks.md` with `- [x] #ref` and set `status: done`
2. ✅ Update Vikunja ticket bucket
3. ✅ If new capability/feature → update `docs/ARCHITECTURE.md` and `docs/VISION.md`
4. ✅ Commit Git reference to feature's `tasks.md` with commit hash
5. ✅ Trigger `/opt/homehub/vikunja-sync commit` (if applicable)

---

## 📚 Related Documentation & Constitution References

- **[CONSTITUTION.md](../docs/CONSTITUTION.md) §6** - Documentation & Vikunja Traceability  
  > *"Every feature must reference a composite Vikunja task ID in Git commits to trigger `/opt/homehub/vikunja-sync commit`"*

- **ARCHITECTURE.md** - System service matrix and current baseline  
- **VISION.md** - Gap-closing pipeline and Definition of Done  

---

## 🧭 Quick Start

New to Vikunja on HomeHub? Follow these three steps:

1. Find your task in the feature's `tasks.md` → Check if it has `[x]` or `[ ]`
2. Use **Pre-Move Checklist** before calling `vikunja push`  
3. If you see inconsistencies, follow the **"Fix"** commands for common mistakes

*Last Updated: Alignment practices established December 2026*

```bash
# Check a task's target status (replace <ref> with actual ref)
grep "\*\*[<title-or-ref>]" specs/<feature>/tasks.md


# Get ticket details including lineage  
vikunja pull "<ticket-ref>"

# Move ticket to target bucket  
vikunja push "<ticket-ref>" bucket="Ready"   # or bucket="Done"
```

*Last Updated: Alignment practices established December 2026*
