// Command impulse is the unified Impulse Platform + Compute CLI: manage
// projects, environments, promotions, all 8 managed services, DNS, Compute
// workloads/sandboxes, and the environment-pinned MCP server.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/app"
)

// version is stamped on release builds (-ldflags "-X main.version=...").
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	go func() {
		<-ctx.Done()
		stop()
	}()
	code := app.Main(ctx, app.Env{
		Program:  "impulse",
		Args:     os.Args[1:],
		Stdin:    os.Stdin,
		Stdout:   os.Stdout,
		Stderr:   os.Stderr,
		Getenv:   os.Getenv,
		Terminal: isTerminal(os.Stdin),
		Version:  version,
	})
	stop()
	os.Exit(code)
}
