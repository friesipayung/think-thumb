// Package main is the entry point for the Think-Thumb CLI utilities.
package main

import (
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "--version", "-v":
		fmt.Printf("thumbcli %s\n", version)
	case "hw-detect":
		fmt.Println("Hardware detection (not yet implemented)")
	case "config-gen":
		fmt.Println("Config generation (not yet implemented)")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "Usage: thumbcli <command>")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Commands:")
	fmt.Fprintln(os.Stderr, "  hw-detect    Detect hardware capabilities")
	fmt.Fprintln(os.Stderr, "  config-gen   Generate configuration from hardware specs")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Flags:")
	fmt.Fprintln(os.Stderr, "  --version    Print version")
}
