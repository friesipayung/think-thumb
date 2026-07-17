package hw

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

// DetectNetwork detects network interfaces from /sys/class/net.
func (d *Detector) DetectNetwork() (*NetworkSpec, error) {
	netDir := filepath.Join(d.Root, "sys", "class", "net")
	entries, err := os.ReadDir(netDir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", netDir, err)
	}

	network := &NetworkSpec{}
	for _, entry := range entries {
		name := entry.Name()
		if name == "lo" {
			continue
		}

		ifacePath := filepath.Join(netDir, name)
		adapter := Adapter{Name: name}

		// MAC address
		addr := readFileTrimmed(filepath.Join(ifacePath, "address"))
		adapter.MAC = addr

		// Driver name
		driverLink := filepath.Join(ifacePath, "device", "driver")
		if target, err := os.Readlink(driverLink); err == nil {
			adapter.Driver = filepath.Base(target)
		}

		// WiFi detection: check if wireless directory exists
		wirelessPath := filepath.Join(ifacePath, "wireless")
		isWiFi := false
		if info, err := os.Stat(wirelessPath); err == nil && info.IsDir() {
			isWiFi = true
		}

		// Also check phy80211 link
		phy80211Path := filepath.Join(ifacePath, "phy80211")
		if _, err := os.Stat(phy80211Path); err == nil {
			isWiFi = true
		}

		if isWiFi {
			network.WiFiAdapters = append(network.WiFiAdapters, adapter)
		} else {
			network.Ethernet = append(network.Ethernet, adapter)
		}
	}

	// Check connectivity
	network.Connected = checkConnected()

	return network, nil
}

// checkConnected checks if any non-loopback interface has an IP address.
func checkConnected() bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			// Check for non-link-local address
			if strings.Contains(addr.String(), ".") && !strings.HasPrefix(addr.String(), "169.254.") {
				return true
			}
			// IPv6 non-link-local
			if strings.Contains(addr.String(), ":") && !strings.HasPrefix(addr.String(), "fe80:") {
				return true
			}
		}
	}
	return false
}
