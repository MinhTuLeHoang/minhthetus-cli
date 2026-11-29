# Git Tag Auto (`tag-auto`)

Auto-detects repository environments and tag patterns, lets you confirm or edit them interactively via a `.ts` config file, optionally groups non-prod environments, calculates the next semantic version, validates all target tags against local and remote before creating any tag, and creates/pushes each tag sequentially.

> Alias: `tag-dev-stg` is kept as a backwards-compatible command alias for `tag-auto`.

## Usage
```bash
minhthetus-cli git tag-auto [options]
```

## Options

*   `-P, --patch`: Increment the patch version (e.g. `1.0.0` → `1.0.1`).
*   `-N, --minor`: Increment the minor version (e.g. `1.0.0` → `1.1.0`).
*   `-M, --major`: Increment the major version (e.g. `1.0.0` → `2.0.0`).
*   `-m, --message <msg>`: Provide a custom tag message. Defaults to `Release v<version>` if omitted.
*   `-rc, --reconfig`: Reconfigure the repository's tag environments and groups.
*   `-h, --help`: Show the help message and exit.

## Configuration

- **Repository-Local Config (`.git/config`)**:
  *   `minhthetus.tag.config`: JSON object storing `environments` (mapping environment names to `{{version}}` patterns) and optional `groups` (combining multiple non-prod environments).
  *   Legacy `minhthetus.tag.sandbox` / `minhthetus.tag.prod` keys are automatically migrated if `minhthetus.tag.config` is not yet set.

- **Tag Pattern Syntax (`{{version}}`)**:
  *   `"v{{version}}"` → generates `v1.2.3`; matches `v1.2.3`, `v1.2.3-rebuild`, `v8.5.4.1`.
  *   `"stg-v{{version}}"` → generates `stg-v1.2.3`; matches `stg-v1.2.3`, `stg-v1.2.3-rebuild2`.
  *   `"v{{version}}-qc"` → generates `v1.2.3-qc`; matches any tag containing `v1.2.3-qc` (e.g. `abcv1.2.3-qc-rebuild12`).
  *   `"{{version}}"` → generates `1.2.3` (bare version without prefix); matches `1.2.3`, `8.5.4.1`, `1.2.3-rebuild`.

## Flow

1.  **Repository & Remote Sync**:
    *   Verifies the current directory is a Git repository with at least one commit at `HEAD`.
    *   Detects `origin` and runs `git fetch --tags` (or operates in local-only mode with a warning if no `origin` remote exists).
2.  **Environment Auto-Detection & Confirmation** (when unconfigured or `-rc/--reconfig` is passed):
    *   Scans `git tag -l` to detect existing environments and their tag patterns.
    *   Displays the detected environments and prompts: **`Yes`**, **`Not correct`**, or **`Quit`**.
        *   **`Yes`**: accepts the detected config and continues.
        *   **`Not correct`**: creates a temporary `.git/minhthetus-tag-config.ts` file with usage comments and the guessed `export const config = { ... }` object, then prompts **`Updated`** / **`Quit`** in the terminal so you can edit and save the `.ts` file before confirming.
    *   If 2 or more non-prod environments exist (e.g. `sandbox`, `staging`, `loadtest`), offers to **group** selected non-prod environments so they can be tagged together in one run.
    *   Saves the final configuration into `.git/config` (`minhthetus.tag.config`).
3.  **Target Selection**:
    *   Presents configured environments and groups in the UI: standalone environments (`prod`, ungrouped non-prod) first, then groups, then individual grouped environments at the end.
4.  **Version Detection & Increment**:
    *   Finds the highest semantic version across all patterns of the selected environment/group (falling back to `0.0.0`).
    *   Applies `-P`/`-N`/`-M`, or prompts interactively for `major`, `minor`, `patch` (default), or `custom`.
5.  **Metadata**:
    *   Uses `-m/--message` if provided, or prompts interactively (defaulting to `Release v<NEW_VERSION>`).
6.  **Pre-flight Conflict Check**:
    *   Checks all target tags across local and remote (`git ls-remote --tags origin`) **before** creating any tag, offering conflict resolution options if any tag already exists.
7.  **Sequential Tagging & Independent Push**:
    *   Creates and pushes each target tag sequentially (`git tag -a <tag> -m "<msg>"` → `git push origin refs/tags/<tag>`).
8.  **Reporting**:
    *   Confirms successful creation and push of all target tags.
