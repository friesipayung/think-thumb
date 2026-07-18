// Think-Thumb USB Installer
// Interactive TUI to create a bootable Think-Thumb USB drive.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/friesipayung/think-thumb/internal/installer"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v":
			fmt.Printf("thumbinstall %s\n", version)
			os.Exit(0)
		case "--help", "-h":
			printUsage()
			os.Exit(0)
		case "--noninteractive", "-n":
			runNonInteractive()
			os.Exit(0)
		}
	}

	// Run TUI installer
	p := tea.NewProgram(installer.NewInstaller(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Think-Thumb USB Installer v" + version)
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  thumbinstall                    Launch interactive TUI installer")
	fmt.Println("  thumbinstall --noninteractive   Run with CLI flags (no TUI)")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  --version        Print version")
	fmt.Println("  --help           Show this help")
	fmt.Println("  --noninteractive Skip TUI, use CLI flags")
	fmt.Println("  --iso PATH       Path to ISO file")
	fmt.Println("  --device PATH    Target USB device (e.g., /dev/sdb)")
	fmt.Println("  --model NAME     AI model tag (e.g., gemma4:e2b)")
	fmt.Println("  --persist-size N Persistence partition size in GB")
}

func runNonInteractive() {
	// Parse flags (simplified)
	args := os.Args[2:]
	flags := make(map[string]string)
	for i := 0; i < len(args)-1; i += 2 {
		if args[i][:2] == "--" {
			flags[args[i][2:]] = args[i+1]
		}
	}

	required := []string{"iso", "device"}
	for _, r := range required {
		if _, ok := flags[r]; !ok {
			fmt.Fprintf(os.Stderr, "Error: --%s required in non-interactive mode\n", r)
			os.Exit(1)
		}
	}

	fmt.Println("Non-interactive mode (not yet implemented)")
	fmt.Printf("ISO: %s\n", flags["iso"])
	fmt.Printf("Device: %s\n", flags["device"])
}
