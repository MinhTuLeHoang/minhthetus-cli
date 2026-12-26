package sys

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/MinhTuLeHoang/minhthetus-cli/internal/ui"
)

type riskLevel string

const (
	riskSafe    riskLevel = "safe"
	riskCaution riskLevel = "caution"
	riskInfo    riskLevel = "info"
)

type removeMode string

const (
	removeContents removeMode = "contents"
	removeDir      removeMode = "dir"
	removeNone     removeMode = "none"
)

type cleanupCandidate struct {
	Name       string
	Category   string
	Path       string
	Note       string
	Risk       riskLevel
	RemoveMode removeMode
}

type cleanupTarget struct {
	cleanupCandidate
	Size int64
}

type hotspotEntry struct {
	Name string
	Path string
	Size int64
}

type scanConfig struct {
	HomeDir       string
	NVMDir        string
	ActiveNodeVer string
	MinBytes      int64
	HotspotMin    int64
	MaxHotspots   int
}

type scanReport struct {
	Targets     []cleanupTarget
	Hotspots    []hotspotEntry
	TotalSafe   int64
	TotalAll    int64
	NVMKeptVers []string
}

func defaultScanConfig() (scanConfig, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return scanConfig{}, err
	}

	nvmDir := os.Getenv("NVM_DIR")
	if nvmDir == "" {
		nvmDir = filepath.Join(home, ".nvm")
	}

	return scanConfig{
		HomeDir:       home,
		NVMDir:        nvmDir,
		ActiveNodeVer: detectCurrentNodeVersion(),
		MinBytes:      50 * 1024 * 1024,
		HotspotMin:    500 * 1024 * 1024,
		MaxHotspots:   12,
	}, nil
}

