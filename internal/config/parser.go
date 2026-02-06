package config

import (
  "os"
  "path/filepath"
  "strings"

  "github.com/BurntSushi/toml"
)

func expandPath(path string) (string, error) {
  if strings.HasPrefix(path, "~/") {
    home, err := os.UserHomeDir()
    if err != nil {
      return "", err
    }
    return filepath.Join(home, path[2:]), nil
  }
  return path, nil
}

func Load(path string) (*Config, error) {
  // Expand ~ to home directory in config path
  expandedPath, err := expandPath(path)
  if err != nil {
    return nil, err
  }

  // If config doesn't exist, return default
  cfg := Default()
  if _, err := os.Stat(expandedPath); os.IsNotExist(err) {
    // Expand default session file path
    cfg.SessionFile, err = expandPath(cfg.SessionFile)
    if err != nil {
      return nil, err
    }
    return cfg, nil
  }

  if _, err := toml.DecodeFile(expandedPath, cfg); err != nil {
    return nil, err
  }

  // Expand session file path from config
  cfg.SessionFile, err = expandPath(cfg.SessionFile)
  if err != nil {
    return nil, err
  }

  return cfg, nil
}
