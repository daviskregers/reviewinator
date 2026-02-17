package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	configDirName  = "reviewinator"
	configFileName = "config.json"
	maxRecentDirs  = 20
)

// Options holds the toggleable render options.
type Options struct {
	IncludeDescription bool `json:"include_description"`
	IncludeDiffHunks   bool `json:"include_diff_hunks"`
}

// Config holds the persisted application configuration.
type Config struct {
	RecentDirectories []string `json:"recent_directories"`
	Options           Options  `json:"options"`
}

// configDir returns the path to the config directory.
// Uses ~/.config/reviewinator for cross-platform consistency.
func configDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", configDirName), nil
}

// configPath returns the full path to the config file.
func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

// Load reads the config from disk. Returns a default config if the file doesn't exist.
func Load() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return defaultConfig(), nil
	}
	return LoadFrom(path)
}

// LoadFrom reads the config from a specific path. Returns a default config if the file doesn't exist.
func LoadFrom(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaultConfig(), nil
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		// If the config is corrupted, return defaults.
		return defaultConfig(), nil
	}

	return &cfg, nil
}

// Save writes the config to disk.
func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	return c.SaveTo(path)
}

// SaveTo writes the config to a specific path.
func (c *Config) SaveTo(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

// AddRecentDirectory adds a directory to the top of the recent list.
// If it already exists, it moves it to the top. Caps at maxRecentDirs.
func (c *Config) AddRecentDirectory(dir string) {
	// Remove the directory if it already exists.
	filtered := make([]string, 0, len(c.RecentDirectories))
	for _, d := range c.RecentDirectories {
		if d != dir {
			filtered = append(filtered, d)
		}
	}

	// Prepend the new directory.
	c.RecentDirectories = append([]string{dir}, filtered...)

	// Cap at max.
	if len(c.RecentDirectories) > maxRecentDirs {
		c.RecentDirectories = c.RecentDirectories[:maxRecentDirs]
	}
}

func defaultConfig() *Config {
	return &Config{
		RecentDirectories: []string{},
		Options: Options{
			IncludeDescription: false,
			IncludeDiffHunks:   false,
		},
	}
}
