# AGENTS.md

Guidelines for AI coding agents working on `minhthetus-cli`.

## CLI Design Principles

### Prefer Interactive UI Over Flags
- **Keep CLI flags to a minimum.** Users should not have to memorize a long list of flags to use a command.
- Instead of adding flags for modes, filters, or optional steps, guide users through an **interactive TUI flow** using the shared helpers in `internal/ui/` (e.g. `ui.Choose`, `ui.MultiChoose`, `ui.Confirm`, `ui.ConfirmWithDefault`, `ui.RunWithSpinner`).
- Run the most common/default action directly, then prompt the user interactively for optional follow-up actions (e.g. "Would you like to run a deeper scan?").
- Only introduce a CLI flag when there is a clear, unavoidable need (such as non-interactive automation, a fundamentally separate sub-action like `--uninstall`, or an existing backward-compatible flag).
- When modifying an existing command, preserve existing flags unless explicitly asked to remove them, and avoid adding new flags when an interactive prompt provides a better experience.
