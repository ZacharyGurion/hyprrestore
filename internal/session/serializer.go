package session

import (
  "encoding/json"
  "os"
  "path/filepath"
)

func (s *State) Save(path string) error {
  // Ensure directory exists
  dir := filepath.Dir(path)
  if err := os.MkdirAll(dir, 0755); err != nil {
    return err
  }

  data, err := json.MarshalIndent(s, "", "  ")
  if err != nil {
    return err
  }

  return os.WriteFile(path, data, 0644)
}

func Load(path string) (*State, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, err
  }

  var state State
  if err := json.Unmarshal(data, &state); err != nil {
    return nil, err
  }

  return &state, nil
}
