package session

type State struct {
  Version    string           `json:"version"`
  Timestamp  int64            `json:"timestamp"`
  Workspaces []WorkspaceState `json:"workspaces"`
}

type WorkspaceState struct {
  ID      int           `json:"id"`
  Name    string        `json:"name"`
  Windows []WindowState `json:"windows"`
}

type WindowState struct {
  Address     string   `json:"address"`
  Class       string   `json:"class"`
  Title       string   `json:"title"`
  PID         int      `json:"pid"`
  At          []int    `json:"at"`
  Size        []int    `json:"size"`
  RestoreRule string   `json:"restore_rule"`
  CRIUPath    string   `json:"criu_path,omitempty"`
}
