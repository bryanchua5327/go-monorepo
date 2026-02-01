# Agent-Friendly Workflows (CyberOwl Cloud)

This repo is designed to be maintained by Humans AND AI Agents.

## 1. Documentation is Prompting
We treat `README.md` and `STRUCTURE.md` as **System Prompts**.
- **Rule:** Every service MUST have a `service.md` describing its Business Logic, not just code.
- **Why:** An Agent can read `services/usb/service.md` and instantly understand *what* to fix, without guessing.

## 2. The "Migration Agent" Workflow
We have standardized the migration process so you can assign it to an Agent.

**Prompt Template:**
> "Agent, migrate the `go-file-inventory` service.
> 1. Read `tools/migration-guide.md`.
> 2. Execute Step 1 (Copy files).
> 3. Run the `depguard` linter to check for broken imports.
> 4. Generate the `release-please` config entry."

## 3. The "Refactor Agent" Workflow
When you change a shared library (`libs/utils`), an Agent can fix the consumers.

**Prompt Template:**
> "I updated `libs/utils/logger`.
> Run `task list` to find all services.
> For each service, check if it uses `logger.Info`.
> If yes, update it to `logger.InfoContext(ctx, ...)` and run tests."

## 4. Tooling for Agents
- **`Taskfile.yml`** is the Agent's API.
    - Agents struggle with complex shell commands.
    - Agents thrive on `task build` and `task test`.
- **Linter Output:** We configure `golangci-lint` to output **JSON**. Agents parse JSON errors better than human text.

## 5. Future: "The Keeper" (Cron)
- Setup a nightly Cron Job where an Agent:
    1.  Reads `go.work`.
    2.  Checks for dependency drift.
    3.  Runs `go get -u` on dependencies.
    4.  Opens a PR if tests pass.
