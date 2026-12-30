package app

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// sub runs one of a command's subcommands.
func (a *app) sub(name string, args []string, subs map[string]func([]string) error) error {
	if len(args) > 0 && isHelp(args[0]) {
		a.subHelp(name, subs)
		return errHelp
	}
	if len(args) == 0 {
		return usagef("%s takes a subcommand: %s", name, keys(subs))
	}
	f, ok := subs[args[0]]
	if !ok {
		return usagef("%s has no subcommand %q: %s", name, args[0], keys(subs))
	}
	return f(args[1:])
}

func keys(m map[string]func([]string) error) string {
	preferred := []string{"list", "get", "use", "add", "create", "source", "vulnerabilities", "set", "unset", "run", "exec", "cp", "ports", "expose", "check", "move", "destroy",
		"delete", "remove", "rm", "rollback", "wait", "remote", "credential", "link", "installations", "repos", "unbind", "events", "webhook", "set-url",
		"pause", "resume", "verify", "rotate", "activate", "test"}
	seen := make(map[string]bool, len(m))
	var parts []string
	for _, k := range preferred {
		if _, ok := m[k]; ok {
			parts = append(parts, k)
			seen[k] = true
		}
	}
	var rest []string
	for k := range m {
		if !seen[k] {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	parts = append(parts, rest...)
	return strings.Join(parts, ", ")
}

func (a *app) services(args []string) error {
	return a.sub("services", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("services list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			var all []compute.Service
			var cursor *string
			for {
				page, err := c.ListServices(a.ctx, &compute.ListServicesParams{Cursor: cursor})
				if err != nil {
					return err
				}
				all = append(all, page.Items...)
				if page.NextCursor == nil || *page.NextCursor == "" {
					break
				}
				cursor = page.NextCursor
			}
			if a.json {
				return a.printJSON(map[string]any{"items": orEmpty(all)})
			}
			var rows [][]string
			for _, s := range all {
				rows = append(rows, []string{s.Name, s.Kind, s.State, str(s.CurrentDeployment), str(s.URL)})
			}
			a.table([]string{"NAME", "KIND", "STATE", "DEPLOYMENT", "URL"}, rows)
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("services get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("services get takes a service")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			s, err := c.GetService(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(s)
			}
			fmt.Fprintf(a.out(), "%s (%s): %s, %s\n", s.Name, s.ID, s.Kind, s.State)
			fmt.Fprintf(a.out(), "deployment: %s\nurl: %s\n", or(str(s.CurrentDeployment), "none"), or(str(s.URL), "none"))
			if len(s.Bindings) > 0 {
				fmt.Fprintln(a.out(), "bindings:")
				for _, b := range s.Bindings {
					var parts []string
					if b.Access != "" {
						parts = append(parts, "access="+b.Access)
					}
					if b.Prefix != nil && *b.Prefix != "" {
						parts = append(parts, "prefix="+*b.Prefix)
					}
					if b.Previews != nil {
						if *b.Previews {
							parts = append(parts, "previews=on")
						} else {
							parts = append(parts, "previews=off")
						}
					}
					if b.Generation != "" {
						parts = append(parts, "gen="+b.Generation)
					}
					if b.Stale {
						parts = append(parts, "stale")
					}
					if len(parts) > 0 {
						fmt.Fprintf(a.out(), "  - %s (%s)\n", b.Binding, strings.Join(parts, ", "))
					} else {
						fmt.Fprintf(a.out(), "  - %s\n", b.Binding)
					}
				}
			}
			return nil
		},
		"create": func(args []string) error {
			fs := a.flags("services create")
			kind := fs.String("kind", "http", "http, worker or function")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("services create takes a name")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			s, err := c.CreateService(a.ctx, compute.ServiceCreate{Name: pos[0], Kind: kind})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(s)
			}
			fmt.Fprintf(a.out(), "Created %s (%s), %s. Deploy it with impulse-compute deploy --service %s\n", s.Name, s.ID, s.Kind, s.Name)
			return nil
		},
		"source":          a.serviceSource,
		"vulnerabilities": a.serviceVulnerabilities,
		"delete": func(args []string) error {
			fs := a.flags("services delete")
			noWait := fs.Bool("no-wait", false, "answer once the deletion is accepted")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("services delete takes a service")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.DeleteService(a.ctx, pos[0])
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, *noWait, 10*time.Minute, "Deleted "+pos[0]+".")
		},
	})
}

// finishOperation waits for an operation (unless told not to) and reports
// how it ended.
func (a *app) finishOperation(c *compute.Client, op *compute.Operation, noWait bool, timeout time.Duration, done string) error {
	if !noWait && !op.Terminal {
		ctx, cancel := context.WithTimeout(a.ctx, timeout)
		defer cancel()
		got, err := c.WaitOperation(ctx, op.ID, nil)
		if err != nil {
			return a.waitErr(ctx, err, op.ID)
		}
		op = got
	}
	if a.json {
		if err := a.printJSON(op); err != nil {
			return err
		}
	}
	switch {
	case !op.Terminal:
		if !a.json {
			a.say("Accepted: operation %s.", op.ID)
		}
		return nil
	case op.State == "succeeded" && str(op.ReasonCode) == "superseded":
		return exitWith(exitSuperseded, "operation %s was overtaken: a newer change took its place", op.ID)
	case op.State == "succeeded":
		if !a.json {
			fmt.Fprintln(a.out(), done)
		}
		return nil
	}
	return exitWith(exitFailed, "operation %s %s: %s", op.ID, op.State, str(op.ReasonCode))
}

