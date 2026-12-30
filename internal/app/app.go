// Package app is the impulse-compute CLI: its commands, its profiles, its
// output and its exit codes (C6-02).
package app

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

// Env is what one run of the CLI is given (tests give their own).
type Env struct {
	Program    string   // binary name in help/errors (defaults to "impulse-compute")
	Args       []string // without the program's name
	Stdin      io.Reader
	Stdout     io.Writer
	Stderr     io.Writer
	Getenv     func(string) string
	Terminal   bool // stdin is a terminal: a prompt may be shown
	HTTPClient *http.Client
	Version    string
}

// app is one run: its streams, its global flags.
type app struct {
	env     Env
	ctx     context.Context
	profile string
	api     string
	project string
	envSlot string
	json    bool
	debug   bool
	agent   string     // the User-Agent's product: impulse-compute-cli, or -mcp
	mu      sync.Mutex // one writer at a time (a deploy's logs and states)
	// helpFS is the flag set that was asked for help (-h); helped, that
	// help is printed already.
	helpFS *flag.FlagSet
	helped bool
}

func (a *app) prog() string {
	if a != nil && a.env.Program != "" {
		return a.env.Program
	}
	return "impulse-compute"
}

var commandAliases = map[string]string{
	"envs":      "environments",
	"db":        "postgres",
	"messaging": "messages",
}

// command is one of the CLI's commands.
type command struct {
	summary string
	run     func(a *app, args []string) error
}

var commands map[string]command

func init() {
	commands = map[string]command{
		"init":         {"Scaffold impulse.yaml and starter code (node, edge, sandbox, docker)", (*app).initCmd},
		"login":        {"Log in to an environment via browser PKCE (--browser) or API key on stdin", (*app).login},
		"logout":       {"Forget a profile's key", (*app).logout},
		"whoami":       {"The environment and what the key may do", (*app).whoami},
		"services":     {"List, show, create and delete services", (*app).services},
		"slots":        {"Manage built-in production and staging deployment slots, promote/swap, canary % splits, and ImpulseID protection", (*app).slotsCmd},
		"metrics":      {"Inspect per-service request volume, error rates, latency percentiles, and cold starts", (*app).metricsCmd},
		"issues":       {"List, resolve, reopen, or ignore grouped 5xx and crash issues for a service", (*app).issuesCmd},
		"schedules":    {"List and manually trigger cron schedules for a function service", (*app).schedulesCmd},
		"bindings":     {"List environment service bindings", (*app).bindings},
		"domains":      {"Custom domains: add one, see the records to make, check, move and remove", (*app).domains},
		"previews":     {"Pull requests' previews of a service: list them, remove one until its next push", (*app).previews},
		"alerts":       {"The environment's alerts: list them, read their feed, send them to webhooks", (*app).alerts},
		"deploy":       {"Pack a directory, upload it, build and deploy it", (*app).deploy},
		"dev":          {"Run a local dev command with environment variables injected in memory (no .env file)", (*app).devCmd},
		"run":          {"Run a local command with environment variables injected in memory (no .env file)", (*app).runCmd},
		"deployments":  {"List and show deployments; roll back", (*app).deployments},
		"logs":         {"A service's or a job run's logs (--follow to stream)", (*app).logs},
		"traces":       {"The environment's traces of the last seven days; one trace's spans as a waterfall", (*app).traces},
		"tracing":      {"Whether traces are kept, at what sample ratio, and where they are exported; today's use", (*app).tracing},
		"env":          {"Environment variables (values from stdin)", (*app).envVars},
		"secrets":      {"Secret environment variables (values from stdin, never shown)", (*app).secrets},
		"jobs":         {"List jobs; run one", (*app).jobs},
		"sandbox":      {"Create sandboxes, run commands in them, copy files", (*app).sandbox},
		"operations":   {"Show or wait for an operation", (*app).operations},
		"audit":        {"The environment's audit events", (*app).audit},
		"mcp":          {"Serve MCP over stdio for a coding agent (sandboxes, deploys, logs)", (*app).mcp},
		"git":          {"Add a service's Impulse git remote to this repository (git push impulse main deploys)", (*app).gitCommands},
		"github":       {"Install the GitHub App (a link), list its installations and repositories, unbind one", (*app).github},
		"version":      {"The CLI's version", (*app).version},
		"projects":     {"List, inspect and select the active Platform project", (*app).projects},
		"status":       {"Unified overview of the active project, environments and services", (*app).statusCmd},
		"environments": {"Manage project deployment slots (alias: envs)", (*app).environmentsCmd},
		"promote":      {"Promote a release between environment slots, or approve/reject a promotion", (*app).promoteCmd},
		"postgres":     {"Manage project Postgres databases, branches, backups and psql shell (alias: db)", (*app).postgresCmd},
		"objects":      {"Manage project Objects buckets, files, keys and STS rules", (*app).objectsCmd},
		"auth":         {"Manage project Auth users, sessions and roles", (*app).authCmd},
		"search":       {"Manage project Search indexes, queries, tasks and snapshots", (*app).searchCmd},
		"vault":        {"Manage project Secrets namespaces, values and cross-service exports", (*app).vaultCmd},
		"cache":        {"Manage project Cache (Valkey) metrics, config, snapshots and CLI", (*app).cacheCmd},
		"realtime":     {"Manage project Realtime namespaces, channels, presence and tokens", (*app).realtimeCmd},
		"messages":     {"Manage project Messaging topics, subscriptions, deliveries, dead letters and keys (alias: messaging)", (*app).messagesCmd},
		"cdc":          {"Manage project PostgreSQL logical-replication CDC streams (to Realtime or Search)", (*app).cdcCmd},
		"mail":         {"Manage project Mail domains, suppressions, queue and transactional send", (*app).mailCmd},
		"dns":          {"Manage Org-scoped Platform DNS zones and records", (*app).dnsCmd},
		"action":       {"Invoke any customer-safe action on a project service by type or ID", (*app).actionCmd},
	}
}

