package session

import (
  "fmt"
  "log"
  "os"
  // "os/exec"
  "syscall"
  "time"

  "hyprsession/internal/hyprland"
)

type Restorer struct {
  client *hyprland.Client
}

func NewRestorer(client *hyprland.Client) *Restorer {
  return &Restorer{client: client}
}

func (r *Restorer) Restore(state *State) error {
  log.Printf("Restoring session from %v", time.Unix(state.Timestamp, 0))

  // Get current windows to check what's already running
  currentClients, err := r.client.GetClients()
  if err != nil {
    log.Printf("Warning: failed to get current clients: %v", err)
    currentClients = []hyprland.ClientInfo{} // Continue with empty list
  }

  for _, ws := range state.Workspaces {
    log.Printf("Restoring workspace %d with %d windows", ws.ID, len(ws.Windows))
    
    for _, win := range ws.Windows {
      // Check if this window is already running
      if r.isWindowAlreadyRunning(&win, currentClients) {
        log.Printf("Skipping window (already running): %s (PID %d)", win.Class, win.PID)
        continue
      }

      if err := r.restoreWindow(ws.ID, &win); err != nil {
        log.Printf("Failed to restore window %s: %v", win.Title, err)
      }
    }
  }

  return nil
}

func (r *Restorer) isWindowAlreadyRunning(win *WindowState, currentClients []hyprland.ClientInfo) bool {
  // Check if PID is still running
  if win.PID > 0 {
    // Check if process exists
    process, err := os.FindProcess(win.PID)
    if err == nil {
      // On Unix, FindProcess always succeeds, so we need to send signal 0 to check
      err := process.Signal(syscall.Signal(0))
      if err == nil {
        // Process exists, check if it matches our window
        for _, client := range currentClients {
          if client.PID == win.PID && client.Class == win.Class {
            log.Printf("Window %s still running with PID %d", win.Class, win.PID)
            return true
          }
        }
      }
    }
  }

  // Also check if a window with the same class and similar title exists
  for _, client := range currentClients {
    if client.Class == win.Class {
      // For some apps like Firefox, if any window of that class exists, don't relaunch
      if win.Class == "firefox-esr" || win.Class == "firefox" {
        log.Printf("Firefox already running, not relaunching")
        return true
      }
      // For other apps, check if title is similar (exact match not required)
      if client.Title == win.Title {
        return true
      }
    }
  }

  return false
}

func (r *Restorer) restoreWindow(workspaceID int, win *WindowState) error {
  switch win.RestoreRule {
  case "relaunch":
    return r.relaunchWindow(workspaceID, win)
  case "criu":
    return r.criuRestore(workspaceID, win)
  case "none":
    log.Printf("Skipping window (method=none): %s", win.Class)
    return nil
  default:
    return r.relaunchWindow(workspaceID, win)
  }
}

func (r *Restorer) relaunchWindow(workspaceID int, win *WindowState) error {
  // Try to determine launch command from class
  cmd := r.commandFromClass(win.Class)
  if cmd == "" {
    return fmt.Errorf("cannot determine command for class: %s", win.Class)
  }

  log.Printf("Launching %s for workspace %d", win.Class, workspaceID)

  // Use exec to launch on specific workspace without switching focus
  // Format: hyprctl dispatch exec [workspace X silent;] command
  launchCmd := fmt.Sprintf("[workspace %d silent] %s", workspaceID, cmd)
  
  if err := r.client.Dispatch("exec", launchCmd); err != nil {
    return err
  }

  // Brief wait for window to spawn
  time.Sleep(500 * time.Millisecond)

  return nil
}

func (r *Restorer) criuRestore(workspaceID int, win *WindowState) error {
  // CRIU restore would go here
  // For now, fall back to relaunch
  log.Printf("CRIU restore not implemented, relaunching %s", win.Class)
  return r.relaunchWindow(workspaceID, win)
}

func (r *Restorer) commandFromClass(class string) string {
  // Simple mapping - could be configurable
  classMap := map[string]string{
    "firefox-esr": "firefox",
    "firefox":     "firefox",
    "kitty":       "kitty",
    "alacritty":   "alacritty",
    "foot":        "foot",
    "waybar":      "waybar",
  }

  if cmd, ok := classMap[class]; ok {
    return cmd
  }

  // Try using class name as command
  return class
}
