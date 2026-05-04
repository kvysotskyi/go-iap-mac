package appconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// DefaultPath returns the default config file path under macOS Application Support.
func DefaultPath(appName, fileName string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(homeDir, "Library", "Application Support", appName)
	return filepath.Join(dir, fileName), nil
}

// Dir returns the directory containing the config file path.
func Dir(configPath string) string {
	if configPath == "" {
		return ""
	}
	return filepath.Dir(configPath)
}

// Empty returns a new in-memory default config.
func Empty() *Config {
	return &Config{Favorites: []Favorite{}}
}

// MigrateFavoritesPlatform fills Platform / RemotePort for favorites saved before platform existed.
func MigrateFavoritesPlatform(c *Config) {
	if c == nil {
		return
	}
	for i := range c.Favorites {
		f := &c.Favorites[i]
		if f.Platform != "windows" && f.Platform != "linux" {
			if f.RemotePort == 22 {
				f.Platform = "linux"
			} else {
				if f.RemotePort == 0 {
					f.RemotePort = 3389
				}
				f.Platform = "windows"
			}
		}
	}
}

// Load reads and parses config from path. Missing file yields Empty() with nil error.
func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("config path not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Empty(), nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	if c.Favorites == nil {
		c.Favorites = []Favorite{}
	}
	MigrateFavoritesPlatform(&c)
	return &c, nil
}

// Write marshals c to path, creating parent directories as needed.
func Write(path string, c *Config) error {
	if path == "" {
		return fmt.Errorf("config path not set")
	}
	if c == nil {
		return fmt.Errorf("config is nil")
	}
	dir := Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	return nil
}
