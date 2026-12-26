package sys

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSizedFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	data := make([]byte, size)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestDetectNVMNodeCandidates(t *testing.T) {
	nvmDir := t.TempDir()
	for _, v := range []string{"v16.20.2", "v18.17.0", "v20.11.0", "v22.5.0"} {
		writeSizedFile(t, filepath.Join(nvmDir, "versions", "node", v, "bin", "node"), 1024)
	}
	writeSizedFile(t, filepath.Join(nvmDir, "alias", "default"), 0)
	if err := os.WriteFile(filepath.Join(nvmDir, "alias", "default"), []byte("18\n"), 0o644); err != nil {
		t.Fatalf("write alias: %v", err)
	}

	candidates, kept := detectNVMNodeCandidates(nvmDir, "v20.11.0")

	keptSet := map[string]bool{}
	for _, k := range kept {
		keptSet[k] = true
	}

	for _, wantKept := range []string{"v18.17.0", "v20.11.0", "v22.5.0"} {
		if !keptSet[wantKept] {
			t.Errorf("expected %s to be protected, kept=%v", wantKept, kept)
		}
	}

	if len(candidates) != 1 {
		t.Fatalf("expected 1 old nvm candidate, got %d: %+v", len(candidates), candidates)
	}
	if !strings.Contains(candidates[0].Name, "v16.20.2 (old / not default)") {
		t.Errorf("expected candidate for v16.20.2 (old / not default), got %s", candidates[0].Name)
	}
	if candidates[0].RemoveMode != removeDir {
		t.Errorf("expected removeDir mode, got %s", candidates[0].RemoveMode)
	}
	if candidates[0].Risk != riskCaution {
		t.Errorf("expected caution risk, got %s", candidates[0].Risk)
	}
}

func TestCompareSemverAndMatchNVMAlias(t *testing.T) {
	if compareSemver("v18.9.0", "v18.10.0") >= 0 {
		t.Fatalf("expected v18.9.0 < v18.10.0")
	}
	if compareSemver("v20.0.0", "v20.0.0") != 0 {
		t.Fatalf("expected v20.0.0 == v20.0.0")
	}

	versions := []string{"v16.20.2", "v20.9.0", "v20.15.0", "v22.1.0"}
	if got := matchNVMVersion(versions, "20"); got != "v20.15.0" {
		t.Errorf("matchNVMVersion(20) = %q, want v20.15.0", got)
	}
	if got := matchNVMVersion(versions, "node"); got != "v22.1.0" {
		t.Errorf("matchNVMVersion(node) = %q, want v22.1.0", got)
	}
	if got := matchNVMVersion(versions, "v16.20.2"); got != "v16.20.2" {
		t.Errorf("matchNVMVersion(v16.20.2) = %q, want v16.20.2", got)
	}
}

func TestRunSystemScanAndHotspots(t *testing.T) {
	home := t.TempDir()
	nvmDir := filepath.Join(home, ".nvm")

	// Known safe caches
	npmPath := filepath.Join(home, ".npm")
	gradlePath := filepath.Join(home, ".gradle", "caches")
	writeSizedFile(t, filepath.Join(npmPath, "cache.bin"), 4000)
	writeSizedFile(t, filepath.Join(gradlePath, "dep.jar"), 6000)

	// Old nvm version (should be detected as caution)
	oldNvmPath := filepath.Join(nvmDir, "versions", "node", "v16.0.0")
	writeSizedFile(t, filepath.Join(oldNvmPath, "bin", "node"), 5000)
	writeSizedFile(t, filepath.Join(nvmDir, "versions", "node", "v22.0.0", "bin", "node"), 1000)

	// Unlisted large hidden directory hotspot
	writeSizedFile(t, filepath.Join(home, ".ollama", "models", "model.bin"), 8000)

	// Small known cache below MinBytes threshold (use 100 bytes; 1 FS block is typically 4096 bytes)
	pipPath := filepath.Join(home, ".cache", "pip")
	writeSizedFile(t, filepath.Join(pipPath, "tiny.whl"), 100)

	npmSize := calcDirSize(npmPath)
	gradleSize := calcDirSize(gradlePath)
	oldNvmSize := calcDirSize(oldNvmPath)
	pipSize := calcDirSize(pipPath)

	cfg := scanConfig{
		HomeDir:       home,
		NVMDir:        nvmDir,
		ActiveNodeVer: "v22.0.0",
		MinBytes:      pipSize + 1,
		HotspotMin:    5000,
		MaxHotspots:   10,
	}

	// Ensure npmSize (4000B logical) is above pipSize+1 only when file sizes differ across blocks;
	// if both fit in 1 block on this FS, write an extra block to npm.
	if npmSize <= pipSize {
		writeSizedFile(t, filepath.Join(npmPath, "extra.bin"), 8192)
		npmSize = calcDirSize(npmPath)
	}

	report := runSystemScan(cfg)

	if len(report.Targets) != 3 {
		t.Fatalf("expected 3 targets >= %d bytes, got %d: %+v", cfg.MinBytes, len(report.Targets), report.Targets)
	}
	// Sorted descending by size
	if report.Targets[0].Size < report.Targets[1].Size || report.Targets[1].Size < report.Targets[2].Size {
		t.Fatalf("targets are not sorted descending by size: %+v", report.Targets)
	}
	wantSafe := npmSize + gradleSize
	if report.TotalSafe != wantSafe {
		t.Errorf("TotalSafe = %d, want %d", report.TotalSafe, wantSafe)
	}
	wantAll := wantSafe + oldNvmSize
	if report.TotalAll != wantAll {
		t.Errorf("TotalAll = %d, want %d", report.TotalAll, wantAll)
	}

	if len(report.Hotspots) != 1 || report.Hotspots[0].Name != "~/.ollama" {
		t.Fatalf("expected hotspot ~/.ollama, got %+v", report.Hotspots)
	}
}

