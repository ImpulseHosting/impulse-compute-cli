package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

// Exit codes (C6-02 §5): stable, for scripts and agents.
const (
	exitOK          = 0
	exitError       = 1   // any other error
	exitUsage       = 2   // a flag, an argument, no key, a prompt needed with no terminal
	exitKey         = 3   // unauthenticated, forbidden, expired or revoked
	exitNotFound    = 4   // not found or gone
	exitRefused     = 5   // a conflict, a precondition, an invalid parameter, a quota
	exitTryLater    = 6   // rate limited, or unavailable after the retries
	exitFailed      = 7   // the deployment, build or run failed
	exitTimedOut    = 8   // the wait timed out; the work goes on
	exitSuperseded  = 9   // overtaken by a newer deployment
	exitNoAnswer    = 10  // no answer: network, DNS, TLS
	exitInterrupted = 130 // SIGINT
)

// usageError is a mistake in how the CLI was called.
type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return &usageError{fmt.Sprintf(format, args...)} }

// errHelp is a command's -h: its usage was asked for.
var errHelp = errors.New("help")

// outcome is an end the CLI reports with its own exit code (a deployment
// that failed, a wait that timed out): its message has been shown.
type outcome struct {
	code int
	msg  string
}

func (o *outcome) Error() string { return o.msg }

// exitWith is an outcome: msg shown, code the exit.
func exitWith(code int, format string, args ...any) error {
	return &outcome{code: code, msg: fmt.Sprintf(format, args...)}
}

// passthrough is a workload command's own exit code (sandbox exec, jobs run
// --wait): the CLI exits with it.
type passthrough struct{ code int }

func (p *passthrough) Error() string { return fmt.Sprintf("exit %d", p.code) }

// exitCode maps an error to its exit code: from the problem's code first,
// its status only after (quota_exceeded comes as 409 and as 429).
func exitCode(err error) int {
	var (
		u   *usageError
		o   *outcome
		p   *passthrough
		e   *compute.Error
		ce  *compute.ConnectionError
		pe  *platform.Error
		pce *platform.ConnectionError
	)
	switch {
	case err == nil:
		return exitOK
	case errors.As(err, &p):
		return p.code
	case errors.As(err, &o):
		return o.code
	case errors.As(err, &u):
		return exitUsage
	case errors.As(err, &ce), errors.As(err, &pce):
		// Before the context errors: a call's own timeout, or a network's,
		// is no answer, never the caller's interrupt or deadline.
		return exitNoAnswer
	case errors.Is(err, context.Canceled):
		return exitInterrupted
	case errors.Is(err, context.DeadlineExceeded):
		return exitTimedOut
	case errors.As(err, &e):
		switch {
		case e.Code == "quota_exceeded":
			return exitRefused
		case e.Status == 401 || e.Status == 403:
			return exitKey
		case e.Status == 404 || e.Status == 410:
			return exitNotFound
		case e.Status == 400 || e.Status == 409 || e.Status == 412 || e.Status == 422:
			return exitRefused
		case e.Status == 429 || e.Status == 502 || e.Status == 503 || e.Status == 504:
			return exitTryLater
		}
		return exitError
	case errors.As(err, &pe):
		switch {
		case pe.Status == 401 || pe.Status == 403:
			return exitKey
		case pe.Status == 404 || pe.Status == 410:
			return exitNotFound
		case pe.Status == 400 || pe.Status == 409 || pe.Status == 412 || pe.Status == 422:
			return exitRefused
		case pe.Status == 429 || pe.Status == 502 || pe.Status == 503 || pe.Status == 504:
			return exitTryLater
		}
		return exitError
	}
	return exitError
}

// finish reports err (once) and answers the exit code.
func (a *app) finish(err error) int {
	code := exitCode(err)
	var p *passthrough
	switch {
	case err == nil, errors.As(err, &p):
	case errors.Is(err, errHelp):
		return exitOK
	case a.json:
		a.event("error", map[string]any{"message": err.Error(), "exit_code": code, "detail": errorDetail(err)})
	default:
		fmt.Fprintf(a.env.Stderr, "%s: %s\n", a.prog(), err)
	}
	return code
}

// errorDetail is an API error's fields, for --json.
func errorDetail(err error) map[string]any {
	var e *compute.Error
	if errors.As(err, &e) {
		return map[string]any{"status": e.Status, "code": e.Code, "detail": e.Detail, "request_id": e.RequestID,
			"invalid_params": e.InvalidParams, "retryable": e.Retryable}
	}
	var pe *platform.Error
	if errors.As(err, &pe) {
		return map[string]any{"status": pe.Status, "code": pe.Code, "detail": pe.Message, "request_id": pe.RequestID,
			"retryable": pe.Retryable}
	}
	return nil
}
