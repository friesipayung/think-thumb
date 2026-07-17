package wifi

import (
	"fmt"
	"strings"
	"testing"
)

// mockExec creates a mock exec function that returns preset outputs.
func mockExec(outputs map[string]string, errors map[string]error) func(string, ...string) (string, error) {
	return func(name string, args ...string) (string, error) {
		key := name + " " + strings.Join(args, " ")
		if err, ok := errors[key]; ok {
			return "", err
		}
		if out, ok := outputs[key]; ok {
			return out, nil
		}
		return "", fmt.Errorf("unexpected command: %s", key)
	}
}

func TestScan(t *testing.T) {
	output := `MyNetwork:85:WPA2:*:AA\:BB\:CC\:DD\:EE\:FF:2412
OpenNet:60:Open::11\:22\:33\:44\:55\:66:5180
MyNetwork:70:WPA2::AA\:BB\:CC\:DD\:EE\:00:5240`

	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli -t -f SSID,SIGNAL,SECURITY,IN-USE,BSSID,FREQ dev wifi list": output,
	}, nil)

	networks, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan() error: %v", err)
	}

	if len(networks) != 3 {
		t.Fatalf("len(networks) = %d, want 3", len(networks))
	}

	if networks[0].SSID != "MyNetwork" {
		t.Errorf("SSID = %q, want %q", networks[0].SSID, "MyNetwork")
	}
	if networks[0].Signal != 85 {
		t.Errorf("Signal = %d, want 85", networks[0].Signal)
	}
	if networks[0].Security != "WPA2" {
		t.Errorf("Security = %q, want %q", networks[0].Security, "WPA2")
	}
	if !networks[0].InUse {
		t.Error("first network should be InUse")
	}
	if networks[1].Freq != "5GHz" {
		t.Errorf("Freq = %q, want %q", networks[1].Freq, "5GHz")
	}
}

func TestConnect(t *testing.T) {
	m := NewManager("wlan0")
	called := false
	m.execFunc = func(name string, args ...string) (string, error) {
		called = true
		if !strings.Contains(strings.Join(args, " "), "MyNetwork") {
			t.Error("SSID not in args")
		}
		if !strings.Contains(strings.Join(args, " "), "password123") {
			t.Error("password not in args")
		}
		return "successfully connected", nil
	}

	if err := m.Connect("MyNetwork", "password123"); err != nil {
		t.Fatalf("Connect() error: %v", err)
	}
	if !called {
		t.Error("execFunc not called")
	}
}

func TestConnectError(t *testing.T) {
	m := NewManager("wlan0")
	m.execFunc = mockExec(nil, map[string]error{
		"nmcli dev wifi connect BadNet password wrong": fmt.Errorf("Secrets were required"),
	})

	err := m.Connect("BadNet", "wrong")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "incorrect password") {
		t.Errorf("error = %q, want contain 'incorrect password'", err.Error())
	}
}

func TestConnectOpen(t *testing.T) {
	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli dev wifi connect OpenNet": "connected",
	}, nil)

	if err := m.ConnectOpen("OpenNet"); err != nil {
		t.Fatalf("ConnectOpen() error: %v", err)
	}
}

func TestDisconnect(t *testing.T) {
	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli dev disconnect wlan0": "disconnected",
	}, nil)

	if err := m.Disconnect(); err != nil {
		t.Fatalf("Disconnect() error: %v", err)
	}
}

func TestStatus(t *testing.T) {
	output := `GENERAL.CONNECTION:MyNetwork
IP4.ADDRESS[1]:192.168.1.100/24
SIGNAL:85
FREQ:2412
GENERAL.DEVICE:wlan0`

	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli -t -f GENERAL.CONNECTION,IP4.ADDRESS,SIGNAL,FREQ,GENERAL.DEVICE dev show wlan0": output,
	}, nil)

	status, err := m.Status()
	if err != nil {
		t.Fatalf("Status() error: %v", err)
	}
	if !status.Connected {
		t.Error("should be connected")
	}
	if status.SSID != "MyNetwork" {
		t.Errorf("SSID = %q, want %q", status.SSID, "MyNetwork")
	}
	if status.Signal != 85 {
		t.Errorf("Signal = %d, want 85", status.Signal)
	}
}

func TestStatusDisconnected(t *testing.T) {
	output := `GENERAL.CONNECTION:--
IP4.ADDRESS[1]:
SIGNAL:0
FREQ:2412
GENERAL.DEVICE:wlan0`

	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli -t -f GENERAL.CONNECTION,IP4.ADDRESS,SIGNAL,FREQ,GENERAL.DEVICE dev show wlan0": output,
	}, nil)

	status, _ := m.Status()
	if status.Connected {
		t.Error("should not be connected")
	}
}

func TestForget(t *testing.T) {
	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli connection delete MyNetwork": "deleted",
	}, nil)

	if err := m.Forget("MyNetwork"); err != nil {
		t.Fatalf("Forget() error: %v", err)
	}
}

func TestStored(t *testing.T) {
	output := `MyNetwork:802-11-wireless
HomeNet:802-11-wireless
Wired:802-3-ethernet`

	m := NewManager("wlan0")
	m.execFunc = mockExec(map[string]string{
		"nmcli -t -f NAME,TYPE con show": output,
	}, nil)

	stored, err := m.Stored()
	if err != nil {
		t.Fatalf("Stored() error: %v", err)
	}
	if len(stored) != 2 {
		t.Errorf("len(stored) = %d, want 2", len(stored))
	}
	if stored[0] != "MyNetwork" {
		t.Errorf("stored[0] = %q, want %q", stored[0], "MyNetwork")
	}
}

func TestSignalBars(t *testing.T) {
	tests := []struct {
		signal int
		want   string
	}{
		{90, "████"},
		{70, "███░"},
		{50, "██░░"},
		{30, "█░░░"},
		{10, "░░░░"},
	}
	for _, tt := range tests {
		got := SignalBars(tt.signal)
		if got != tt.want {
			t.Errorf("SignalBars(%d) = %q, want %q", tt.signal, got, tt.want)
		}
	}
}

func TestSecurityIcon(t *testing.T) {
	tests := []struct {
		sec  string
		want string
	}{
		{"WPA3", "🔒"},
		{"WPA2", "🔐"},
		{"WEP", "⚠"},
		{"Open", "🔓"},
		{"Unknown", "❓"},
	}
	for _, tt := range tests {
		got := SecurityIcon(tt.sec)
		if got != tt.want {
			t.Errorf("SecurityIcon(%q) = %q, want %q", tt.sec, got, tt.want)
		}
	}
}

func TestParseFreq(t *testing.T) {
	if parseFreq("5180") != "5GHz" {
		t.Errorf("parseFreq(5180) = %q, want %q", parseFreq("5180"), "5GHz")
	}
	if parseFreq("2412") != "2.4GHz" {
		t.Errorf("parseFreq(2412) = %q, want %q", parseFreq("2412"), "2.4GHz")
	}
}

func TestMapNmcliError(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"No network with SSID 'test'", "network not found"},
		{"Secrets were required", "incorrect password"},
		{"Timeout", "timed out"},
		{"Device not found", "no WiFi adapter"},
		{"Not authorized", "permission denied"},
	}
	for _, tt := range tests {
		err := mapNmcliError(fmt.Errorf("%s", tt.input))
		if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("mapNmcliError(%q) = %q, want contain %q", tt.input, err.Error(), tt.want)
		}
	}
}
