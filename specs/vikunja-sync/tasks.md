# Task Checklist: Refactoring scripts/post-commit-vikunja.py into a Static Go CLI Binary

## Tasks

- [x] **T001**: Create `cmd/vikunja-sync/main.go` with the initial Go code for the binary.
- [x] **T002**: Implement the `commit` subcommand in `cmd/vikunja-sync/main.go`.
- [x] **T003**: Implement the `pull` subcommand in `cmd/vikunja-sync/main.go`.
- [x] **T004**: Implement the `push` subcommand in `cmd/vikunja-sync/main.go`.
- [x] **T005**: Implement the `board` subcommand in `cmd/vikunja-sync/main.go`.
- [x] **T006**: Update `.git/hooks/post-commit` to call `/opt/homehub/vikunja-sync commit`.
- [x] **T007**: Remove `scripts/post-commit-vikunja.py`.
- [x] **T008** (specify.md): Call vikunja-sync board (if no ID given) or vikunja-sync pull <id> to seed spec.md from Vikunja.
- [x] **T009** (plan.md): Call vikunja-sync push <id> "Ready" "Plan generated" (or comment on the card).
- [x] **T010** (tasks.md): Call vikunja-sync push <id> "Ready" "Tasks checklist ready" so the card is marked ready for build.
- [x] **T011** (implement.md): Call vikunja-sync push <id> "In Progress" at the start of execution and vikunja-sync push <id> "Verify & Document" when all tasks finish.
- [x] **T012**: Compile `cmd/vikunja-sync/main.go` to `/opt/homehub/vikunja-sync`.
- [x] **T013**: Test the binary to ensure it works as expected.
- [x] **T014**: Update documentation to reflect the new binary.
- [x] **T016**: Verify that all tasks are completed and the binary is functioning correctly.

