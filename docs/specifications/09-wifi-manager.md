# Specification: WiFi Manager

> Component: `internal/wifi/` + `internal/tui/views/wifi/`
> Phase: 6
> WiFi scanning, connection, and management via nmcli

## Purpose

Provide `/wifi` command to scan and connect to WiFi networks from the TUI.

## Data Model

```go
type Network struct {
    SSID     string
    Signal   int      // 0-100
    Security string   // "WPA2", "WPA3", "Open", "WEP"
    InUse    bool
    BSSID    string
    Freq     string   // "2.4GHz", "5GHz"
}

type ConnectionStatus struct {
    Connected bool
    SSID      string
    IP        string
    Signal    int
    Freq      string
    Device    string
}
```

## nmcli Commands

```go
type Manager struct{}

// Scan networks
func (m *Manager) Scan() ([]Network, error) {
    // nmcli -t -f SSID,SIGNAL,SECURITY,IN-USE,BSSID,FREQ dev wifi list
    // Parse colon-delimited output
}

// Connect
func (m *Manager) Connect(ssid, password string) error {
    // nmcli dev wifi connect "$ssid" password "$password"
    // Timeout: 30s
}

// Connect to open network
func (m *Manager) ConnectOpen(ssid string) error {
    // nmcli dev wifi connect "$ssid"
}

// Disconnect
func (m *Manager) Disconnect() error {
    // nmcli dev disconnect wlan0
}

// Status
func (m *Manager) Status() (*ConnectionStatus, error) {
    // nmcli -t -f GENERAL.CONNECTION,IP4.ADDRESS dev show wlan0
}

// Forget stored network
func (m *Manager) Forget(ssid string) error {
    // nmcli connection delete "$ssid"
}

// List stored connections
func (m *Manager) Stored() ([]string, error) {
    // nmcli -t -f NAME,TYPE con show | grep wireless
}

// Auto-connect to last known
func (m *Manager) AutoConnect() error {
    // nmcli connection up --ask  (tries last active)
}
```

## TUI Dialog Model

```go
type WifiModel struct {
    networks    []Network
    cursor      int
    status      *ConnectionStatus
    connecting  bool
    password    textinput.Model
    showPass    bool   // show password dialog
    err         error
    manager     *Manager
    width       int
    height      int
}
```

## Signal Strength Display

```go
func signalBars(signal int) string {
    switch {
    case signal >= 80: return "████"  // excellent
    case signal >= 60: return "███░"  // good
    case signal >= 40: return "██░░"  // fair
    case signal >= 20: return "█░░░"  // weak
    default:           return "░░░░"  // very weak
    }
}
```

## Security Icons

```go
func securityIcon(sec string) string {
    switch sec {
    case "WPA3": return "🔒"
    case "WPA2": return "🔐"
    case "WEP":  return "⚠"
    case "Open": return "🔓"
    default:     return "❓"
    }
}
```

## Error Handling

| nmcli Error | User Message |
|---|---|
| "No network with SSID" | "Network not found. Try refreshing." |
| "Secrets were required" | "Incorrect password." |
| "Timeout" | "Connection timed out. Check signal." |
| "Device not found" | "No WiFi adapter detected." |
| "Not authorized" | "WiFi permission denied. Check polkit." |
