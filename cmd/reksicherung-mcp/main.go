// Command reksicherung-mcp serves the high-level Reksicherung MCP: Skills over
// MCP (skills from internal/skills) plus the restore_check tool surface.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, stdin io.ReadCloser, stdout io.WriteCloser) error {
	server, err := newMCPServer()
	if err != nil {
		return err
	}
	return serve(ctx, server, stdin, stdout)
}
