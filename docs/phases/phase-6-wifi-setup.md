# Phase 6: WiFi Setup

> `/wifi` command to scan, connect, manage WiFi networks. nmcli backend.

## Goals

- `/wifi` slash command opens WiFi dialog
- Scan available networks
- Connect to WPA2/WPA3/Open networks
- Show connection status in status bar
- Auto-reconnect on boot

## Tasks

### 6.1 WiFi Manager (`internal/wifi/`)

- [ ] `manager.go` — nmcli wrapper: scan, connect, disconnect, status
- [ ] `scan.go` — `nmcli -t -f SSID,SIGNAL,SECURITY dev wifi list`
- [ ] `connect.go` — `nmcli dev wifi connect <SSID> password <pass>`
- [ ] `status.go` — `nmcli -t -f NAME,TYPE,DEVICE con show --active`
- [ ] `stored.go` — List stored connections, delete
- [ ] `types.go` — `Network{SSID, Signal, Security, Connected}`

### 6.2 nmcli Integration

```bash
# Scan
nmcli dev wifi rescan
nmcli -t -f SSID,SIGNAL,SECURITY,IN-USE dev wifi list

# Connect (WPA2)
nmcli dev wifi connect "MyNetwork" password "secret123"

# Connect (Open)
nmcli dev wifi connect "OpenNetwork"

# Status
nmcli -t -f GENERAL.CONNECTION,IP4.ADDRESS dev show wlan0

# Disconnect
nmcli dev disconnect wlan0

# Auto-connect saved
nmcli connection up "MyNetwork"
```

### 6.3 WiFi TUI Dialog (`internal/tui/views/wifi/`)

- [ ] `model.go` — WiFi dialog model
- [ ] `list.go` — Network list with signal strength bars, security icon
- [ ] `password.go` — Password input dialog
- [ ] `connecting.go` — Connecting spinner + timeout
- [ ] `status.go` — Current connection info (SSID, IP, signal)

### 6.4 UI Design

```
┌─ WiFi Setup ──────────────────────────────────────┐
│                                                     │
│  Available Networks:                                │
│  ▸ MyNetwork       ████████░░  WPA2    ◀ connected │
│    CoffeeShop      ██████░░░░  Open                │
│    Neighbor_5G     ██████████  WPA3                │
│    FreeWiFi        ██░░░░░░░░  Open                │
│                                                     │
│  Status: Connected to MyNetwork                     │
│  IP: 192.168.1.42 | Signal: 85% | Freq: 5GHz      │
│                                                     │
│  [Connect] [Disconnect] [Forget] [Refresh]         │
└─────────────────────────────────────────────────────┘
```

### 6.5 Auto-Connect

- [ ] On boot, try last known network
- [ ] If fail, show WiFi dialog automatically
- [ ] Background scan every 30s for signal updates

## Acceptance Criteria

- `/wifi` opens WiFi dialog in TUI
- Networks list populates with scan results
- Connect to WPA2 network with password
- Connection status shows in status bar
- Stored networks reconnect automatically
- `Esc` closes dialog

## Dependencies

- Phase 3 (TUI shell, slash commands)

## Estimated Effort

~2-3 days