func (a *app) deployments(args []string) error {
	return a.sub("deployments", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("deployments list")
			limit := fs.Int64("limit", 20, "how many, newest first")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("deployments list takes a service")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			page, err := c.ListDeployments(a.ctx, pos[0], &compute.ListDeploymentsParams{Limit: limit})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(page)
			}
			var rows [][]string
			for _, d := range page.Items {
				rows = append(rows, []string{d.ID, d.State, str(d.Trigger), d.CreatedAt, str(d.Message)})
			}
			a.table([]string{"DEPLOYMENT", "STATE", "TRIGGER", "CREATED", "MESSAGE"}, rows)
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("deployments get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("deployments get takes a service and a deployment")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			d, err := c.GetDeployment(a.ctx, pos[0], pos[1])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(d)
			}
			fmt.Fprintf(a.out(), "%s: %s (trigger %s, created %s)\n", d.ID, d.State, or(str(d.Trigger), "-"), d.CreatedAt)
			if d.ReasonCode != nil {
				fmt.Fprintf(a.out(), "reason: %s %s\n", *d.ReasonCode, str(d.Reason))
			}
			return nil
		},
		"rollback": func(args []string) error {
			fs := a.flags("deployments rollback")
			noWait := fs.Bool("no-wait", false, "answer once the rollback is accepted")
			timeout := fs.Duration("timeout", 10*time.Minute, "how long to wait")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) < 1 || len(pos) > 2 {
				return usagef("deployments rollback takes a service, and the deployment to go back to (else the one before the current)")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			to := ""
			if len(pos) == 2 {
				to = pos[1]
			} else {
				to, err = a.previousOf(a.ctx, c, pos[0])
				if err != nil {
					return err
				}
			}
			op, err := c.ActivateDeployment(a.ctx, pos[0], to)
			if err != nil {
				return err
			}
			a.say("Activating %s on %s (operation %s).", to, pos[0], op.ID)
			return a.finishOperation(c, op, *noWait, *timeout, pos[0]+" serves "+to+".")
		},
	})
}

// previousOf is the deployment that served before the service's current
// one: of those made before it that were active once (superseded since),
// the one activated last. So a rollback after a rollback goes further back,
// never forward to the deployment rolled back from, and a rollback after a
// deploy goes to what served before that deploy, even when a deployment
// rolled back from earlier is newer.
func (a *app) previousOf(ctx context.Context, c *compute.Client, service string) (string, error) {
	sv, err := c.GetService(ctx, service)
	if err != nil {
		return "", err
	}
	current := str(sv.CurrentDeployment)
	if current == "" {
		return "", exitWith(exitRefused, "%s serves no deployment to roll back from", service)
	}
	var cursor *string
	past := false
	best, bestAt := "", time.Time{}
	for pages := 0; pages < 20; pages++ {
		page, err := c.ListDeployments(ctx, service, &compute.ListDeploymentsParams{Cursor: cursor, Limit: compute.Ptr(int64(50))})
		if err != nil {
			return "", err
		}
		for _, d := range page.Items { // newest made first
			if d.ID == current {
				past = true
				continue
			}
			if past && d.State == "superseded" && d.ActivatedAt != nil {
				at, err := time.Parse(time.RFC3339Nano, *d.ActivatedAt)
				if err != nil {
					return "", fmt.Errorf("%s's activation time %q: %w", d.ID, *d.ActivatedAt, err)
				}
				if best == "" || at.After(bestAt) {
					best, bestAt = d.ID, at
				}
			}
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if best != "" {
		return best, nil
	}
	return "", exitWith(exitRefused, "%s has no earlier deployment that served: name the one to activate", service)
}

func (a *app) operations(args []string) error {
	return a.sub("operations", args, map[string]func([]string) error{
		"get": func(args []string) error {
			fs := a.flags("operations get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("operations get takes an operation")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.GetOperation(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(op)
			}
			fmt.Fprintf(a.out(), "%s %s: %s (terminal %v) %s %s\n", op.ID, op.Kind, op.State, op.Terminal, str(op.ResourceID), str(op.ReasonCode))
			return nil
		},
		"wait": func(args []string) error {
			fs := a.flags("operations wait")
			timeout := fs.Duration("timeout", 30*time.Minute, "how long to wait")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("operations wait takes an operation")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.GetOperation(a.ctx, pos[0])
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, false, *timeout, op.ID+" succeeded.")
		},
	})
}

func (a *app) audit(args []string) error {
	fs := a.flags("audit")
	since := fs.String("since", "", "events at or after this time (RFC 3339)")
	actor := fs.String("actor", "", "a key's ID, or a kind: key, platform, support, system")
	limit := fs.Int64("limit", 50, "how many, newest first")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	p := &compute.ListAuditEventsParams{Limit: limit}
	if *since != "" {
		p.Since = since
	}
	if *actor != "" {
		p.Actor = actor
	}
	page, err := c.ListAuditEvents(a.ctx, p)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(page)
	}
	var rows [][]string
	for _, e := range page.Items {
		rows = append(rows, []string{e.OccurredAt, e.Action, e.Outcome, e.ActorType + ":" + e.Actor, str(e.ResourceID), str(e.ReasonCode)})
	}
	a.table([]string{"AT", "ACTION", "OUTCOME", "ACTOR", "RESOURCE", "REASON"}, rows)
	return nil
}

// atoi64 reads a decimal integer, or answers a usage error.
func atoi64(s, what string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, usagef("%s: %q is not a number", what, s)
	}
	return n, nil
}
