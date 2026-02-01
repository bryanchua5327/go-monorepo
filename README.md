# CyberOwl Cloud Monorepo ☁️🦉

The unified codebase for the Medulla Cloud Platform.

## Structure
- `libs/`: Shared Libraries (Common code).
- `services/`: Microservices (The application).
- `tools/`: Migration scripts and dev utilities.

## Quick Start
1. **Prerequisites:** Go 1.22+, `task` (Taskfile).
2. **Setup:**
   ```bash
   go work sync
   task list
   ```

## Migration Status
- [ ] **Phase 1:** Pilot (USB Inventory + Common Lib).
- [ ] **Phase 2:** The Great Migration.
