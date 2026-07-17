// Package wifi manages WiFi connections via NetworkManager (nmcli).
package wifi

// Network represents a WiFi network.
type Network struct {
	SSID     string `json:"ssid"`
	Signal   int    `json:"signal"`
	Security string `json:"security"`
	BSSID    string `json:"bssid"`
}

// Status represents current WiFi status.
type Status struct {
	Connected bool   `json:"connected"`
	SSID      string `json:"ssid"`
	IP        string `json:"ip"`
	Signal    int    `json:"signal"`
}

// Manager handles WiFi operations.
type Manager struct{}

// NewManager creates a WiFi manager.
func NewManager() *Manager {
	return &Manager{}
}

// Scan returns available WiFi networks.
func (m *Manager) Scan() ([]Network, error) {
	// TODO: implement via nmcli
	return nil, nil
}

// Connect connects to a WiFi network.
func (m *Manager) Connect(ssid, password string) error {
	// TODO: implement via nmcli
	return nil
}

// Status returns current WiFi status.
func (m *Manager) Status() (*Status, error) {
	// TODO: implement via nmcli
	return nil, nil
}

// Disconnect disconnects from current WiFi.
func (m *Manager) Disconnect() error {
	// TODO: implement via nmcli
	return nil
}