func detectCurrentNodeVersion() string {
	out, err := exec.Command("node", "-v").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func defaultCleanupCandidates(home, nvmDir string) []cleanupCandidate {
	return []cleanupCandidate{
		// Node.js / JS ecosystem
		{
			Name:       "nvm download cache",
			Category:   "Node/nvm",
			Path:       filepath.Join(nvmDir, ".cache"),
			Note:       "Cached Node.js tarballs downloaded by nvm",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "npm cache",
			Category:   "Node",
			Path:       filepath.Join(home, ".npm"),
			Note:       "Safe to clear; re-downloaded on demand",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Yarn cache (macOS)",
			Category:   "Node",
			Path:       filepath.Join(home, "Library", "Caches", "Yarn"),
			Note:       "Safe to clear; re-downloaded on demand",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Yarn cache (~/.cache/yarn)",
			Category:   "Node",
			Path:       filepath.Join(home, ".cache", "yarn"),
			Note:       "Safe to clear; re-downloaded on demand",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Yarn cache (~/.yarn/cache)",
			Category:   "Node",
			Path:       filepath.Join(home, ".yarn", "cache"),
			Note:       "Safe to clear; re-downloaded on demand",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "pnpm store (macOS)",
			Category:   "Node",
			Path:       filepath.Join(home, "Library", "pnpm", "store"),
			Note:       "Shared package store; re-downloaded on install",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "pnpm store (~/.local/share/pnpm)",
			Category:   "Node",
			Path:       filepath.Join(home, ".local", "share", "pnpm", "store"),
			Note:       "Shared package store; re-downloaded on install",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Bun install cache",
			Category:   "Node",
			Path:       filepath.Join(home, ".bun", "install", "cache"),
			Note:       "Safe to clear; re-downloaded on demand",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "node-gyp cache",
			Category:   "Node",
			Path:       filepath.Join(home, "Library", "Caches", "node-gyp"),
			Note:       "Cached Node headers for native builds",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Corepack cache",
			Category:   "Node",
			Path:       filepath.Join(home, ".cache", "node", "corepack"),
			Note:       "Cached package manager binaries",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},

		// Go
		{
			Name:       "Go build cache",
			Category:   "Go",
			Path:       filepath.Join(home, "Library", "Caches", "go-build"),
			Note:       "Compiled object cache; rebuilt automatically",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Go build cache (~/.cache/go-build)",
			Category:   "Go",
			Path:       filepath.Join(home, ".cache", "go-build"),
			Note:       "Compiled object cache; rebuilt automatically",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Go module download cache",
			Category:   "Go",
			Path:       filepath.Join(home, "go", "pkg", "mod", "cache"),
			Note:       "Cached zip archives of Go modules",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},

		// Python
		{
			Name:       "pip cache (macOS)",
			Category:   "Python",
			Path:       filepath.Join(home, "Library", "Caches", "pip"),
			Note:       "Downloaded Python wheels/packages",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "pip cache (~/.cache/pip)",
			Category:   "Python",
			Path:       filepath.Join(home, ".cache", "pip"),
			Note:       "Downloaded Python wheels/packages",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "uv cache",
			Category:   "Python",
			Path:       filepath.Join(home, ".cache", "uv"),
			Note:       "Downloaded Python packages and wheels",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Poetry cache",
			Category:   "Python",
			Path:       filepath.Join(home, "Library", "Caches", "pypoetry"),
			Note:       "Cached wheels/artifacts from Poetry",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Conda packages cache",
			Category:   "Python",
			Path:       filepath.Join(home, ".conda", "pkgs"),
			Note:       "Cached Conda tarballs and extracted pkgs",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},

		// Java / Kotlin / Android
		{
			Name:       "Gradle caches",
			Category:   "Java/Android",
			Path:       filepath.Join(home, ".gradle", "caches"),
			Note:       "Downloaded dependencies & build caches",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Gradle wrapper dists",
			Category:   "Java/Android",
			Path:       filepath.Join(home, ".gradle", "wrapper", "dists"),
			Note:       "Old Gradle distributions (re-downloaded if needed)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Maven local repository",
			Category:   "Java/Android",
			Path:       filepath.Join(home, ".m2", "repository"),
			Note:       "Cached Maven artifacts (re-downloaded if needed)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Android cache",
			Category:   "Java/Android",
			Path:       filepath.Join(home, ".android", "cache"),
			Note:       "Safe to clear",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Android emulators (AVD)",
			Category:   "Java/Android",
			Path:       filepath.Join(home, ".android", "avd"),
			Note:       "Report only; delete unused AVDs in Android Studio",
			Risk:       riskInfo,
			RemoveMode: removeNone,
		},

		// Rust
		{
			Name:       "Cargo registry cache",
			Category:   "Rust",
			Path:       filepath.Join(home, ".cargo", "registry", "cache"),
			Note:       "Downloaded .crate archives",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Cargo registry src",
			Category:   "Rust",
			Path:       filepath.Join(home, ".cargo", "registry", "src"),
			Note:       "Unpacked crate sources (re-extracted on build)",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Cargo git checkouts",
			Category:   "Rust",
			Path:       filepath.Join(home, ".cargo", "git", "checkouts"),
			Note:       "Cached git dependency checkouts",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Rustup toolchains",
			Category:   "Rust",
			Path:       filepath.Join(home, ".rustup", "toolchains"),
			Note:       "Report only; use 'rustup toolchain uninstall <name>'",
			Risk:       riskInfo,
			RemoveMode: removeNone,
		},

		// Xcode / iOS / Apple
		{
			Name:       "Xcode DerivedData",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Developer", "Xcode", "DerivedData"),
			Note:       "Build artifacts; safe to delete, rebuilt on compile",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Xcode iOS DeviceSupport",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Developer", "Xcode", "iOS DeviceSupport"),
			Note:       "Old device symbols; safe to clear for unused iOS versions",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Xcode Archives",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Developer", "Xcode", "Archives"),
			Note:       "Archived app builds (check before removing)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "CoreSimulator Caches",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Developer", "CoreSimulator", "Caches"),
			Note:       "iOS Simulator runtime caches",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "CocoaPods cache",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Caches", "CocoaPods"),
			Note:       "Downloaded CocoaPods archives",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "SwiftPM cache",
			Category:   "Xcode/iOS",
			Path:       filepath.Join(home, "Library", "Caches", "org.swift.swiftpm"),
			Note:       "Swift Package Manager cache",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},

		// Other Languages & Package Managers
		{
			Name:       "Homebrew cache",
			Category:   "Packages",
			Path:       filepath.Join(home, "Library", "Caches", "Homebrew"),
			Note:       "Downloaded bottles & archives",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Composer cache (macOS)",
			Category:   "PHP",
			Path:       filepath.Join(home, "Library", "Caches", "composer"),
			Note:       "Cached PHP packages",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Composer cache (~/.composer)",
			Category:   "PHP",
			Path:       filepath.Join(home, ".composer", "cache"),
			Note:       "Cached PHP packages",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "NuGet packages cache",
			Category:   ".NET",
			Path:       filepath.Join(home, ".nuget", "packages"),
			Note:       "Cached NuGet packages (re-downloaded on restore)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Dart/Flutter pub cache",
			Category:   "Flutter/Dart",
			Path:       filepath.Join(home, ".pub-cache"),
			Note:       "Cached pub packages (re-downloaded on pub get)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Ruby Bundler cache",
			Category:   "Ruby",
			Path:       filepath.Join(home, ".bundle", "cache"),
			Note:       "Cached Ruby gem archives",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Terraform plugin cache",
			Category:   "DevOps",
			Path:       filepath.Join(home, ".terraform.d", "plugin-cache"),
			Note:       "Cached Terraform providers",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},

		// Browser Automation, IDEs & Containers
		{
			Name:       "Playwright browsers",
			Category:   "Testing",
			Path:       filepath.Join(home, "Library", "Caches", "ms-playwright"),
			Note:       "Downloaded Chromium/Firefox/WebKit binaries",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Puppeteer cache",
			Category:   "Testing",
			Path:       filepath.Join(home, ".cache", "puppeteer"),
			Note:       "Downloaded browser binaries",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Cypress cache",
			Category:   "Testing",
			Path:       filepath.Join(home, "Library", "Caches", "Cypress"),
			Note:       "Downloaded Cypress binaries",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "VS Code cache",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Code", "Cache"),
			Note:       "VS Code HTTP/editor cache",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "VS Code CachedData",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Code", "CachedData"),
			Note:       "Cached V8 bytecode for old VS Code versions",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "VS Code cached VSIXs",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Code", "CachedExtensionVSIXs"),
			Note:       "Downloaded extension installers",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Cursor cache",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Cursor", "Cache"),
			Note:       "Cursor editor cache",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Cursor CachedData",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Cursor", "CachedData"),
			Note:       "Cached V8 bytecode for old Cursor versions",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Antigravity cache",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Antigravity", "Cache"),
			Note:       "Antigravity IDE HTTP/editor cache",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Antigravity CachedData",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Antigravity", "CachedData"),
			Note:       "Cached V8 bytecode for old Antigravity versions",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Antigravity cached VSIXs",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Application Support", "Antigravity", "CachedExtensionVSIXs"),
			Note:       "Downloaded extension installers",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Gemini / Antigravity AI data",
			Category:   "IDE/AI",
			Path:       filepath.Join(home, ".gemini"),
			Note:       "Report only; contains AI history, settings, and brain data",
			Risk:       riskInfo,
			RemoveMode: removeNone,
		},
		{
			Name:       "Antigravity config & extensions",
			Category:   "IDE/AI",
			Path:       filepath.Join(home, ".antigravity"),
			Note:       "Report only; contains IDE extensions and settings",
			Risk:       riskInfo,
			RemoveMode: removeNone,
		},
		{
			Name:       "JetBrains caches",
			Category:   "IDE",
			Path:       filepath.Join(home, "Library", "Caches", "JetBrains"),
			Note:       "IDE indexes & caches (rebuilt on next open)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
		{
			Name:       "Docker Desktop VM data",
			Category:   "Containers",
			Path:       filepath.Join(home, "Library", "Containers", "com.docker.docker", "Data", "vms"),
			Note:       "Report only; run 'docker system prune -a --volumes'",
			Risk:       riskInfo,
			RemoveMode: removeNone,
		},

		// macOS System Data
		{
			Name:       "User Logs",
			Category:   "macOS",
			Path:       filepath.Join(home, "Library", "Logs"),
			Note:       "Application and crash logs",
			Risk:       riskSafe,
			RemoveMode: removeContents,
		},
		{
			Name:       "Trash",
			Category:   "macOS",
			Path:       filepath.Join(home, ".Trash"),
			Note:       "Empties ~/.Trash (may need Full Disk Access)",
			Risk:       riskCaution,
			RemoveMode: removeContents,
		},
	}
}

