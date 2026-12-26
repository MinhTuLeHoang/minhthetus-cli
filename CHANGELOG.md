# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.18.0] - 2026-12-26

### Added
- Added automatic per-Node pnpm store prune before built-in scanning in sys clean-my-mac
- Added Antigravity IDE [SAFE] caches (Cache, CachedData, CachedExtensionVSIXs) and report-only [INFO] entries for ~/.gemini and ~/.antigravity

### Changed
- Renamed nvm Node candidate label from (unused/old) to (old / not default) for clarity
- Updated wiki/Sys-Clean-My-Mac.md for v1.18.0

## [1.17.3] - 2026-12-26

### Changed
- Updated SUMMARY output to show allocated disk usage along with Symlinks skipped and Hardlinks deduped counts
- Updated wiki/Sys-Size.md for v1.17.3

### Fixed
- Used real allocated disk blocks (st_blocks * 512) on macOS/Linux in sys size and sys clean-my-mac so sparse files do not report inflated multi-TB apparent sizes
- Explicitly skipped symlinks and displayed top-level symlinks as TYPE link without counting them toward Files or Total size
- Deduplicated hardlinks by inode (dev, ino) on macOS/Linux so shared files are counted only once

## [1.17.2] - 2026-12-26

### Changed
- Added an ACTION column ([ADD] / [UPDATE]) showing oldIP -> newIP in the sys host preview table
- Updated wiki/Sys-Host.md for v1.17.2