func TestDeleteCleanupTargetModes(t *testing.T) {
	t.Run("removeContents clears children but keeps root dir", func(t *testing.T) {
		dir := t.TempDir()
		writeSizedFile(t, filepath.Join(dir, "a.tmp"), 500)
		writeSizedFile(t, filepath.Join(dir, "sub", "b.tmp"), 700)
		wantFreed := calcDirSize(dir)

		target := cleanupTarget{
			cleanupCandidate: cleanupCandidate{
				Name:       "test cache",
				Path:       dir,
				RemoveMode: removeContents,
			},
			Size: wantFreed,
		}

		freed, err := deleteCleanupTarget(target)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if freed != wantFreed {
			t.Errorf("freed = %d, want %d", freed, wantFreed)
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("root dir should still exist: %v", err)
		}
		if len(entries) != 0 {
			t.Errorf("expected empty root dir, got %d entries", len(entries))
		}
	})

	t.Run("removeDir removes directory itself", func(t *testing.T) {
		parent := t.TempDir()
		dir := filepath.Join(parent, "v16.0.0")
		writeSizedFile(t, filepath.Join(dir, "bin", "node"), 800)

		target := cleanupTarget{
			cleanupCandidate: cleanupCandidate{
				Name:       "nvm Node v16.0.0",
				Path:       dir,
				RemoveMode: removeDir,
			},
			Size: 800,
		}

		freed, err := deleteCleanupTarget(target)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if freed != 800 {
			t.Errorf("freed = %d, want 800", freed)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("expected dir to be removed, stat err = %v", err)
		}
	})

	t.Run("removeNone refuses deletion", func(t *testing.T) {
		dir := t.TempDir()
		target := cleanupTarget{
			cleanupCandidate: cleanupCandidate{
				Name:       "docker vm",
				Path:       dir,
				RemoveMode: removeNone,
			},
			Size: 1000,
		}
		if _, err := deleteCleanupTarget(target); err == nil {
			t.Fatal("expected error for report-only target")
		}
	})
}

func TestAntigravityAndGeminiTargets(t *testing.T) {
	home := t.TempDir()
	candidates := defaultCleanupCandidates(home, filepath.Join(home, ".nvm"))

	byPath := make(map[string]cleanupCandidate, len(candidates))
	for _, c := range candidates {
		byPath[c.Path] = c
	}

	safePaths := []string{
		filepath.Join(home, "Library", "Application Support", "Antigravity", "Cache"),
		filepath.Join(home, "Library", "Application Support", "Antigravity", "CachedData"),
		filepath.Join(home, "Library", "Application Support", "Antigravity", "CachedExtensionVSIXs"),
	}
	for _, p := range safePaths {
		c, ok := byPath[p]
		if !ok {
			t.Errorf("missing Antigravity safe target: %s", p)
			continue
		}
		if c.Risk != riskSafe || c.RemoveMode != removeContents {
			t.Errorf("target %s: got risk=%s mode=%s, want safe/contents", p, c.Risk, c.RemoveMode)
		}
	}

	infoPaths := []string{
		filepath.Join(home, ".gemini"),
		filepath.Join(home, ".antigravity"),
	}
	for _, p := range infoPaths {
		c, ok := byPath[p]
		if !ok {
			t.Errorf("missing report-only target: %s", p)
			continue
		}
		if c.Risk != riskInfo || c.RemoveMode != removeNone {
			t.Errorf("target %s: got risk=%s mode=%s, want info/none", p, c.Risk, c.RemoveMode)
		}
	}
}

func TestPrunePnpmStoresPerNodeVersion(t *testing.T) {
	nvmDir := t.TempDir()
	// v18 and v22 have pnpm; v20 does not
	writeSizedFile(t, filepath.Join(nvmDir, "versions", "node", "v18.20.2", "bin", "pnpm"), 64)
	writeSizedFile(t, filepath.Join(nvmDir, "versions", "node", "v20.11.0", "bin", "node"), 64)
	writeSizedFile(t, filepath.Join(nvmDir, "versions", "node", "v22.22.2", "bin", "pnpm"), 64)

	var called []string
	results := prunePnpmStores(nvmDir, func(binDir, pnpmPath string) (string, error) {
		called = append(called, pnpmPath)
		return "Removed 0 files", nil
	})

	if len(results) != 2 {
		t.Fatalf("expected 2 pnpm prune results, got %d: %+v", len(results), results)
	}
	if results[0].Version != "v18.20.2" || results[1].Version != "v22.22.2" {
		t.Errorf("unexpected versions order: %+v", results)
	}
	if len(called) != 2 || !strings.Contains(called[0], "v18.20.2") || !strings.Contains(called[1], "v22.22.2") {
		t.Errorf("unexpected called pnpm paths: %v", called)
	}
}

