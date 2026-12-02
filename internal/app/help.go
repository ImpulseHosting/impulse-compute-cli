package app

import (
	"flag"
	"fmt"
	"sort"
	"strings"
	"text/tabwriter"
)

// helps is each command's and subcommand's arguments (after its flags) and
// each subcommand's one-line summary (a command's is its entry in
// commands): what its --help shows, and what the agent skill's CLI
// reference is made from (TestTheSkillsCLIReferenceIsCurrent).
var helps = map[string]struct{ args, summary string }{
	"login":   {},
	"logout":  {},
	"whoami":  {},
	"version": {},
	"mcp":     {},
	"audit":   {},
	"deploy":  {"[PATH]", ""},
	"logs":    {"SERVICE|RUN", ""},
	"tracing": {},

	"traces list": {"[WORKLOAD]", "List the environment's traces, newest first (the default: impulse-compute traces [WORKLOAD]); WORKLOAD is a service's name or ID, or a job run's ID"},
	"traces get":  {"TRACE_ID", "Show a trace's spans as a waterfall (--json for the spans, --otlp for OTLP JSON)"},

	"services list":            {"", "List the environment's services"},
	"services get":             {"SERVICE", "Show a service"},
	"services create":          {"NAME", "Create a service"},
	"services source":          {"SERVICE", "Set a service's source: a GitHub repository (--github) or its Impulse git remote (--push)"},
	"services delete":          {"SERVICE", "Delete a service, its deployments and its instances"},
	"services vulnerabilities": {"SERVICE", "List the known vulnerabilities in the packages a service runs (by default, those that raise its alert)"},

	"domains list":    {"", "List the environment's custom domains"},
	"domains add":     {"HOSTNAME", "Add a custom domain: prints the two records to make at its DNS"},
	"domains get":     {"DOMAIN", "Show a domain: its state, its records as last seen, its certificate"},
	"domains check":   {"DOMAIN", "Check a domain's records now (its automatic checks start again)"},
	"domains move":    {"DOMAIN", "Name another service for a domain, or none"},
	"domains remove":  {"DOMAIN", "Remove a domain"},
	"previews list":   {"SERVICE", "List a service's previews of its GitHub repository's open pull requests"},
	"previews remove": {"SERVICE PULL_REQUEST", "Remove a pull request's preview until its next push"},

	"alerts list":             {"", "List the environment's open alerts (--all: resolved ones too)"},
	"alerts events":           {"", "Read the alerts' feed from a cursor (--follow: as events arrive)"},
	"alerts webhook":          {"", "The webhooks the environment's alerts are sent to"},
	"alerts webhook list":     {"", "List the environment's alert webhooks"},
	"alerts webhook add":      {"URL", "Add a webhook: prints its signing secret, shown this once"},
	"alerts webhook remove":   {"WEBHOOK", "Remove a webhook"},
	"alerts webhook set-url":  {"WEBHOOK URL", "Change a webhook's URL: the old one serves until the new one is verified"},
	"alerts webhook pause":    {"WEBHOOK", "Pause a webhook: its deliveries wait, a day at most"},
	"alerts webhook resume":   {"WEBHOOK", "Resume a webhook: what waits is sent"},
	"alerts webhook verify":   {"WEBHOOK", "Send a webhook its challenge: echoed, it is active"},
	"alerts webhook rotate":   {"WEBHOOK", "Stage a new signing secret, shown this once"},
	"alerts webhook activate": {"WEBHOOK", "Make the staged secret the webhook's own"},
	"alerts webhook test":     {"WEBHOOK", "Send a webhook a signed test event"},

	"deployments list":     {"SERVICE", "List a service's deployments"},
	"deployments get":      {"SERVICE DEPLOYMENT", "Show a deployment"},
	"deployments rollback": {"SERVICE [DEPLOYMENT]", "Make an earlier deployment live again (by default, the one before the current)"},

	"operations get":  {"OPERATION", "Show an operation"},
	"operations wait": {"OPERATION", "Wait for an operation to end"},

	"env list":      {"", "List variables (the environment's, or a service's or job's with --scope)"},
	"env set":       {"NAME", "Set a variable; its value comes from stdin"},
	"env unset":     {"NAME", "Remove a variable"},
	"secrets list":  {"", "List secrets by name (never their values)"},
	"secrets set":   {"NAME", "Set a secret; its value comes from stdin and is never shown again"},
	"secrets unset": {"NAME", "Remove a secret"},

	"jobs list": {"", "List the environment's jobs"},
	"jobs run":  {"JOB", "Run a job once, now"},

	"sandbox create":  {"", "Create a sandbox"},
	"sandbox list":    {"", "List the environment's sandboxes"},
	"sandbox get":     {"SANDBOX", "Show a sandbox"},
	"sandbox exec":    {"SANDBOX [--] COMMAND [ARG...]", "Run a command in a sandbox, with its output, stdin and exit code"},
	"sandbox cp":      {"SRC DST", "Copy a file between this machine and a sandbox (name one side SANDBOX:/path)"},
	"sandbox ports":   {"SANDBOX", "List a sandbox's exposed ports and their preview URLs"},
	"sandbox expose":  {"SANDBOX PORT", "Expose a sandbox's port at a preview URL"},
	"sandbox destroy": {"SANDBOX", "Destroy a sandbox"},

	"git remote":     {"SERVICE", "Add the service's Impulse git remote to this repository"},
	"git credential": {"get|store|erase", "The credential helper git runs for the remote (not for people)"},

	"github link":          {"", "A single-use link to install the GitHub App and bind it to this environment"},
	"github installations": {"", "List the installations bound to this environment"},
	"github repos":         {"", "List the repositories this environment's services can be connected to"},
	"github unbind":        {"INSTALLATION", "Unbind an installation from this environment"},
}