// Main runs the CLI and answers its exit code.
func Main(ctx context.Context, e Env) int {
	if e.Getenv == nil {
		e.Getenv = func(string) string { return "" }
	}
	if e.Version == "" {
		e.Version = "dev"
	}
	compute.Version = e.Version
	platform.Version = e.Version
	a := &app{env: e, ctx: ctx}
	return a.finish(a.run(e.Args))
}

func (a *app) run(args []string) error {
	fs := a.flags(a.prog())
	a.envFlag(fs, "the environment slot (else IMPULSE_ENV or active profile)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			a.help()
			return nil
		}
		return usagef("%v", err)
	}
	if fs.NArg() == 0 {
		a.help()
		return usagef("name a command")
	}
	name, rest := fs.Arg(0), fs.Args()[1:]
	if name == "help" {
		switch {
		case len(rest) == 0 || (len(rest) == 1 && rest[0] == "help"):
			a.help()
			return nil
		case len(rest) > 3 || len(rest) == 3 && !nestedCommand(rest) || slices.ContainsFunc(rest, func(w string) bool { return strings.HasPrefix(w, "-") }):
			// Only names: a flag after them would take the --help below as
			// its value, and the command would run instead of explaining.
			return usagef("usage: %s help [COMMAND [SUBCOMMAND]]", a.prog())
		}
		// help COMMAND [SUBCOMMAND [SUBCOMMAND]]: that command's --help.
		name, rest = rest[0], append(slices.Clone(rest[1:]), "--help")
	}
	if canonical, ok := commandAliases[name]; ok {
		name = canonical
	}
	c, ok := commands[name]
	if !ok {
		return usagef("no command %q: run %s help", name, a.prog())
	}
	err := c.run(a, rest)
	if errors.Is(err, errHelp) {
		switch {
		case a.helped:
		case a.helpFS != nil:
			a.usage(a.helpFS)
		default:
			fmt.Fprintf(a.env.Stdout, "%s %s: %s\n", a.prog(), name, c.summary)
		}
		return nil
	}
	return err
}

func (a *app) help() {
	w := a.env.Stdout
	prog := a.prog()
	fmt.Fprintf(w, "%s %s: ImpulseCompute's CLI\n\nUsage: %s [--profile NAME] [--api URL] [--project ID] [--env SLOT] [--json] COMMAND ...\n\nCommands:\n", prog, a.env.Version, prog)
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, n := range names {
		fmt.Fprintf(tw, "  %s\t%s\n", n, commands[n].summary)
	}
	tw.Flush()
	fmt.Fprintf(w, `
Run %s COMMAND --help (or %s help COMMAND) for a
command's arguments, flags and subcommands.

A key comes from COMPUTE_API_KEY (with COMPUTE_API_URL) and/or
IMPULSE_PLATFORM_API_KEY (with IMPULSE_PLATFORM_API_URL), else from the
profile login saved (--profile, COMPUTE_PROFILE, else the default one).
`, prog, prog)
}

// nestedCommand reports names naming a subcommand of a subcommand (alerts
// webhook add).
func nestedCommand(names []string) bool {
	_, ok := helps[strings.Join(names, " ")]
	return ok
}

