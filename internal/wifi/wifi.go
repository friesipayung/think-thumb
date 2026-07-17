package wifi

import (
	"fmt"
	"os/exec"
	"strings"
)

// Network represents a WiFi network.
type Network struct {
	SSID     string
	Signal   int
	Security string
	InUse    bool
	BSSID    string
	Freq     string
}

// ConnectionStatus represents current WiFi status.
type ConnectionStatus struct {
	Connected bool
	SSID      string
	IP        string
	Signal    int
	Freq      string
	Device    string
}

// Manager manages WiFi via nmcli.
type Manager struct {
	Interface string
	execFunc  func(name string, args ...string) (string, error)
}

// NewManager creates a WiFi manager for the given interface.
func NewManager(iface string) *Manager {
	return &Manager{
		Interface: iface,
		execFunc:  runCmd,
	}
}

// Scan returns available WiFi networks.
func (m *Manager) Scan() ([]Network, error) {
	out, err := m.execFunc("nmcli", "-t", "-f", "SSID,SIGNAL,SECURITY,IN-USE,BSSID,FREQ", "dev", "wifi", "list")
	if err != nil {
		return nil, fmt.Errorf("nmcli scan: %w", err)
	}

	var networks []Network
	seen := make(map[string]bool)

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// nmcli -t uses colon delimiter, but SSIDs can contain colons
		// Format: SSID:SIGNAL:SECURITY:IN-USE:BSSID:FREQ
		// Parse from the end since BSSID is fixed format (XX:XX:XX:XX:XX:XX)
		parts := parseNmcliLine(line)
		if len(parts) < 6 {
			continue
		}

		ssid := parts[0]
		if ssid == "" || ssid == "--" {
			continue
		}
		if seen[ssid+parts[4]] {
			continue // deduplicate by SSID+BSSID
		}
		seen[ssid+parts[4]] = true

		signal := 0
		fmt.Sscanf(parts[1], "%d", &signal)

		network := Network{
			SSID:     ssid,
			Signal:   signal,
			Security: parts[2],
			InUse:    parts[3] == "*",
			BSSID:    parts[4],
			Freq:     parseFreq(parts[5]),
		}
		networks = append(networks, network)
	}

	return networks, nil
}

// Connect connects to a WiFi network with password.
func (m *Manager) Connect(ssid, password string) error {
	_, err := m.execFunc("nmcli", "dev", "wifi", "connect", ssid, "password", password)
	if err != nil {
		return mapNmcliError(err)
	}
	return nil
}

// ConnectOpen connects to an open WiFi network.
func (m *Manager) ConnectOpen(ssid string) error {
	_, err := m.execFunc("nmcli", "dev", "wifi", "connect", ssid)
	if err != nil {
		return mapNmcliError(err)
	}
	return nil
}

// Disconnect disconnects from the current WiFi.
func (m *Manager) Disconnect() error {
	_, err := m.execFunc("nmcli", "dev", "disconnect", m.Interface)
	if err != nil {
		return fmt.Errorf("disconnect: %w", err)
	}
	return nil
}

// Status returns the current WiFi connection status.
func (m *Manager) Status() (*ConnectionStatus, error) {
	out, err := m.execFunc("nmcli", "-t", "-f", "GENERAL.CONNECTION,IP4.ADDRESS,SIGNAL,FREQ,GENERAL.DEVICE", "dev", "show", m.Interface)
	if err != nil {
		return nil, fmt.Errorf("nmcli status: %w", err)
	}

	status := &ConnectionStatus{Device: m.Interface}
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch {
		case strings.Contains(key, "GENERAL.CONNECTION"):
			if val != "" && val != "--" {
				status.SSID = val
				status.Connected = true
			}
		case strings.Contains(key, "IP4.ADDRESS"):
			status.IP = val
		case key == "SIGNAL":
			fmt.Sscanf(val, "%d", &status.Signal)
		case key == "FREQ":
			status.Freq = parseFreq(val)
		}
	}

	return status, nil
}

// Forget removes a stored WiFi connection.
func (m *Manager) Forget(ssid string) error {
	_, err := m.execFunc("nmcli", "connection", "delete", ssid)
	if err != nil {
		return fmt.Errorf("forget %s: %w", ssid, err)
	}
	return nil
}

// Stored returns stored WiFi connection names.
func (m *Manager) Stored() ([]string, error) {
	out, err := m.execFunc("nmcli", "-t", "-f", "NAME,TYPE", "con", "show")
	if err != nil {
		return nil, fmt.Errorf("nmcli stored: %w", err)
	}

	var names []string
	for _, line := range strings.Split(out, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 && strings.Contains(parts[1], "wireless") {
			names = append(names, parts[0])
		}
	}
	return names, nil
}

// AutoConnect tries to activate the last known connection.
func (m *Manager) AutoConnect() error {
	stored, err := m.Stored()
	if err != nil {
		return err
	}
	if len(stored) == 0 {
		return fmt.Errorf("no stored connections")
	}
	_, err = m.execFunc("nmcli", "connection", "up", stored[0])
	return err
}

// SignalBars returns a visual signal strength indicator.
func SignalBars(signal int) string {
	switch {
	case signal >= 80:
		return "████"
	case signal >= 60:
		return "███░"
	case signal >= 40:
		return "██░░"
	case signal >= 20:
		return "█░░░"
	default:
		return "░░░░"
	}
}

// SecurityIcon returns an icon for the security type.
func SecurityIcon(sec string) string {
	switch sec {
	case "WPA3":
		return "🔒"
	case "WPA2":
		return "🔐"
	case "WEP":
		return "⚠"
	case "Open":
		return "🔓"
	default:
		return "❓"
	}
}

func parseFreq(raw string) string {
	if strings.Contains(raw, "5") {
		return "5GHz"
	}
	return "2.4GHz"
}

// parseNmcliLine parses nmcli -t output (colon-delimited).
// nmcli escapes colons in values with \: (e.g. BSSID AA\:BB\:CC\:DD\:EE\:FF).
func parseNmcliLine(line string) []string {
	// Split on unescaped colons
	var parts []string
	current := ""
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) && line[i+1] == ':' {
			current += ":"
			i++ // skip the colon
		} else if line[i] == ':' {
			parts = append(parts, current)
			current = ""
		} else {
			current += string(line[i])
		}
	}
	parts = append(parts, current)
	return parts
}

func mapNmcliError(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "No network with SSID"):
		return fmt.Errorf("network not found, try refreshing")
	case strings.Contains(msg, "Secrets were required"):
		return fmt.Errorf("incorrect password")
	case strings.Contains(msg, "Timeout"):
		return fmt.Errorf("connection timed out, check signal")
	case strings.Contains(msg, "Device not found"):
		return fmt.Errorf("no WiFi adapter detected")
	case strings.Contains(msg, "Not authorized"):
		return fmt.Errorf("WiFi permission denied, check polkit")
	default:
		return err
	}
}

func runCmd(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s: %w", strings.TrimSpace(string(out)), err)
	}
	return strings.TrimSpace(string(out)), nil
}
