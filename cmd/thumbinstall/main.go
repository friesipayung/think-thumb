// Package main is the entry point for the Think-Thumb USB installer.
package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Printf("thumbinstall %s\n", version)
		os.Exit(0)
	}

	fmt.Println("Think-Thumb USB Installer v" + version)
	fmt.Println()
	fmt.Println("Interactive TUI installer (not yet implemented)")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  thumbinstall                Launch interactive installer")
	fmt.Println("  thumbinstall --version      Print version")
}
