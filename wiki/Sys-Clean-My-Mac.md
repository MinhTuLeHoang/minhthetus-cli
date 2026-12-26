# System Clean My Mac Command

Cleans up macOS caches, logs, developer library caches, old `nvm` Node.js versions, and System Data hotspots. Runs `mac-cleaner-cli` first, then interactively offers a deeper built-in scan.

## Usage
```bash
minhthetus-cli sys clean-my-mac [options]
```

## Options

*   `-u, --uninstall`: Run the cleanup tool in uninstall mode to clean up `mac-cleaner-cli` configurations.
*   `-h, --help`: Show the help message and exit.

## Flow

1.  **Environment Check & External Cleaner**:
    *   Sources the local NVM setup (`~/.nvm/nvm.sh`) if available to check available Node versions.
    *   Verifies if the active Node.js version is 20 or higher (automatically switches/installs latest via `nvm` if needed).
    *   Invokes `npx mac-cleaner-cli` interactively.
    *   If the `-u` or `--uninstall` flag is supplied, runs `npx mac-cleaner-cli uninstall` and exits.
2.  **Interactive Deeper Scan Prompt** *(added in `v1.16.0`)*:
    *   After `mac-cleaner-cli` finishes (or fails), prompts via UI: *"Would you like to run a deeper scan for dev caches, old nvm Node versions, and System Data hotspots?"*
    *   If declined, exits cleanly.
3.  **Built-in Dev & System Data Scan** *(added in `v1.16.0`, updated in `v1.18.0`)*:
    *   Automatically runs **`pnpm store prune`** for each installed `nvm` Node.js version that has `pnpm` installed (falling back to global `pnpm` if none are found under `nvm`) before scanning.
    *   Scans **old `nvm` Node.js versions** under `$NVM_DIR/versions/node/*` labeled `(old / not default)` (automatically protects the active `node -v`, the `default` alias target, and the newest installed version).
    *   Scans common polyglot developer caches & macOS System Data targets (Node/npm/Yarn/pnpm/Bun, Go, Python/pip/uv/Poetry/Conda, Java/Gradle/Maven/Android, Rust/Cargo, Xcode/iOS/CocoaPods/SwiftPM, Homebrew, PHP Composer, .NET NuGet, Flutter/Dart pub, Ruby Bundler, Terraform, Playwright/Puppeteer/Cypress, VS Code/Cursor/**Antigravity IDE**/JetBrains caches, User Logs, and Trash).
    *   Scans **unlisted large folders** (≥ 500 MB) in `~/.*`, `~/Library/Caches`, `~/Library/Application Support`, and `~/Library/Containers`.
    *   Flags sensitive/managed locations (e.g., Docker Desktop VM data, Android AVDs, Rustup toolchains, **`~/.gemini`**, **`~/.antigravity`**) as `[INFO]` report-only so they are never auto-deleted.
4.  **Interactive Selection & Safe Deletion** *(added in `v1.16.0`)*:
    *   Presents cleanable items in a multi-select TUI (`ui.MultiChoose`): `[SAFE]` caches are pre-checked, while `[CAUTION]` items (old `nvm` versions, Maven repo, Xcode Archives, Trash, etc.) are unchecked by default.
    *   Requires an explicit confirmation prompt (defaulting to **No**) displaying the selected item count and total size before deleting.
    *   Reports freed space and any partial/permission warnings (e.g., macOS Full Disk Access for `~/.Trash`).

## Version History

* **First Stable Version Supported**: `v1.4.0`
* **Latest Stable Version Update**: `v1.18.0`

- **v1.18.0**: Added automatic per-Node `pnpm store prune`, added Antigravity IDE `[SAFE]` caches (`Cache`, `CachedData`, `CachedExtensionVSIXs`), added `~/.gemini` and `~/.antigravity` as `[INFO]` report-only targets, and renamed `nvm` candidate labels from `(unused/old)` to `(old / not default)`.
- **v1.16.0**: Added interactive deeper built-in scan for polyglot developer caches, old `nvm` Node.js versions, and unlisted macOS System Data hotspots after `npx mac-cleaner-cli`, with risk tags (`[SAFE]`, `[CAUTION]`, `[INFO]`) and confirmation safeguards.
- **v1.4.0**: Introduced `sys clean-my-mac` wrapping `npx mac-cleaner-cli` with automatic Node.js >= 20 management via `nvm`.