func detectNVMNodeCandidates(nvmDir, activeNodeVer string) ([]cleanupCandidate, []string) {
	versionsDir := filepath.Join(nvmDir, "versions", "node")
	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		return nil, nil
	}

	var versions []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") {
			versions = append(versions, e.Name())
		}
	}
	if len(versions) == 0 {
		return nil, nil
	}

	sort.Slice(versions, func(i, j int) bool {
		return compareSemver(versions[i], versions[j]) < 0
	})

	protected := make(map[string]bool)
	// Always protect the latest installed version
	latest := versions[len(versions)-1]
	protected[latest] = true

	// Protect currently active node version if it matches an installed version
	if activeNodeVer != "" {
		norm := normalizeVersion(activeNodeVer)
		for _, v := range versions {
			if normalizeVersion(v) == norm {
				protected[v] = true
			}
		}
	}

	// Protect nvm default alias target if configured
	defaultAlias := readNVMDefaultAlias(nvmDir)
	if defaultAlias != "" {
		if matched := matchNVMVersion(versions, defaultAlias); matched != "" {
			protected[matched] = true
		}
	}

	var kept []string
	var candidates []cleanupCandidate
	for _, v := range versions {
		if protected[v] {
			kept = append(kept, v)
			continue
		}
		candidates = append(candidates, cleanupCandidate{
			Name:       fmt.Sprintf("nvm Node %s (old / not default)", v),
			Category:   "Node/nvm",
			Path:       filepath.Join(versionsDir, v),
			Note:       fmt.Sprintf("Old nvm Node version (keeping %s)", strings.Join(keptOrLatest(versions, protected), ", ")),
			Risk:       riskCaution,
			RemoveMode: removeDir,
		})
	}
	return candidates, kept
}

