package ollama

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// Daemon manages the Ollama server process.
type Daemon struct {
	BinaryPath string
	Host       string
	ModelsDir  string
	cmd        *exec.Cmd
}

// NewDaemon creates a daemon manager with defaults.
func NewDaemon() *Daemon {
	return &Daemon{
		BinaryPath: "/usr/bin/ollama",
		Host:       "127.0.0.1:11434",
		ModelsDir:  "/opt/models",
	}
}

// Start launches the Ollama server process.
func (d *Daemon) Start(ctx context.Context) error {
	if d.IsRunning() {
		return nil
	}

	d.cmd = exec.CommandContext(ctx, d.BinaryPath, "serve")
	d.cmd.Env = append(os.Environ(),
		"OLLAMA_HOST="+d.Host,
		"OLLAMA_MODELS="+d.ModelsDir,
	)
	d.cmd.Stdout = os.Stdout
	d.cmd.Stderr = os.Stderr

	if err := d.cmd.Start(); err != nil {
		return fmt.Errorf("start ollama: %w", err)
	}
	return nil
}

// Stop gracefully stops the Ollama server.
func (d *Daemon) Stop(ctx context.Context) error {
	if d.cmd == nil || d.cmd.Process == nil {
		return nil
	}
	if err := d.cmd.Process.Signal(os.Interrupt); err != nil {
		return fmt.Errorf("signal ollama: %w", err)
	}
	return nil
}

// IsRunning checks if Ollama is reachable.
func (d *Daemon) IsRunning() bool {
	client := NewClient(d.Host)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return client.IsHealthy(ctx)
}

// WaitReady polls until Ollama is ready or context is cancelled.
func (d *Daemon) WaitReady(ctx context.Context) error {
	client := NewClient(d.Host)
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if client.IsHealthy(ctx) {
				return nil
			}
		}
	}
}
