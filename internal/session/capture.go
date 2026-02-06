package session

import (
  "time"

  "hyprsession/internal/hyprland"
  "hyprsession/internal/rules"
)

type Capturer struct {
  client *hyprland.Client
  engine *rules.Engine
}

func NewCapturer(client *hyprland.Client, engine *rules.Engine) *Capturer {
  return &Capturer{
    client: client,
    engine: engine,
  }
}

func (c *Capturer) Capture() (*State, error) {
  clients, err := c.client.GetClients()
  if err != nil {
    return nil, err
  }

  // Group by workspace
  workspaces := make(map[int]*WorkspaceState)
  for _, client := range clients {
    wsID := client.Workspace.ID
    if _, exists := workspaces[wsID]; !exists {
      workspaces[wsID] = &WorkspaceState{
        ID:      wsID,
        Name:    client.Workspace.Name,
        Windows: []WindowState{},
      }
    }

    method := c.engine.Match(client.Class, client.Title)
    window := WindowState{
      Address:     client.Address,
      Class:       client.Class,
      Title:       client.Title,
      PID:         client.PID,
      At:          client.At,
      Size:        client.Size,
      RestoreRule: method,
    }

    workspaces[wsID].Windows = append(workspaces[wsID].Windows, window)
  }

  // Convert map to slice
  var wsList []WorkspaceState
  for _, ws := range workspaces {
    wsList = append(wsList, *ws)
  }

  return &State{
    Version:    "1.0.0",
    Timestamp:  time.Now().Unix(),
    Workspaces: wsList,
  }, nil
}