// globalFlags are on every command's flag set.
var globalFlags = map[string]bool{"profile": true, "api": true, "json": true, "debug": true}

// usage prints a command's or subcommand's help: its summary, its
// arguments, and its flags, the global ones last (without their defaults,
// which the profile and the environment set).
func (a *app) usage(fs *flag.FlagSet) {
	name, h := fs.Name(), helps[fs.Name()]
	summary := h.summary
	if c, ok := commands[name]; ok {
		summary = c.summary
	}
	w := a.env.Stdout
	fmt.Fprintf(w, "impulse-compute %s: %s\n\nUsage: impulse-compute %s [flags]", name, summary, name)
	if h.args != "" {
		fmt.Fprintf(w, " %s", h.args)
	}
	fmt.Fprintln(w)
	var own, global strings.Builder
	fs.VisitAll(func(f *flag.Flag) {
		kind, text := flag.UnquoteUsage(f)
		line := "  --" + f.Name
		if kind != "" {
			line += " " + kind
		}
		line += "\n        " + text
		if globalFlags[f.Name] {
			global.WriteString(line + "\n")
			return
		}
		switch f.DefValue {
		case "", "false", "0":
		default:
			line += " (default " + f.DefValue + ")"
		}
		own.WriteString(line + "\n")
	})
	if own.Len() > 0 {
		fmt.Fprintf(w, "\nFlags:\n%s", own.String())
	}
	fmt.Fprintf(w, "\nGlobal flags:\n%s", global.String())
	a.helped = true
}

// subHelp prints a command's subcommands, each with its arguments and its
// summary.
func (a *app) subHelp(name string, subs map[string]func([]string) error) {
	w := a.env.Stdout
	summary := helps[name].summary // a subcommand's group (alerts webhook)
	if c, ok := commands[name]; ok {
		summary = c.summary
	}
	fmt.Fprintf(w, "impulse-compute %s: %s\n\nUsage: impulse-compute %s SUBCOMMAND [flags] ...\n\nSubcommands:\n", name, summary, name)
	names := make([]string, 0, len(subs))
	for k := range subs {
		names = append(names, k)
	}
	sort.Strings(names)
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, k := range names {
		h := helps[name+" "+k]
		fmt.Fprintf(tw, "  %s\t%s\n", strings.TrimSpace(k+" "+h.args), h.summary)
	}
	tw.Flush()
	fmt.Fprintf(w, "\nRun impulse-compute %s SUBCOMMAND --help for a subcommand's flags.\n", name)
	a.helped = true
}

// isHelp reports whether an argument asks for help.
func isHelp(arg string) bool {
	switch arg {
	case "-h", "-help", "--help", "help":
		return true
	}
	return false
}