// flags is a command's flag set, with the global flags on it.
func (a *app) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() { a.helpFS = fs }
	fs.StringVar(&a.profile, "profile", a.profile, "the profile to use")
	fs.StringVar(&a.api, "api", a.api, "the Compute API's URL")
	fs.StringVar(&a.project, "project", a.project, "the Platform project ID or slug (else IMPULSE_PROJECT_ID or active profile)")
	fs.BoolVar(&a.json, "json", a.json, "answer in JSON")
	fs.BoolVar(&a.debug, "debug", a.debug, "show each call (method, path, status, request ID)")
	return fs
}

// envFlag registers the --env slot flag on commands that operate on a project
// environment slot (kept off sandbox exec, which uses --env KEY=VALUE).
func (a *app) envFlag(fs *flag.FlagSet, usage string) {
	fs.StringVar(&a.envSlot, "env", a.envSlot, usage)
}

// parse reads a command's flags wherever they are among its arguments, up
// to a "--": it answers the positional arguments, those after "--" among
// them. A positional argument names something (a service, a sandbox, a
// path), and a flag's value says something, so an empty one is refused: an
// unset shell variable would otherwise name a route the API does not have
// (read as "not found"), or widen what a command acts on (an empty --scope
// is the environment's).
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	pos, rest, err := parseArgs(fs, args)
	if err != nil {
		return nil, err
	}
	pos = append(pos, rest...)
	if slices.Contains(pos, "") {
		return nil, usagef("an argument is empty")
	}
	if err := emptyFlag(fs); err != nil {
		return nil, err
	}
	return pos, nil
}

// emptyFlag refuses a flag given an empty value, except for any flag names
// explicitly listed in allowEmpty.
func emptyFlag(fs *flag.FlagSet, allowEmpty ...string) error {
	name := ""
	fs.Visit(func(f *flag.Flag) {
		if name == "" && f.Value.String() == "" && !slices.Contains(allowEmpty, f.Name) {
			name = f.Name
		}
	})
	if name != "" {
		return usagef("--%s is empty", name)
	}
	return nil
}

// parseAllowEmpty behaves like parse, but allows the named flags to accept an
// explicit empty string (e.g. --note "" to clear an existing DNS record note).
func parseAllowEmpty(fs *flag.FlagSet, args []string, allowEmpty ...string) ([]string, error) {
	pos, rest, err := parseArgs(fs, args)
	if err != nil {
		return nil, err
	}
	pos = append(pos, rest...)
	if slices.Contains(pos, "") {
		return nil, usagef("an argument is empty")
	}
	if err := emptyFlag(fs, allowEmpty...); err != nil {
		return nil, err
	}
	return pos, nil
}

func parseArgs(fs *flag.FlagSet, args []string) (pos, rest []string, err error) {
	if i := slices.Index(args, "--"); i >= 0 {
		args, rest = args[:i], args[i+1:]
	}
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, nil, errHelp
			}
			return nil, nil, usagef("%v", err)
		}
		if fs.NArg() == 0 {
			return pos, rest, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

// out is where results go; say is where progress goes.
func (a *app) out() io.Writer { return a.env.Stdout }

func (a *app) say(format string, args ...any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	fmt.Fprintf(a.env.Stderr, format+"\n", args...)
}

// printJSON writes v as JSON on stdout.
func (a *app) printJSON(v any) error {
	enc := json.NewEncoder(a.env.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// event writes one JSON Lines event (a streaming command's --json).
func (a *app) event(name string, fields map[string]any) {
	m := map[string]any{"event": name}
	for k, v := range fields {
		m[k] = v
	}
	b, _ := json.Marshal(m)
	a.mu.Lock()
	defer a.mu.Unlock()
	fmt.Fprintf(a.env.Stdout, "%s\n", b)
}

// table writes rows under a header, aligned.
func (a *app) table(header []string, rows [][]string) {
	tw := tabwriter.NewWriter(a.env.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, strings.Join(header, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, strings.Join(r, "\t"))
	}
	tw.Flush()
}

func (a *app) version(args []string) error {
	fs := a.flags("version")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if a.json {
		return a.printJSON(map[string]string{"version": a.env.Version, "os": runtime.GOOS, "arch": runtime.GOARCH})
	}
	fmt.Fprintf(a.out(), "%s %s (%s/%s)\n", a.prog(), a.env.Version, runtime.GOOS, runtime.GOARCH)
	return nil
}

// orEmpty is a list as JSON shows it: [] for none, never null.
func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// or is s, else def when s is empty.
func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
