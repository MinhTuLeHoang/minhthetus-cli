package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func setTempHome(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("USERPROFILE", tmp)
	return tmp
}

func TestReadFilePreservesSliceDefaultCompatibility(t *testing.T) {
	home := setTempHome(t)

	type dummyAccount struct {
		Title string `json:"title"`
	}
	var accounts []dummyAccount
	if err := ReadFile("git-accounts.json", &accounts); err != nil {
		t.Fatalf("ReadFile failed on missing file: %v", err)
	}
	if len(accounts) != 0 {
		t.Fatalf("expected empty slice, got %v", accounts)
	}

	raw, err := os.ReadFile(filepath.Join(home, ".minhthetus-cli", "git-accounts.json"))
	if err != nil {
		t.Fatalf("expected git-accounts.json to be created: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("expected default content '[]', got %q", string(raw))
	}
}

func TestLoadTagPresetsSeedsObjectDefaults(t *testing.T) {
	home := setTempHome(t)

	presets, err := LoadTagPresets()
	if err != nil {
		t.Fatalf("LoadTagPresets failed: %v", err)
	}

	want := DefaultTagPresets()
	if !reflect.DeepEqual(presets, want) {
		t.Fatalf("got %+v, want %+v", presets, want)
	}

	filePath := filepath.Join(home, ".minhthetus-cli", TagPresetsFilename)
	if _, statErr := os.Stat(filePath); statErr != nil {
		t.Fatalf("expected %s to exist: %v", filePath, statErr)
	}
}

func TestLoadTagPresetsCorruptedJSONFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, TagPresetsFilename), []byte("{broken-json"), 0644); err != nil {
		t.Fatalf("failed to write corrupt file: %v", err)
	}

	presets, err := LoadTagPresetsFromDir(dir)
	if !errors.Is(err, ErrTagPresetsCorrupted) {
		t.Fatalf("expected ErrTagPresetsCorrupted, got %v", err)
	}
	if !reflect.DeepEqual(presets, DefaultTagPresets()) {
		t.Fatalf("expected default presets on corrupt JSON, got %+v", presets)
	}
}

func TestLearnTagPresetsPersistence(t *testing.T) {
	setTempHome(t)

	// Learn new sandbox prefix (including trailing '*' and duplicate)
	updated, added, err := LearnTagPresets(false, " uat-v* ", "qc-v", "uat-v")
	if err != nil {
		t.Fatalf("LearnTagPresets sandbox failed: %v", err)
	}
	if !added {
		t.Fatalf("expected added=true")
	}
	wantSandbox := []string{"qc-v", "stg-v", "qc-cicd-v", "uat-v"}
	if !reflect.DeepEqual(updated.Sandbox, wantSandbox) {
		t.Fatalf("sandbox presets = %v, want %v", updated.Sandbox, wantSandbox)
	}

	// Learning an already-present prefix should report added=false
	_, addedAgain, err := LearnTagPresets(false, "uat-v")
	if err != nil {
		t.Fatalf("LearnTagPresets duplicate failed: %v", err)
	}
	if addedAgain {
		t.Fatalf("expected added=false for already-present prefix")
	}

	// Learn new prod prefix and reload from disk to verify persistence
	updatedProd, addedProd, err := LearnTagPresets(true, "hotfix-v")
	if err != nil || !addedProd {
		t.Fatalf("LearnTagPresets prod failed: added=%v err=%v", addedProd, err)
	}
	wantProd := []string{"release-v", "v", "hotfix-v"}
	if !reflect.DeepEqual(updatedProd.Prod, wantProd) {
		t.Fatalf("prod presets = %v, want %v", updatedProd.Prod, wantProd)
	}

	reloaded, err := LoadTagPresets()
	if err != nil {
		t.Fatalf("LoadTagPresets reload failed: %v", err)
	}
	if !reflect.DeepEqual(reloaded.Sandbox, wantSandbox) || !reflect.DeepEqual(reloaded.Prod, wantProd) {
		t.Fatalf("reloaded presets = %+v, want sandbox=%v prod=%v", reloaded, wantSandbox, wantProd)
	}
}

