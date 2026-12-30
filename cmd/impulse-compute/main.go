// Command impulse-compute is ImpulseCompute's CLI: deploy services, follow
// their logs, run jobs and use sandboxes, through the Compute API.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/app"
)

// version is set when a release is built (-ldflags "-X main.version=…").
var version = "dev"

func main() {
	// The first Ctrl-C ends the context (a wait says what goes on); the
	// handler is then dropped, so a second Ctrl-C stops the CLI at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	go func() {
		<-ctx.Done()
		stop()
	}()
	prog := "impulse-compute"
	if len(os.Args) > 0 && strings.TrimSuffix(strings.ToLower(filepath.Base(os.Args[0])), ".exe") == "impulse" {
		prog = "impulse"
	}
	code := app.Main(ctx, app.Env{
		Program:  prog,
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
