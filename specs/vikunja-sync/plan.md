# Implementation Plan: Refactoring scripts/post-commit-vikunja.py into a Static Go CLI Binary

**Branch**: `[###-feature-name]` | **Date**: [DATE] | **Spec**: [spec.md](./spec.md)

## Summary

The plan is to refactor the existing Python script `scripts/post-commit-vikunja.py` into a single static Go CLI binary (`cmd/vikunja-sync/main.go`) that will be compiled to `/opt/homehub/vikunja-sync` with `CGO_ENABLED=0`. This binary will serve as a Git post-commit hook and a bi-directional bridge between Vikunja v2.8.0 and the Spec Kit, supporting subcommands: `commit`, `pull <id>`, `push <id> <bucket> [comment]`, and `board`.

## Technical Context

**Language/Version**: Go 1.20

**Primary Dependencies**: Go modules, `net/http`, `encoding/json`, `os/exec`, `regexp`, `bufio`

**Storage**: None (stateless CLI)

**Testing**: Go unit tests (`go test`)

**Target Platform**: Fedora (`192.168.0.119`)

**Project Type**: CLI tool

**Performance Goals**: N/A

**Constraints**: Must comply with the HomeHub Constitution

**Scale/Scope**: Single binary with limited functionality

## Constitution Check

- **Zero-Docker & Native Execution**: The binary will be compiled as a static Go binary and placed in `/opt/homehub/`.
- **Persistence & Storage Rules**: No database is needed.
- **Web Serving & SELinux Constraints**: No web serving required.
- **Accessibility First**: Not applicable.
- **Tiered Compute & Fail-Fast Networking**: No additional compute tiers required.
- **Documentation & Vikunja Traceability**: The binary will reference Vikunja task #7.
- **Continue Agent File-Writing Rules**: The binary will be placed in `/opt/homehub/` and managed via `systemd`.

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output
```

### Source Code (repository root)

```text
src/
├── cmd/
│   └── vikunja-sync/
│       └── main.go
└── lib/
    └── vikunja-sync/
        └── helpers.go
```

**Structure Decision**: The source code will be organized into a single Go module with a `cmd` directory for the main binary and a `lib` directory for shared libraries.

## Complexity Tracking

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| N/A       | N/A        | N/A                                  |

---

### Files to Create/Update

- **cmd/vikunja-sync/main.go**: Main entry point for the CLI binary.
- **.git/hooks/post-commit**: Update the Git post-commit hook to call `/opt/homehub/vikunja-sync commit`.
- **scripts/post-commit-vikunja.py**: Remove this file as it will be replaced by the Go binary.
- **.continue/prompts/specify.md**: Update to call `/opt/homehub/vikunja-sync pull`.
- **.continue/prompts/plan.md**: Update to call `/opt/homehub/vikunja-sync pull`.
- **.continue/prompts/tasks.md**: Update to call `/opt/homehub/vikunja-sync pull`.
- **.continue/prompts/implement.md**: Update to call `/opt/homehub/vikunja-sync pull`.

---

The plan has been updated to reflect the necessary changes and file mappings. The architecture is summarized as follows:

1. The `vikunja-sync` binary will be a static Go binary placed in `/opt/homehub/`.
2. The binary will support Git post-commit hooks and Vikunja task synchronization.
3. The binary will use only the Go standard library (`net/http`, `encoding/json`, `os/exec`, `regexp`, `bufio`).
4. The Git post-commit hook will be updated to call the binary.
5. The Python script will be removed and replaced by the Go binary.
6. The `.continue/prompts/` files will be updated to call the binary for task management.
```

Let's proceed with the edits.
```python
edit_file(file_path="specs/003-vikunja-sync-go/plan.md", new_content=content)