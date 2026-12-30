---
feature: vikunja-sync
status: active
vikunja_refs:
  - initial Go CLI port (done)
  - Vikunja-only MCP server separation (active)
---

# Specification for Refactoring scripts/post-commit-vikunja.py into a Static Go CLI Binary

## Overview & Context

The current implementation of the Vikunja task synchronization is done using a Python script (`scripts/post-commit-vikunja.py`). This specification outlines the process of refactoring this script into a single static Go CLI binary (`cmd/vikunja-sync/main.go`), which will be compiled to `/opt/homehub/vikunja-sync` with `CGO_ENABLED=0`. The new binary will act as both a Git post-commit hook and a bi-directional bridge between Vikunja v2.8.0 and the Spec Kit. The binary will support subcommands: `commit`, `pull <id>`, `push <id> <bucket> [comment]`, and `board`. The binary will preserve the loading of `/etc/homehub/refiner.env`, handle HTTP 500 database locked retries, and support PUT comments and POST done=true.

## User Scenarios & Testing

### User Story 1: Committing Changes

**Given**: A developer has made changes to the codebase and committed them to the repository.
**When**: The Git post-commit hook is triggered.
**Then**: The `vikunja-sync commit` command is executed, which updates the corresponding Vikunja task with the latest commit information.

### User Story 2: Pulling a Task

**Given**: A developer wants to pull a specific task from Vikunja to work on.
**When**: The developer runs the `vikunja-sync pull <id>` command.
**Then**: The task with the specified ID is fetched from Vikunja and the necessary environment variables are loaded from `/etc/homehub/refiner.env`.

### User Story 3: Pushing a Task

**Given**: A developer has completed a task and wants to mark it as done in Vikunja.
**When**: The developer runs the `vikunja-sync push <id> <bucket> [comment]` command.
**Then**: The task is updated in Vikunja with the provided bucket and comment, and the task is marked as done.

### User Story 4: Board View

**Given**: A developer wants to view the current status of all tasks in Vikunja.
**When**: The developer runs the `vikunja-sync board` command.
**Then**: The current status of all tasks is displayed, and the developer can see which tasks are pending, in progress, or completed.

## Edge Cases & Error Handling

### Edge Case 1: Database Locked

**Given**: The database is currently locked due to a previous operation.
**When**: The `vikunja-sync` command is executed.
**Then**: The command should retry the operation after a short delay until the database is no longer locked.

### Edge Case 2: Invalid Task ID

**Given**: A developer tries to pull or push a task with an invalid task ID.
**When**: The `vikunja-sync pull <id>` or `vikunja-sync push <id> <bucket> [comment]` command is executed.
**Then**: The command should return an error message indicating that the task ID is invalid.

## Functional Requirements

- **FR-001**: The `vikunja-sync` binary should be compiled as a static Go binary with `CGO_ENABLED=0`.
- **FR-002**: The binary should be placed in `/opt/homehub/vikunja-sync`.
- **FR-003**: The binary should act as a Git post-commit hook.
- **FR-004**: The binary should support the `commit`, `pull <id>`, `push <id> <bucket> [comment]`, and `board` subcommands.
- **FR-005**: The binary should load environment variables from `/etc/homehub/refiner.env`.
- **FR-006**: The binary should handle HTTP 500 database locked retries.
- **FR-007**: The binary should support PUT comments and POST done=true.

## Success Criteria

- **SC-001**: The `vikunja-sync` binary should be successfully compiled and placed in `/opt/homehub/vikunja-sync`.
- **SC-002**: The binary should correctly act as a Git post-commit hook.
- **SC-003**: The binary should support all specified subcommands.
- **SC-004**: The binary should load environment variables from `/etc/homehub/refiner.env`.
- **SC-005**: The binary should handle database locked retries.
- **SC-006**: The binary should support PUT comments and POST done=true.
- **SC-007**: The binary should be able to pull, push, and view tasks in Vikunja.
