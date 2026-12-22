package config

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Appearance AppearanceConfig `toml:"appearance"`
	Install    InstallConfig    `toml:"install"`
	Search     SearchConfig     `toml:"search"`
	Managers   ManagersConfig   `toml:"managers"`
}

// ManagersConfig holds which managers gpk should leave alone. Skip names the
// ones to treat as not installed: a manager whose CLI is broken or
// misconfigured fails on every `gpk upgrade` forever otherwise, and there was
// no way to take it out of the rotation short of naming every other manager by
// hand. Selecting a skipped manager explicitly still works, so it stays
// reachable when you want to look at it.
type ManagersConfig struct {
	Skip []string `toml:"skip"`
}

type AppearanceConfig struct {
	Theme string `toml:"theme"`
	// Mouse lets the TUI take clicks and the wheel. While it does, selecting
	// text needs Shift (Option on macOS), so it can be turned off.
	Mouse bool `toml:"mouse"`
}

// InstallConfig holds install-time preferences. Prefer lists manager names in
// priority order; when a package is available in several, gpk picks the
// highest-ranked one instead of asking.
type InstallConfig struct {
	Prefer []string `toml:"prefer"`
}

// SearchConfig holds search display preferences. BottomUp reverses the
// printed order so the best match (#1) lands at the bottom, right above the
// prompt, like yay's --bottomup. Result numbering is unchanged: 1 is always
// the best match.
type SearchConfig struct {
	BottomUp bool `toml:"bottom_up"`
}

func configDir() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "glazepkg")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "glazepkg")
}

func configPath() string {
	return filepath.Join(configDir(), "config.toml")
}

// UserThemesDir returns the path to the user's custom themes directory.
func UserThemesDir() string {
	return filepath.Join(configDir(), "themes")
}

// Load reads the config file, returning defaults if it doesn't exist.
func Load() Config {
	cfg := Config{
		Appearance: AppearanceConfig{
			Theme: "tokyo-night",
			Mouse: true,
		},
	}
	data, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = toml.Unmarshal(data, &cfg)
	return cfg
}

// Save writes the config to disk, creating directories as needed.
func Save(cfg Config) error {
	dir := configDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, configPath())
}
