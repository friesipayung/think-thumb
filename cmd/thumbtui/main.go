// Package main is the entry point for the Think-Thumb TUI application.
package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("thumbtui %s\n", version)
		os.Exit(0)
	}

	fmt.Println("Think-Thumb TUI v" + version)
	fmt.Println("AI-powered terminal workstation")
	fmt.Println()
	fmt.Println("Starting TUI... (not yet implemented)")
}
