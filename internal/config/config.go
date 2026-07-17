// Package config manages Think-Thumb configuration.
//
// Configuration is stored in TOML format at /etc/think-thumb/config.toml.
package config

import "github.com/BurntSushi/toml"

// Config is the top-level Think-Thumb configuration.
type Config struct {
	Ollama   OllamaConfig   `toml:"ollama"`
	Model    ModelConfig    `toml:"model"`
	TUI      TUIConfig      `toml:"tui"`
	Network  NetworkConfig  `toml:"network"`
	Storage  StorageConfig  `toml:"storage"`
	Agent    AgentConfig    `toml:"agent"`
}

// OllamaConfig holds Ollama server settings.
type OllamaConfig struct {
	Host      string `toml:"host"`
	ModelsDir string `toml:"models_dir"`
	KeepAlive string `toml:"keep_alive"`
}

// ModelConfig holds model selection and quantization.
type ModelConfig struct {
	Name   string `toml:"name"`
	Tag    string `toml:"tag"`
	Quant  string `toml:"quant"`
}

// TUIConfig holds TUI display settings.
type TUIConfig struct {
	Theme      string `toml:"theme"`
	ShowImages bool   `toml:"show_images"`
	ImageBackend string `toml:"image_backend"`
}

// NetworkConfig holds network settings.
type NetworkConfig struct {
	WiFiInterface string `toml:"wifi_interface"`
}

// StorageConfig holds storage paths.
type StorageConfig struct {
	ModelsDir   string `toml:"models_dir"`
	DatabaseDir string `toml:"database_dir"`
	TempDir     string `toml:"temp_dir"`
}

// AgentConfig holds AI agent settings.
type AgentConfig struct {
	MaxTokens   int    `toml:"max_tokens"`
	Temperature float64 `toml:"temperature"`
	SystemPrompt string `toml:"system_prompt"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		Ollama: OllamaConfig{
			Host:      "127.0.0.1:11434",
			ModelsDir: "/opt/models",
			KeepAlive: "5m",
		},
		Model: ModelConfig{
			Name:  "gemma4",
			Tag:   "e2b",
			Quant: "Q4_K_M",
		},
		TUI: TUIConfig{
			Theme:        "default",
			ShowImages:   true,
			ImageBackend: "sixel",
		},
		Storage: StorageConfig{
			ModelsDir:   "/opt/models",
			DatabaseDir: "/var/lib/think-thumb",
			TempDir:     "/tmp/think-thumb",
		},
		Agent: AgentConfig{
			MaxTokens:   2048,
			Temperature: 0.7,
		},
	}
}

// Load reads configuration from a TOML file.
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()
	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes configuration to a TOML file.
func Save(cfg *Config, path string) error {
	// TODO: implement with os.Create + toml.Encode
	return nil
}