### Fixed
- Updated sys host Add Host to replace existing domains with a new IP instead of duplicating entries
- Disabled mouse capture in ui.ScrollView so users can highlight and copy text in sys host search results
- Resolved symlinks for macOS TempDir in TestSyncProfileFile_PreservesSymlink (#85)

## [1.17.1] - 2026-12-25

### Fixed
- Set HOMEBREW_NO_ASK=1 for brew upgrade inside minhthetus-cli update to avoid a duplicate confirmation prompt

## [1.17.0] - 2026-12-25

### Changed
- Changed WinGet version bump workflow to manual workflow_dispatch trigger only
- Switched Homebrew formula bump workflow to prebuilt release binaries without requiring Go build dependency

## [1.16.0] - 2026-12-25

### Added
- Added interactive deeper built-in scan to sys clean-my-mac covering polyglot developer caches, old nvm Node.js versions, and unlisted macOS System Data hotspots
- Added PRIVACY.md for winget-pkgs policy compliance
- Added AGENTS.md documenting the UI-first, minimal-flags CLI design principle

### Changed
- Updated bump-winget workflow to use PERSONAL_ACCESS_TOKEN exclusively and tightened installers-regex to Windows zip archives
- Updated README auto-update description and GUIDE_WINGET.md to reflect WinGet distribution and PERSONAL_ACCESS_TOKEN
- Synchronized wiki/Sys-Clean-My-Mac.md and wiki/Home.md for v1.16.0

## [1.15.1] - 2026-12-12

### Changed
- Upgraded existing marker-delimited completion blocks automatically when running setup-completion

### Fixed
- Added Set-Alias -Name minhthetus-cli -Value minhthetus-cli.exe to Windows PowerShell completion blocks so tab-completing the command name omits .exe

## [1.15.0] - 2026-11-29

### Added
- Added sys setup finger-print command for biometric-first terminal elevation with traditional password/PIN fallback and zero password storage
- Added cross-platform fingerprint authentication backends for macOS (pam_tid.so / sudo_local / pam_reattach.so), Linux (pam_fprintd.so / fprintd), and Windows (WinBio / WbioSrvc / Windows 11 sudo.exe / UAC)

## [1.14.0] - 2026-11-29

### Added
- Added interactive sys alias command (View/Search, Add, Edit, Delete) with cross-shell synchronization across PowerShell 5.1, PowerShell 7+, Git Bash, Bash, and Zsh
- Added stateful multi-select Suggestions (master, pull, c) in sys alias that hides applied presets and auto-hides the menu option when all are applied

## [1.13.0] - 2026-11-29

### Added
- Added dynamic per-repository tag rules (.git/config + ~/.minhthetus-cli/git-tag-presets.json) with smart tag prefix auto-discovery and auto-learning to git tag-dev-stg
- Added --reconfig (-c), --pick (-p), --prod flags and custom semantic version input to git tag-dev-stg

### Changed
- Upgraded git tag-dev-stg with atomic local/remote pre-flight tag validation and sequential independent tag creation & push

## [1.12.2] - 2026-11-25

### Added
- Add unit tests for rename-branch name formatting and project LICENSE file

### Changed
- Automatically convert spaces to hyphens in git rename-branch input
- Update Git-Rename-Branch wiki documentation

## [1.12.1] - 2026-11-23

### Added
- Multi-host and multi-line input support in sys host

### Changed
- Removed character limit restriction in terminal text input

### Fixed
- Fix issue where multi-host inputs misclassified IP addresses as domains

## [1.12.0] - 2026-11-20

### Added
- Added --shell (-s) flag and zero-subprocess Windows shell detection (PowerShell 5.1, PowerShell 7+, Git Bash) to setup-completion
- Added OneDrive-aware PowerShell profile resolution, Fish completion setup, and Git Bash .bash_profile bridge

### Changed
- Upgraded uninstall with block-aware completion cleanup across PowerShell, Git Bash, Bash, Zsh, and Fish, plus Windows delayed self-delete

## [1.11.4] - 2026-11-20

### Added
- Added Windows support for sys host command
- Added interactive scrollable viewer for host search results

### Changed
- Replaced shell cat command with native Go file read for cross-platform output

## [1.11.3] - 2026-11-15

### Added
- Add version subcommand to display CLI version and installation disk usage
- Log total CLI size breakdown including binary and config directory

## [1.11.2] - 2026-10-23

### Fixed
- Terminate project navigate-link immediately after successful navigation instead of looping back to menu

## [1.11.1] - 2026-10-23

### Fixed
- Fix max base version identification in git tag-dev-stg by using semantic version comparison instead of lexical comparison

## [1.11.0] - 2026-10-19

### Added
- Windows Package Manager (WinGet) support and automated binary distribution
- Cross-platform GitHub Release workflow producing Windows portable zip
- Native WinGet detection in CLI update and uninstall commands
- Developer guide for WinGet package distribution (guide/GUIDE_WINGET.md)

### Fixed
- Git tag version sorting in get_version script

## [1.10.0] - 2026-09-16

### Added
- Added project navigate-link command to manage and launch project tool links

## [1.9.1] - 2026-09-16

### Changed
- Detect default main branch from origin/HEAD dynamically and check source branch before inputting branch options during checkout

## [1.9.0] - 2026-09-15

### Added
- Add rebase-master command to rebase onto origin/HEAD with conflict safety checks and force-push

## [1.8.5] - 2026-09-08

### Added
- Interactive version bump selection prompt (defaulting to patch) when no flags are passed to tag-dev-stg command
- ChooseWithDefault UI helper function for native TUI cursor placement

### Changed
- Updated git tag-dev-stg wiki documentation

## [1.8.4] - 2026-08-21

### Changed
- Force-delete local branch directly using -D in git delete-branch

## [1.8.3] - 2026-08-21

### Changed
- Set default cursor to Remote branch on startup in git delete-branch

### Fixed
- Fixed space key toggle behavior in TUI multi-select menu

## [1.8.2] - 2026-08-21

### Changed
- Configure Release Tagger workflow to use WIKI_SYNC_TOKEN PAT for tag push, enabling downstream auto-triggers

## [1.8.1] - 2026-08-21

### Added
- GitHub Actions CI workflow for PR build and test
- GitHub Actions Release Tagger workflow for automated release tagging

### Changed
- Update merge-publish skill checklist to use automated release tagging

## [1.8.0] - 2026-08-21

### Added
- git delete-branch subcommand to safely delete the current branch locally and on remote origin
- git rename-branch subcommand to safely rename local and remote branches
- Reusable ui.MultiChoose Bubble Tea multi-select component
- Dynamic branch protection check logic using remote default branch and custom config

### Changed
- Refactored rename-branch command to use the new shared protection check helper

## [1.7.0] - 2026-08-21

### Added
- Added git rename-branch command to safely rename local and remote Git branches

## [1.6.0] - 2026-07-27

### Added
- Interactive sys host command for managing /etc/hosts with search, edit, and auto-sort capabilities

## [1.5.3] - 2026-07-16

### Added
- Added sys host command to manage the system host file (/etc/hosts) interactively.

### Changed
- Unified isDevMode flag into a centralized config package using Go build tags.

### Removed
- Removed clean-log and push-log commands under the sys namespace.

## [1.5.2] - 2026-07-15

### Added
- Show loading animation spinner immediately when executing size command
- Added recursive statistics counts summary (Files count, Directory count, and Total size) in a structured vertical bulleted list format

### Changed
- Display worker count in timing result print
- Dynamically colorize elapsed calculation duration based on speed thresholds
- Support non-TTY execution fallback to synchronous processing gracefully

## [1.5.1] - 2026-07-15

### Fixed
- Ensure shell RC file is created if it does not exist when setting up autocompletion

## [1.5.0] - 2026-07-15

### Added
- Workload-balanced parallel directory walking logic for speed optimization
- size_dev.go and size_prod.go build tag configuration

### Changed
- [DEV MODE] log in debug_register.go

### Fixed
- Resolved thread idle bottlenecks in directory traversal

## [1.4.2] - 2026-06-26

### Added
- Confirmation prompt when creating a new branch to choose the source branch (current or master)

## [1.4.1] - 2026-06-23

### Changed
- Updated the wiki sync GitHub Action workflow to use a custom 'WIKI_SYNC_TOKEN' instead of the reserved 'GITHUB_TOKEN'.
- Added support for manual workflow triggers ('workflow_dispatch') to the wiki sync GitHub Action workflow.

### Fixed
- Automatically run 'brew update' before upgrading the CLI via Homebrew to prevent using cached, outdated formulae databases.

## [1.4.0] - 2026-06-23

### Added
- Added sys clean-my-mac command to clean macOS caches and temp files

### Changed
- Colorized active Node version output in green

## [1.3.4] - 2026-06-20

### Added
- sys size command to list all files and folders in the current directory, sorted by size descending

### Changed
- updated CLI developer guide with custom logs styling recommendations

## [1.3.3] - 2026-06-15

### Added
- Added merge-publish release automation skill

### Changed
- Refactored publish helper scripts into subdirectories

### Fixed
- Corrected tag sorting logic in tag-dev-stg command

## [1.3.2] - 2026-06-03

### Added
- Pre-update version checking logic to verify if an update is needed before starting the download or compilation process.

## [1.3.1] - 2026-06-03

### Fixed
- Implement direct path switching for Node.js version in web commands to avoid incompatible node engine errors

## [1.3.0] - 2026-06-02

### Added
- Added a new built-in update command to automate CLI updates
- Added comprehensive Updating-the-CLI guide to the Wiki

### Changed
- Updated README.md with a new Keeping Up-to-Date section
- Updated publish skill instructions to enforce Makefile usage

## [1.2.0] - 2026-06-02

### Added
- Added git tree subcommand to visualize the repository's commit graph (opens SourceTree on macOS, or renders colorized ASCII graph in terminal with --cli)
- Added automatic developer documentation sync rules under .agents/rules/

### Changed
- Updated auto-complete options for the git tree subcommand

### Fixed
- Enforced AI compilation safety rules by migrating compiler safeguards

## [1.1.1] - 2026-06-01

### Changed
- Color-coded git branch names in git checkout command output
- Ran git checkout command in silent mode during discovery
- Documented make publish usage with ARGS variable

## [1.1.0] - 2026-06-01

### Added
- Dynamic autocomplete flag value suggestions for all subcommands (hello, checkout, merge-request, tag-dev-stg, switch-node)
- Instant flag-name autocomplete suggestions on empty <tab> input for all commands with flags

### Changed
- Guided Go install users to run setup-completion in README.md

## [1.0.3] - 2026-06-01

### Added
- Flat GitHub user wiki documentation under wiki/ directory
- Automated publish pipeline using GitHub CLI for Pull Request creation, merging, and tag pushing
- New make deploy-wiki synchronization utility
- New push-rc debug subcommand for release candidate bumping
- Centralized fallback version variables

### Removed
- All legacy shell scripts and old duplicate technical guides

## [1.0.2] - 2026-05-31

### Changed
- Re-architected Homebrew bump workflow to push directly to tap main branch.

## [1.0.1] - 2026-05-29

### Changed
- Synchronized completion installation and local folder structure configuration guides in documentation.

## [1.0.0] - 2026-05-29

### Added
- Complete native Go CLI migration utilizing Cobra command hierarchy and Bubble Tea UI helpers.
- Fully interactive `git checkout` integrating with JIRA ticket searching.
- Secure local Git account switching and metadata tracking.
- Zero-dependency deployment pipeline, completely replacing external `gum` and `jq` requirements.
