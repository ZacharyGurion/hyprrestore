package hyprland

import (
  "encoding/json"
  "os/exec"
)

type Client struct{}

func NewClient() *Client {
  return &Client{}
}

type ClientInfo struct {
  Address   string `json:"address"`
  Mapped    bool   `json:"mapped"`
  At        []int  `json:"at"`
  Size      []int  `json:"size"`
  Workspace struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
  } `json:"workspace"`
  Class        string `json:"class"`
  Title        string `json:"title"`
  InitialClass string `json:"initialClass"`
  InitialTitle string `json:"initialTitle"`
  PID          int    `json:"pid"`
}

func (c *Client) GetClients() ([]ClientInfo, error) {
  cmd := exec.Command("hyprctl", "clients", "-j")
  output, err := cmd.Output()
  if err != nil {
    return nil, err
  }

  var clients []ClientInfo
  if err := json.Unmarshal(output, &clients); err != nil {
    return nil, err
  }

  return clients, nil
}

func (c *Client) Dispatch(args ...string) error {
  cmd := exec.Command("hyprctl", append([]string{"dispatch"}, args...)...)
  return cmd.Run()
}

func (c *Client) MoveToWorkspace(workspace int, address string) error {
  return c.Dispatch("movetoworkspacesilent", string(rune(workspace)), "address:"+address)
}
