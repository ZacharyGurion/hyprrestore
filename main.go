package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

var configDir string
var configFile string
var sessionFile string

type Client struct {
	Class        string `json:"class"`
	Title        string `json:"title"`
	Address      string `json:"address"`
	At           [2]int `json:"at"`
	Size         [2]int `json:"size"`
	Workspace    struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"workspace"`
	Floating     bool `json:"floating"`
	Pseudo       bool `json:"pseudo"`
	Monitor      int  `json:"monitor"`
	InitialClass string `json:"initialClass"`
	InitialTitle string `json:"initialTitle"`
	PID          int  `json:"pid"`
	Xwayland     bool `json:"xwayland"`
	Pinned       bool `json:"pinned"`
	Fullscreen   int  `json:"fullscreen"`
	Grouped      []string `json:"grouped"`
	Tags         []string `json:"tags"`
}

type SessionEntry struct {
	Class        string    `json:"class"`
	Title        string    `json:"title"`
	Address      string    `json:"address"`
	Position     [2]int    `json:"position"`
	Size         [2]int    `json:"size"`
	Workspace    string    `json:"workspace"`
	WorkspaceID  int       `json:"workspaceId"`
	Floating     bool      `json:"floating"`
	Pseudo       bool      `json:"pseudo"`
	Monitor      int       `json:"monitor"`
	InitialClass string    `json:"initialClass"`
	InitialTitle string    `json:"initialTitle"`
	PID          int       `json:"pid"`
	Xwayland     bool      `json:"xwayland"`
	Pinned       bool      `json:"pinned"`
	Fullscreen   int       `json:"fullscreen"`
	Grouped      []string  `json:"grouped"`
	Tags         []string  `json:"tags"`
	Exec         string    `json:"exec"`
	Timestamp    time.Time `json:"timestamp"`
}

func getClients() ([]Client, error) {
	cmd := exec.Command("hyprctl", "clients", "-j")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var clients []Client
	err = json.Unmarshal(out, &clients)
	return clients, err
}

func saveSession() error {
	clients, err := getClients()
	if err != nil {
		return err
	}

	var session []SessionEntry
	timestamp := time.Now()
	
	for _, c := range clients {
		session = append(session, SessionEntry{
			Class:        c.Class,
			Title:        c.Title,
			Address:      c.Address,
			Position:     c.At,
			Size:         c.Size,
			Workspace:    c.Workspace.Name,
			WorkspaceID:  c.Workspace.ID,
			Floating:     c.Floating,
			Pseudo:       c.Pseudo,
			Monitor:      c.Monitor,
			InitialClass: c.InitialClass,
			InitialTitle: c.InitialTitle,
			PID:          c.PID,
			Xwayland:     c.Xwayland,
			Pinned:       c.Pinned,
			Fullscreen:   c.Fullscreen,
			Grouped:      c.Grouped,
			Tags:         c.Tags,
			Exec:         c.Class, // You might want to improve this mapping
			Timestamp:    timestamp,
		})
	}

	f, err := os.Create(sessionFile)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	return encoder.Encode(session)
}

func restoreSession() error {
	f, err := os.Open(sessionFile)
	if err != nil {
		return err
	}
	defer f.Close()

	var session []SessionEntry
	err = json.NewDecoder(f).Decode(&session)
	if err != nil {
		return err
	}

	launched := map[string]bool{}
	for _, entry := range session {
		if !launched[entry.Class] {
			fmt.Printf("Launching %s\n", entry.Exec)
			exec.Command(entry.Exec).Start()
			launched[entry.Class] = true
		}
	}

	fmt.Println("Waiting for windows")
	time.Sleep(5 * time.Second)

	clients, err := getClients()
	if err != nil {
		return err
	}

	for _, entry := range session {
		for _, c := range clients {
			if c.Class == entry.Class && c.Title == entry.Title {
				fmt.Printf("Restoring %s -> workspace %s\n", c.Title, entry.Workspace)
				
				// Move to workspace
				cmd := exec.Command("hyprctl", "dispatch", "movetoworkspace", 
					fmt.Sprintf("name:%s,address:%s", entry.Workspace, c.Address))
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				err := cmd.Run()
				if err != nil {
					fmt.Printf("Failed to move window: %s\n", stderr.String())
				}

				// Restore floating state if needed
				if entry.Floating {
					cmd = exec.Command("hyprctl", "dispatch", "togglefloating", 
						fmt.Sprintf("address:%s", c.Address))
					cmd.Run()
				}

				// Restore size and position for floating windows
				if entry.Floating {
					cmd = exec.Command("hyprctl", "dispatch", "resizewindowpixel", 
						fmt.Sprintf("exact %d %d,address:%s", entry.Size[0], entry.Size[1], c.Address))
					cmd.Run()
					
					cmd = exec.Command("hyprctl", "dispatch", "movewindowpixel", 
						fmt.Sprintf("exact %d %d,address:%s", entry.Position[0], entry.Position[1], c.Address))
					cmd.Run()
				}

				// Restore fullscreen state
				if entry.Fullscreen > 0 {
					cmd = exec.Command("hyprctl", "dispatch", "fullscreen", 
						fmt.Sprintf("address:%s", c.Address))
					cmd.Run()
				}

				// Restore pinned state
				if entry.Pinned {
					cmd = exec.Command("hyprctl", "dispatch", "pin", 
						fmt.Sprintf("address:%s", c.Address))
					cmd.Run()
				}

				break
			}
		}
	}
	return nil
}

func init() {
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Error getting config dir: %v", err)
	}
	configDir = filepath.Join(userConfigDir, "hypr")
	configFile = filepath.Join(configDir, "restore.toml")
	sessionFile = filepath.Join(configDir, "session.json")

	err = os.MkdirAll(configDir, 0755)
	if err != nil {
		log.Fatalf("Failed to create config dir: %v", err)
	}

	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		err = os.WriteFile(configFile, []byte("# hyprrestore config\n"), 0644)
		if err != nil {
			log.Fatalf("Failed to create config file: %v", err)
		}
		fmt.Printf("Config created at: %s\n", configFile)
	}
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "restore" {
		err := restoreSession()
		if err != nil {
			log.Fatalf("Failed to restore session: %v", err)
		}
	} else {
		err := saveSession()
		if err != nil {
			log.Fatalf("Failed to save session: %v", err)
		}
		fmt.Printf("Session saved to: %s\n", sessionFile)
	}
}
