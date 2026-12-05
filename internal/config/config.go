// Package config persists the CLI's host and API key — plus an optional
// hackorum.dev token for live CI status — under the user config directory
// (~/.config/lantern/config.json on Linux).
package config

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type Config struct {
	Host   string `json:"host,omitempty"`
	APIKey string `json:"api_key,omitempty"`
	// HackorumToken is the user's own hackorum.dev API token, sent only to
	// hackorum.dev (never to pgLantern). Hand-edited; $HACKORUM_TOKEN wins.
	HackorumToken string `json:"hackorum_token,omitempty"`
}

// Path returns the config file location without creating anything.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lantern", "config.json"), nil
}

// Load reads the config file. A missing file is not an error: it returns a
// zero Config so callers fall back to flags, env, and defaults.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Save writes the config file with owner-only permissions (the key is a
// credential).
func Save(cfg Config) error {
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// Remove deletes the config file; a missing file is fine.
func Remove() error {
	path, err := Path()
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
