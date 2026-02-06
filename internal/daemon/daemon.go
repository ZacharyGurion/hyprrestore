package daemon

import (
  "log"
  "os"
  "os/signal"
  "syscall"
  "time"

  "hyprsession/internal/config"
  "hyprsession/internal/hyprland"
  "hyprsession/internal/rules"
  "hyprsession/internal/session"
)

type Daemon struct {
  cfg         *config.Config
  client      *hyprland.Client
  engine      *rules.Engine
  capturer    *session.Capturer
  restorer    *session.Restorer
  shutdownCh  chan struct{}
  autoSaveTick *time.Ticker
}

func New(cfg *config.Config) *Daemon {
  client := hyprland.NewClient()
  engine := rules.NewEngine(cfg.RestoreRules)
  capturer := session.NewCapturer(client, engine)
  restorer := session.NewRestorer(client)

  return &Daemon{
    cfg:        cfg,
    client:     client,
    engine:     engine,
    capturer:   capturer,
    restorer:   restorer,
    shutdownCh: make(chan struct{}),
  }
}

func (d *Daemon) Run() error {
  log.Println("Starting hyprsession daemon")

  // Check if we should restore session
  if d.shouldRestore() {
    log.Println("Restoring previous session")
    if err := d.restoreSession(); err != nil {
      log.Printf("Failed to restore session: %v", err)
    }
  }

  // Setup auto-save if enabled
  if d.cfg.AutoSave && d.cfg.SaveInterval > 0 {
    d.autoSaveTick = time.NewTicker(time.Duration(d.cfg.SaveInterval) * time.Second)
    go d.autoSaveLoop()
  }

  // Setup signal handlers
  d.handleSignals()

  // Block until shutdown
  <-d.shutdownCh

  log.Println("Shutting down, saving session")
  if err := d.saveSession(); err != nil {
    log.Printf("Failed to save session: %v", err)
  }

  return nil
}

func (d *Daemon) shouldRestore() bool {
  _, err := os.Stat(d.cfg.SessionFile)
  return err == nil
}

func (d *Daemon) restoreSession() error {
  state, err := session.Load(d.cfg.SessionFile)
  if err != nil {
    return err
  }

  return d.restorer.Restore(state)
}

func (d *Daemon) saveSession() error {
  state, err := d.capturer.Capture()
  if err != nil {
    return err
  }

  return state.Save(d.cfg.SessionFile)
}

func (d *Daemon) autoSaveLoop() {
  for {
    select {
    case <-d.autoSaveTick.C:
      log.Println("Auto-saving session")
      if err := d.saveSession(); err != nil {
        log.Printf("Auto-save failed: %v", err)
      }
    case <-d.shutdownCh:
      return
    }
  }
}

func (d *Daemon) handleSignals() {
  sigCh := make(chan os.Signal, 1)
  signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

  go func() {
    sig := <-sigCh
    log.Printf("Received signal: %v", sig)
    close(d.shutdownCh)
  }()
}