func TestLearnTagPresetsRecoversFromCorruptedJSONAndStripsMultiStars(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, TagPresetsFilename), []byte("{broken-json"), 0644); err != nil {
		t.Fatalf("failed to write corrupt file: %v", err)
	}

	updated, added, err := LearnTagPresetsInDir(dir, false, "uat-v**")
	if err != nil {
		t.Fatalf("expected nil error after recovering and saving presets, got: %v", err)
	}
	if !added {
		t.Fatalf("expected added=true")
	}
	wantSandbox := []string{"qc-v", "stg-v", "qc-cicd-v", "uat-v"}
	if !reflect.DeepEqual(updated.Sandbox, wantSandbox) {
		t.Fatalf("sandbox presets = %v, want %v", updated.Sandbox, wantSandbox)
	}

	reloaded, err := LoadTagPresetsFromDir(dir)
	if err != nil {
		t.Fatalf("expected valid JSON on disk after LearnTagPresetsInDir recovery, got: %v", err)
	}
	if !reflect.DeepEqual(reloaded.Sandbox, wantSandbox) {
		t.Fatalf("reloaded sandbox = %v, want %v", reloaded.Sandbox, wantSandbox)
	}
}

func setTestHome(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
}

func TestReadFileWithDefault_CreatesDefaultObjectWhenMissing(t *testing.T) {
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)

	type sampleCfg struct {
		Aliases []string `json:"aliases"`
		Applied []string `json:"applied"`
	}

	var cfg sampleCfg
	defaultJSON := []byte(`{"aliases":[],"applied":["c"]}`)
	if err := ReadFileWithDefault("sample.json", &cfg, defaultJSON); err != nil {
		t.Fatalf("ReadFileWithDefault failed: %v", err)
	}

	if len(cfg.Aliases) != 0 {
		t.Fatalf("expected 0 aliases, got %d", len(cfg.Aliases))
	}
	if len(cfg.Applied) != 1 || cfg.Applied[0] != "c" {
		t.Fatalf("expected applied=['c'], got %#v", cfg.Applied)
	}

	writtenPath := filepath.Join(tmpHome, ".minhthetus-cli", "sample.json")
	if _, err := os.Stat(writtenPath); err != nil {
		t.Fatalf("expected default file to exist at %s: %v", writtenPath, err)
	}
}

func TestReadFileWithDefault_ReadsExistingWithoutOverwriting(t *testing.T) {
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)

	configDir := filepath.Join(tmpHome, ".minhthetus-cli")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatalf("MkdirAll failed: %v", err)
	}

	existingPath := filepath.Join(configDir, "sample.json")
	if err := os.WriteFile(existingPath, []byte(`{"aliases":["gs"],"applied":["pull"]}`), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	type sampleCfg struct {
		Aliases []string `json:"aliases"`
		Applied []string `json:"applied"`
	}

	var cfg sampleCfg
	if err := ReadFileWithDefault("sample.json", &cfg, []byte(`{"aliases":[],"applied":[]}`)); err != nil {
		t.Fatalf("ReadFileWithDefault failed: %v", err)
	}

	if len(cfg.Aliases) != 1 || cfg.Aliases[0] != "gs" {
		t.Fatalf("expected aliases=['gs'], got %#v", cfg.Aliases)
	}
	if len(cfg.Applied) != 1 || cfg.Applied[0] != "pull" {
		t.Fatalf("expected applied=['pull'], got %#v", cfg.Applied)
	}
}

func TestReadFile_BackwardsCompatibleSliceDefault(t *testing.T) {
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)

	type item struct {
		Name string `json:"name"`
	}

	var items []item
	if err := ReadFile("items.json", &items); err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if len(items) != 0 {
		t.Fatalf("expected empty slice, got %#v", items)
	}

	if err := WriteFile("items.json", []item{{Name: "work"}}); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	var loaded []item
	if err := ReadFile("items.json", &loaded); err != nil {
		t.Fatalf("ReadFile after WriteFile failed: %v", err)
	}
	if len(loaded) != 1 || loaded[0].Name != "work" {
		t.Fatalf("expected loaded=[{work}], got %#v", loaded)
	}
}

func TestWriteFile_AtomicWriteAndNoLeftoverTempFiles(t *testing.T) {
	tmpHome := t.TempDir()
	setTestHome(t, tmpHome)

	type objCfg struct {
		Aliases []string `json:"aliases"`
	}

	if err := WriteFile("obj.json", objCfg{Aliases: []string{"gs"}}); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if err := WriteFile("obj.json", objCfg{Aliases: []string{"gs", "gp"}}); err != nil {
		t.Fatalf("second WriteFile failed: %v", err)
	}

	var loaded objCfg
	if err := ReadFile("obj.json", &loaded); err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if len(loaded.Aliases) != 2 || loaded.Aliases[1] != "gp" {
		t.Fatalf("unexpected loaded aliases: %#v", loaded)
	}

	configDir, err := GetConfigDir()
	if err != nil {
		t.Fatalf("GetConfigDir failed: %v", err)
	}
	entries, err := os.ReadDir(configDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, entry := range entries {
		if entry.Name() != "obj.json" {
			t.Fatalf("unexpected leftover file in config dir: %s", entry.Name())
		}
	}
}