type nvmPnpmBin struct {
	Version  string
	BinDir   string
	PnpmPath string
}

type pnpmPruneResult struct {
	Version string
	Output  string
	Err     error
}

func discoverNVMPnpmBins(nvmDir string) []nvmPnpmBin {
	versionsDir := filepath.Join(nvmDir, "versions", "node")
	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		return nil
	}

	var versions []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "v") {
			versions = append(versions, e.Name())
		}
	}
	sort.Slice(versions, func(i, j int) bool {
		return compareSemver(versions[i], versions[j]) < 0
	})

	var found []nvmPnpmBin
	for _, v := range versions {
		binDir := filepath.Join(versionsDir, v, "bin")
		pnpmPath := filepath.Join(binDir, "pnpm")
		info, err := os.Stat(pnpmPath)
		if err == nil && !info.IsDir() {
			found = append(found, nvmPnpmBin{
				Version:  v,
				BinDir:   binDir,
				PnpmPath: pnpmPath,
			})
		}
	}
	return found
}

func execPnpmStorePrune(binDir, pnpmPath string) (string, error) {
	cmd := exec.Command(pnpmPath, "store", "prune")
	env := os.Environ()
	if binDir != "" {
		pathEnv := os.Getenv("PATH")
		if pathEnv != "" {
			pathEnv = binDir + string(os.PathListSeparator) + pathEnv
		} else {
			pathEnv = binDir
		}
		updated := make([]string, 0, len(env)+1)
		replaced := false
		for _, kv := range env {
			if strings.HasPrefix(kv, "PATH=") {
				updated = append(updated, "PATH="+pathEnv)
				replaced = true
			} else {
				updated = append(updated, kv)
			}
		}
		if !replaced {
			updated = append(updated, "PATH="+pathEnv)
		}
		env = updated
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func prunePnpmStores(nvmDir string, runner func(binDir, pnpmPath string) (string, error)) []pnpmPruneResult {
	bins := discoverNVMPnpmBins(nvmDir)
	if len(bins) == 0 {
		globalPnpm, err := exec.LookPath("pnpm")
		if err != nil {
			return nil
		}
		out, err := runner("", globalPnpm)
		return []pnpmPruneResult{{
			Version: "global",
			Output:  out,
			Err:     err,
		}}
	}

	results := make([]pnpmPruneResult, 0, len(bins))
	for _, b := range bins {
		out, err := runner(b.BinDir, b.PnpmPath)
		results = append(results, pnpmPruneResult{
			Version: b.Version,
			Output:  out,
			Err:     err,
		})
	}
	return results
}

func runPnpmStorePrune(nvmDir string) {
	var results []pnpmPruneResult
	_ = ui.RunWithSpinner("Pruning unused pnpm store packages across installed Node versions...", func() error {
		results = prunePnpmStores(nvmDir, execPnpmStorePrune)
		return nil
	})
	if len(results) == 0 {
		return
	}

	fmt.Printf("\n%s\n", ui.BoldStyle.Render("pnpm Store Prune"))
	for _, r := range results {
		if r.Err != nil {
			fmt.Printf("  %s %s: %v\n", ui.ErrorIcon, r.Version, r.Err)
			continue
		}
		if r.Output != "" {
			summary := strings.ReplaceAll(r.Output, "\n", " | ")
			fmt.Printf("  %s %s: %s\n", ui.CheckIcon, r.Version, ui.GrayStyle().Render(summary))
		} else {
			fmt.Printf("  %s %s: pruned\n", ui.CheckIcon, r.Version)
		}
	}
}

func keptOrLatest(versions []string, protected map[string]bool) []string {
	var out []string
	for _, v := range versions {
		if protected[v] {
			out = append(out, v)
		}
	}
	return out
}

func readNVMDefaultAlias(nvmDir string) string {
	data, err := os.ReadFile(filepath.Join(nvmDir, "alias", "default"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func matchNVMVersion(versions []string, alias string) string {
	if alias == "" {
		return ""
	}
	if alias == "node" || alias == "stable" {
		return versions[len(versions)-1]
	}
	clean := normalizeVersion(alias)
	// Exact match first
	for _, v := range versions {
		if normalizeVersion(v) == clean {
			return v
		}
	}
	// Prefix match (e.g. "20" matches newest "v20.x.y")
	prefix := clean + "."
	for i := len(versions) - 1; i >= 0; i-- {
		if strings.HasPrefix(normalizeVersion(versions[i]), prefix) {
			return versions[i]
		}
	}
	return ""
}

func normalizeVersion(v string) string {
	return strings.TrimPrefix(strings.TrimSpace(v), "v")
}

func compareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return strings.Compare(a, b)
}

func parseSemverParts(v string) [3]int {
	var parts [3]int
	clean := normalizeVersion(v)
	tokens := strings.SplitN(clean, "-", 2)
	nums := strings.Split(tokens[0], ".")
	for i := 0; i < len(nums) && i < 3; i++ {
		n, err := strconv.Atoi(nums[i])
		if err == nil {
			parts[i] = n
		}
	}
	return parts
}

func runSystemScan(cfg scanConfig) scanReport {
	candidates := defaultCleanupCandidates(cfg.HomeDir, cfg.NVMDir)
	nvmCandidates, kept := detectNVMNodeCandidates(cfg.NVMDir, cfg.ActiveNodeVer)
	candidates = append(candidates, nvmCandidates...)

	knownPaths := make(map[string]bool, len(candidates))
	var existing []cleanupCandidate
	for _, c := range candidates {
		knownPaths[filepath.Clean(c.Path)] = true
		if _, err := os.Stat(c.Path); err == nil {
			existing = append(existing, c)
		}
	}

	targets := make([]cleanupTarget, 0, len(existing))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	for _, c := range existing {
		wg.Add(1)
		go func(cand cleanupCandidate) {
			defer wg.Done()
			sem <- struct{}{}
			size := calcDirSize(cand.Path)
			<-sem

			if size >= cfg.MinBytes {
				mu.Lock()
				targets = append(targets, cleanupTarget{
					cleanupCandidate: cand,
					Size:             size,
				})
				mu.Unlock()
			}
		}(c)
	}
	wg.Wait()

	sort.Slice(targets, func(i, j int) bool {
		return targets[i].Size > targets[j].Size
	})

	var totalSafe, totalAll int64
	for _, t := range targets {
		if t.RemoveMode != removeNone {
			totalAll += t.Size
		}
		if t.Risk == riskSafe {
			totalSafe += t.Size
		}
	}

	hotspots := scanHotspots(cfg, knownPaths)

	return scanReport{
		Targets:     targets,
		Hotspots:    hotspots,
		TotalSafe:   totalSafe,
		TotalAll:    totalAll,
		NVMKeptVers: kept,
	}
}

func scanHotspots(cfg scanConfig, knownPaths map[string]bool) []hotspotEntry {
	roots := []string{
		filepath.Join(cfg.HomeDir, "Library", "Caches"),
		filepath.Join(cfg.HomeDir, "Library", "Application Support"),
		filepath.Join(cfg.HomeDir, "Library", "Containers"),
		cfg.HomeDir,
	}

	// Skip user-facing folders that are not System Data (Documents, Downloads, etc.)
	skipHomeDirs := map[string]bool{
		"Library":   true,
		"Documents": true,
		"Downloads": true,
		"Desktop":   true,
		"Movies":    true,
		"Music":     true,
		"Pictures":  true,
		"Public":    true,
	}

	var dirsToCheck []string
	seen := make(map[string]bool)
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			// In ~/, focus on hidden dot-directories (where dev libs/caches live)
			if root == cfg.HomeDir {
				if skipHomeDirs[e.Name()] || !strings.HasPrefix(e.Name(), ".") {
					continue
				}
			}
			fullPath := filepath.Clean(filepath.Join(root, e.Name()))
			if seen[fullPath] || isCoveredByKnown(fullPath, knownPaths) {
				continue
			}
			seen[fullPath] = true
			dirsToCheck = append(dirsToCheck, fullPath)
		}
	}

	var hotspots []hotspotEntry
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)

	for _, p := range dirsToCheck {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			sem <- struct{}{}
			size := calcDirSize(path)
			<-sem

			if size >= cfg.HotspotMin {
				display := path
				if rel, err := filepath.Rel(cfg.HomeDir, path); err == nil {
					display = "~/" + rel
				}
				mu.Lock()
				hotspots = append(hotspots, hotspotEntry{
					Name: display,
					Path: path,
					Size: size,
				})
				mu.Unlock()
			}
		}(p)
	}
	wg.Wait()

	sort.Slice(hotspots, func(i, j int) bool {
		return hotspots[i].Size > hotspots[j].Size
	})

	if cfg.MaxHotspots > 0 && len(hotspots) > cfg.MaxHotspots {
		hotspots = hotspots[:cfg.MaxHotspots]
	}

	return hotspots
}

