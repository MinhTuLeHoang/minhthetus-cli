package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// GetConfigDir returns the absolute path to the configuration directory: ~/.minhthetus-cli/
func GetConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".minhthetus-cli"), nil
}

// GetConfigFilePath returns the absolute path to a file inside ~/.minhthetus-cli/.
func GetConfigFilePath(filename string) (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, filename), nil
}

func writeAtomicFile(filePath string, data []byte, defaultMode os.FileMode) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	mode := defaultMode
	if info, err := os.Stat(filePath); err == nil {
		mode = info.Mode()
	}

	tmpFile, err := os.CreateTemp(dir, ".minhthetus-tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, mode); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filePath); err != nil {
		return err
	}
	committed = true
	return nil
}

// EnsureConfigDir creates ~/.minhthetus-cli/ if it does not exist and returns its path.
func EnsureConfigDir() (string, error) {
	configDir, err := GetConfigDir()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		if err := os.MkdirAll(configDir, 0755); err != nil {
			return "", err
		}
	}

	return configDir, nil
}

// ensureConfig makes sure the config directory and default JSON file exist before any I/O
func ensureConfig(filename string) (string, error) {
	configDir, err := EnsureConfigDir()
	if err != nil {
		return "", err
	}

	filePath := filepath.Join(configDir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		if err := writeAtomicFile(filePath, []byte("[]"), 0644); err != nil {
			return "", err
		}
	}

	return filePath, nil
}

// ReadFile reads and unmarshals JSON from a file in ~/.minhthetus-cli/
func ReadFile(filename string, v interface{}) error {
	filePath, err := ensureConfig(filename)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, v)
}

<<<<<<< HEAD
// WriteFile marshals and writes JSON to a file in ~/.minhthetus-cli/
=======
// ReadFile reads and unmarshals JSON from a file in ~/.minhthetus-cli/
func ReadFile(filename string, v interface{}) error {
	return ReadFileWithDefault(filename, []byte("[]"), v)
}

// WriteFile marshals and atomically writes JSON to a file in ~/.minhthetus-cli/
>>>>>>> 088742c (fix(sys/alias): harden PowerShell AST quoting/chaining, config recovery, and partial sync)
func WriteFile(filename string, v interface{}) error {
	filePath, err := GetConfigFilePath(filename)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	return writeAtomicFile(filePath, data, 0644)
}

// ReadFileWithDefault reads and unmarshals JSON from ~/.minhthetus-cli/<filename>,
// seeding the file with defaultJSON if it does not exist yet.
func ReadFileWithDefault(filename string, v interface{}, defaultJSON []byte) error {
	configDir, err := EnsureConfigDir()
	if err != nil {
		return err
	}
	return ReadFileInDir(configDir, filename, v, defaultJSON)
}

// ReadFileInDir reads and unmarshals JSON from dir/<filename>,
// creating dir and seeding the file with defaultJSON (or "[]" if empty) when missing.
func ReadFileInDir(dir, filename string, v interface{}, defaultJSON []byte) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	filePath := filepath.Join(dir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		seed := defaultJSON
		if len(seed) == 0 {
			seed = []byte("[]")
		}
		if err := os.WriteFile(filePath, seed, 0644); err != nil {
			return err
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, v)
}

// WriteFileInDir marshals and writes JSON to dir/<filename>, creating dir if necessary.
func WriteFileInDir(dir, filename string, v interface{}) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	filePath := filepath.Join(dir, filename)
	return os.WriteFile(filePath, data, 0644)
}
