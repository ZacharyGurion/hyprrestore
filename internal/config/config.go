package config

import (
  "os"
  "path/filepath"
)

type Config struct {
  SessionFile  string        `toml:"session_file"`
  AutoSave     bool          `toml:"auto_save"`
  SaveInterval int           `toml:"save_interval"`
  RestoreRules []RestoreRule `toml:"restore_rule"`
}

type RestoreRule struct {
  Match  string `toml:"match"`
  Method string `toml:"method"`
}

func getConfigHome() string {
  if xdgConfig := os.Getenv("XDG_CONFIG_HOME"); xdgConfig != "" {
    return xdgConfig
  }
  home, err := os.UserHomeDir()
  if err != nil {
    return "/tmp"
  }
  return filepath.Join(home, ".config")
}

func Default() *Config {
  configHome := getConfigHome()
  
  return &Config{
    SessionFile:  filepath.Join(configHome, "hypr/save.json"),
    AutoSave:     true,
    SaveInterval: 300,
    RestoreRules: []RestoreRule{
      {Match: "class:*", Method: "relaunch"},
    },
  }
}
