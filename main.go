package main

import (
	"fmt"
	"os"
	"os/exec"
)

// This is the root entry point that delegates to cmd/server/main.go
// Run the server directly with: go run ./cmd/server
func main() {
	fmt.Println("Starting Slice API Server...")
	fmt.Println("Tip: Run directly with 'go run ./cmd/server' for faster startup")

	cmd := exec.Command("go", "run", "./cmd/server")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start server: %v\n", err)
		os.Exit(1)
	}
}