func isCoveredByKnown(path string, knownPaths map[string]bool) bool {
	if knownPaths[path] {
		return true
	}
	// If a known cleanup target lives *inside* this parent dir (e.g. ~/.gradle/caches inside ~/.gradle),
	// we still want to flag ~/.gradle only if it's NOT completely redundant — skip exact parent matches
	// for well-known containers whose subdirs are already listed.
	prefix := path + string(os.PathSeparator)
	for kp := range knownPaths {
		if strings.HasPrefix(kp, prefix) || strings.HasPrefix(path, kp+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func deleteCleanupTarget(t cleanupTarget) (int64, error) {
	switch t.RemoveMode {
	case removeNone:
		return 0, fmt.Errorf("target %s is report-only and cannot be auto-deleted", t.Name)
	case removeDir:
		if err := os.RemoveAll(t.Path); err != nil {
			return 0, err
		}
		return t.Size, nil
	case removeContents:
		entries, err := os.ReadDir(t.Path)
		if err != nil {
			return 0, err
		}
		var firstErr error
		var freed int64
		for _, e := range entries {
			p := filepath.Join(t.Path, e.Name())
			itemSize := entrySize(p, e)
			if err := os.RemoveAll(p); err != nil {
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
			freed += itemSize
		}
		if freed == 0 && firstErr == nil {
			return t.Size, nil
		}
		return freed, firstErr
	default:
		return 0, fmt.Errorf("unknown remove mode: %s", t.RemoveMode)
	}
}

func entrySize(path string, e fs.DirEntry) int64 {
	if e.Type()&os.ModeSymlink != 0 {
		return 0
	}
	if e.IsDir() {
		return calcDirSize(path)
	}
	info, err := e.Info()
	if err != nil {
		return 0
	}
	bytes, _, _ := actualFileDiskUsage(info)
	return bytes
}

func printScanReport(report scanReport, minBytes int64) {
	fmt.Println()
	fmt.Printf("%s\n", ui.BoldStyle.Render("Built-in Dev & System Data Scan Report"))
	fmt.Println(ui.GrayStyle().Render(strings.Repeat("-", 72)))

	if len(report.NVMKeptVers) > 0 {
		fmt.Printf("%s nvm protected Node version(s): %s\n",
			ui.BulletIcon,
			ui.GreenStyle().Render(strings.Join(report.NVMKeptVers, ", ")))
	}

	if len(report.Targets) == 0 {
		fmt.Printf("%s No known dev/cache targets >= %s were found.\n",
			ui.InfoIcon, formatSize(minBytes))
	} else {
		fmt.Printf("\n%s\n", ui.BoldStyle.Render(fmt.Sprintf("%-10s  %-9s  %-12s  %s", "SIZE", "RISK", "CATEGORY", "ITEM")))
		fmt.Println(ui.GrayStyle().Render(strings.Repeat("-", 72)))
		for _, t := range report.Targets {
			rawSize := fmt.Sprintf("%-10s", formatSize(t.Size))
			sizeStr := coloredSize(rawSize, t.Size)

			rawRisk := fmt.Sprintf("%-9s", fmt.Sprintf("[%s]", strings.ToUpper(string(t.Risk))))
			var riskStr string
			switch t.Risk {
			case riskSafe:
				riskStr = ui.GreenStyle().Render(rawRisk)
			case riskCaution:
				riskStr = ui.YellowStyle().Render(rawRisk)
			default:
				riskStr = ui.CyanStyle().Render(rawRisk)
			}

			catStr := ui.GrayStyle().Render(fmt.Sprintf("%-12s", t.Category))
			fmt.Printf("%s  %s  %s  %s\n", sizeStr, riskStr, catStr, t.Name)
		}
		fmt.Println(ui.GrayStyle().Render(strings.Repeat("-", 72)))
		fmt.Printf("%s Safe caches reclaimable: %s | Total cleanable (incl. caution): %s\n",
			ui.BulletIcon,
			ui.GreenStyle().Bold(true).Render(formatSize(report.TotalSafe)),
			ui.YellowStyle().Bold(true).Render(formatSize(report.TotalAll)))
	}

	if len(report.Hotspots) > 0 {
		fmt.Printf("\n%s\n", ui.BoldStyle.Render("Additional Large Folders (Unlisted in Known Targets)"))
		fmt.Println(ui.GrayStyle().Render(strings.Repeat("-", 72)))
		for _, h := range report.Hotspots {
			rawSize := fmt.Sprintf("%-10s", formatSize(h.Size))
			fmt.Printf("%s  %s\n", coloredSize(rawSize, h.Size), h.Name)
		}
	}

	fmt.Printf("\n%s %s\n", ui.InfoIcon, ui.GrayStyle().Render("Extra macOS System Data tips:"))
	fmt.Printf("  %s Docker: %s\n", ui.BulletIcon, ui.CyanStyle().Render("docker system prune -a --volumes"))
	fmt.Printf("  %s Homebrew: %s\n", ui.BulletIcon, ui.CyanStyle().Render("brew cleanup --prune=all -s"))
	fmt.Printf("  %s Time Machine snapshots: %s\n", ui.BulletIcon, ui.CyanStyle().Render("tmutil listlocalsnapshots /"))
}
