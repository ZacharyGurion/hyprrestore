package main

import (
  "flag"
  "fmt"
  "log"
  "os"

  "hyprsession/internal/config"
  "hyprsession/internal/daemon"
  "hyprsession/internal/hyprland"
  "hyprsession/internal/rules"
  "hyprsession/internal/session"
)

func main() {
  if len(os.Args) < 2 {
    printUsage()
    os.Exit(1)
  }

  command := os.Args[1]
  
  // Create flagset for each command
  switch command {
  case "daemon":
    runDaemon(os.Args[2:])
  case "save":
    runSave(os.Args[2:])
  case "restore":
    runRestore(os.Args[2:])
  case "help", "-h", "--help":
    printUsage()
  default:
    fmt.Printf("Unknown command: %s\n\n", command)
    printUsage()
    os.Exit(1)
  }
}

func runDaemon(args []string) {
  fs := flag.NewFlagSet("daemon", flag.ExitOnError)
  configPath := fs.String("config", "~/.config/hypr/session.toml", "Config file path")
  fs.Parse(args)

  cfg, err := config.Load(*configPath)
  if err != nil {
    log.Fatalf("Failed to load config: %v", err)
  }

  d := daemon.New(cfg)
  if err := d.Run(); err != nil {
    log.Fatalf("Daemon error: %v", err)
  }
}

func runSave(args []string) {
  fs := flag.NewFlagSet("save", flag.ExitOnError)
  configPath := fs.String("config", "~/.config/hypr/session.toml", "Config file path")
  fs.Parse(args)

  cfg, err := config.Load(*configPath)
  if err != nil {
    log.Fatalf("Failed to load config: %v", err)
  }

  client := hyprland.NewClient()
  engine := rules.NewEngine(cfg.RestoreRules)
  capturer := session.NewCapturer(client, engine)

  log.Println("Capturing current session...")
  state, err := capturer.Capture()
  if err != nil {
    log.Fatalf("Failed to capture session: %v", err)
  }

  log.Printf("Saving session to %s", cfg.SessionFile)
  if err := state.Save(cfg.SessionFile); err != nil {
    log.Fatalf("Failed to save session: %v", err)
  }

  log.Printf("Session saved successfully (%d workspaces, %d total windows)",
    len(state.Workspaces),
    countWindows(state))
}

func runRestore(args []string) {
  fs := flag.NewFlagSet("restore", flag.ExitOnError)
  configPath := fs.String("config", "~/.config/hypr/session.toml", "Config file path")
  fs.Parse(args)

  cfg, err := config.Load(*configPath)
  if err != nil {
    log.Fatalf("Failed to load config: %v", err)
  }

  if _, err := os.Stat(cfg.SessionFile); os.IsNotExist(err) {
    log.Fatalf("No session file found at %s", cfg.SessionFile)
  }

  client := hyprland.NewClient()
  restorer := session.NewRestorer(client)

  log.Printf("Loading session from %s", cfg.SessionFile)
  state, err := session.Load(cfg.SessionFile)
  if err != nil {
    log.Fatalf("Failed to load session: %v", err)
  }

  log.Printf("Restoring session (%d workspaces, %d total windows)",
    len(state.Workspaces),
    countWindows(state))
  
  if err := restorer.Restore(state); err != nil {
    log.Fatalf("Failed to restore session: %v", err)
  }

  log.Println("Session restored successfully")
}

func countWindows(state *session.State) int {
  count := 0
  for _, ws := range state.Workspaces {
    count += len(ws.Windows)
  }
  return count
}

func printUsage() {
  fmt.Println("hyprsession - Session manager for Hyprland")
  fmt.Println()
  fmt.Println("Usage:")
  fmt.Println("  hyprsession <command> [options]")
  fmt.Println()
  fmt.Println("Commands:")
  fmt.Println("  daemon          Start the session manager daemon")
  fmt.Println("  save            Manually save current session")
  fmt.Println("  restore         Manually restore saved session")
  fmt.Println("  help            Show this help message")
  fmt.Println()
  fmt.Println("Options:")
  fmt.Println("  -config <path>  Path to config file (default: ~/.config/hypr/session.toml)")
  fmt.Println()
  fmt.Println("Examples:")
  fmt.Println("  hyprsession daemon")
  fmt.Println("  hyprsession daemon -config /path/to/config.toml")
  fmt.Println("  hyprsession save")
  fmt.Println("  hyprsession restore")
  fmt.Println()
}
