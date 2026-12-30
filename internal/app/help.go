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
	"init":    {"[DIR]", ""},
	"login":   {},
	"logout":  {},
	"whoami":  {},
	"version": {},
	"mcp":     {},
	"audit":   {},
	"deploy":  {"[PATH]", ""},
	"dev":     {"[-- COMMAND [ARG...]]", ""},
	"run":     {"-- COMMAND [ARG...]", ""},
	"logs":    {"SERVICE|RUN", ""},
	"tracing": {},
	"status":  {},
	"promote": {"[FROM TO]", ""},
	"action":  {"SERVICE ACTION", ""},

	"projects list": {"", "List Platform projects accessible to the configured key"},
	"projects get":  {"[PROJECT]", "Show a Platform project and its service count"},
	"projects use":  {"PROJECT", "Set the active Platform project in the current profile"},

	"environments list":   {"", "List the project's deployment environment slots"},
	"environments get":    {"SLOT", "Show an environment slot's configuration and status"},
	"environments create": {"SLOT", "Create a new deployment environment slot"},
	"environments delete": {"SLOT", "Delete a non-production environment slot (--yes required)"},

	"postgres health":        {"", "Check Postgres service health"},
	"postgres backups":       {"", "List Postgres backups"},
	"postgres backup":        {"", "Trigger an on-demand Postgres backup"},
	"postgres branches":      {"", "List Postgres database branches"},
	"postgres branch-create": {"NAME", "Create a Postgres database branch"},
	"postgres branch-delete": {"NAME", "Delete a Postgres database branch"},
	"postgres allowlist":     {"", "List, add (--add) or remove (--remove) Postgres IP allowlist entries"},
	"postgres extensions":    {"", "List, enable (--enable) or disable (--disable) Postgres extensions"},
	"postgres queries":       {"", "Inspect running queries, query stats (--stats), or cancel/terminate a PID"},
	"postgres logs":          {"", "Fetch recent Postgres log lines"},
	"postgres shell":         {"[-- PSQL_ARGS...]", "Open an interactive psql shell using DATABASE_URL (CloudShell dbproxy)"},
	"postgres action":        {"ACTION", "Invoke a Postgres service action by name"},

	"objects health":        {"", "Check Objects service health"},
	"objects buckets":       {"", "List Objects buckets"},
	"objects bucket-create": {"BUCKET", "Create an Objects bucket"},
	"objects bucket-delete": {"BUCKET", "Delete an Objects bucket"},
	"objects ls":               {"BUCKET", "List objects in a bucket (optional --prefix, --limit, --continuation-token)"},
	"objects presign-upload":   {"BUCKET OBJECT_KEY", "Prepare a presigned upload URL for an object"},
	"objects presign-download": {"BUCKET OBJECT_KEY", "Prepare a presigned download URL for an object"},
	"objects keys":          {"", "List Objects access keys"},
	"objects sts-rules":     {"", "List Objects Web-Identity STS policy rules"},
	"objects usage":         {"", "Show Objects storage usage history"},
	"objects action":        {"ACTION", "Invoke an Objects service action by name"},

	"auth health":      {"", "Check Auth service health"},
	"auth users":       {"", "List Auth users (optional --search, --page, --per-page)"},
	"auth user-create": {"EMAIL", "Create an Auth user (optional --password-stdin)"},
	"auth user-ban":    {"USER_ID", "Ban an Auth user"},
	"auth user-unban":  {"USER_ID", "Unban an Auth user"},
	"auth sessions":    {"", "List active Auth sessions"},
	"auth roles":       {"", "Show managed Auth role configuration"},
	"auth usage":       {"", "Show Auth service usage"},
	"auth action":      {"ACTION", "Invoke an Auth service action by name"},

	"search health":       {"", "Check Search service health"},
	"search indexes":      {"", "List Search indexes"},
	"search index-create": {"NAME", "Create a Search index"},
	"search index-delete": {"NAME", "Delete a Search index"},
	"search query":        {"INDEX QUERY", "Query a Search index"},
	"search tasks":        {"", "List Search tasks or inspect one (--id)"},
	"search snapshots":    {"", "List Search snapshots or create one (--create)"},
	"search action":       {"ACTION", "Invoke a Search service action by name"},

	"vault health":     {"", "Check Secrets service health"},
	"vault namespaces": {"", "List Secrets namespaces"},
	"vault ls":         {"", "List secret metadata paths (never prints values)"},
	"vault set":        {"PATH KEY", "Store a secret value from stdin"},
	"vault get":        {"PATH KEY", "Reveal a secret value (requires secret:reveal scope)"},
	"vault rm":         {"PATH KEY", "Delete a secret at PATH KEY"},
	"vault exports":    {"", "List secret export sinks, list exports (--list), or create an export (--create)"},
	"vault action":     {"ACTION", "Invoke a Secrets service action by name"},

	"cache health":    {"", "Check Cache (Valkey) service health"},
	"cache config":    {"", "Show Cache configuration"},
	"cache metrics":   {"", "Show Cache runtime metrics"},
	"cache allowlist": {"", "List, add (--add) or remove (--remove) Cache IP allowlist entries"},
	"cache flush":     {"", "Flush all keys from the Cache (--yes required)"},
	"cache snapshots": {"", "List, create (--create) or restore (--restore) Cache snapshots"},
	"cache cli":       {"[-- CLI_ARGS...]", "Open an interactive valkey-cli/redis-cli session via VALKEY_URL"},
	"cache action":    {"ACTION", "Invoke a Cache service action by name"},

	"realtime health":           {"", "Check Realtime service health"},
	"realtime usage":            {"", "Show Realtime service usage"},
	"realtime namespaces":       {"", "List Realtime namespaces"},
	"realtime namespace-create": {"NAME", "Create a Realtime namespace"},
	"realtime channels":         {"", "List active Realtime channels"},
	"realtime presence":         {"CHANNEL", "Show channel presence"},
	"realtime publish":          {"CHANNEL", "Publish a JSON payload to a Realtime channel"},
	"realtime mint-token":       {"", "Mint a short-lived test Realtime client token"},
	"realtime action":           {"ACTION", "Invoke a Realtime service action by name"},

	"messages health":              {"", "Check Messaging service health"},
	"messages usage":               {"", "Show Messaging service usage and plan limits"},
	"messages topics":              {"", "List Messaging topics"},
	"messages topic-create":        {"NAME", "Create a Messaging topic"},
	"messages topic-delete":        {"TOPIC_ID", "Delete a Messaging topic"},
	"messages subscriptions":       {"TOPIC_ID", "List webhook subscriptions for a Messaging topic"},
	"messages subscription-create": {"TOPIC_ID NAME ENDPOINT_URL", "Create a webhook subscription on a Messaging topic"},
	"messages subscription-delete": {"SUBSCRIPTION_ID", "Delete a Messaging subscription"},
	"messages publish":             {"TOPIC_ID", "Publish a JSON (--data) or text (--text) message to a Messaging topic"},
	"messages deliveries":          {"", "List Messaging webhook deliveries"},
	"messages dlq":                 {"", "List dead-lettered Messaging deliveries"},
	"messages redrive":             {"SUBSCRIPTION_ID", "Redrive dead-lettered deliveries for a Messaging subscription"},
	"messages keys":                {"", "List, create (--create) or revoke (--revoke) Messaging HTTPS keys"},
	"messages action":              {"ACTION", "Invoke a Messaging service action by name"},

	"cdc list":   {"", "List PostgreSQL logical-replication CDC streams in the active project"},
	"cdc create": {"", "Create a PostgreSQL logical-replication CDC stream to Realtime or Search"},
	"cdc delete": {"STREAM_ID", "Delete a PostgreSQL logical-replication CDC stream"},

	"mail usage":        {"", "Show Mail sending usage"},
	"mail domains":      {"", "List Mail sending domains"},
	"mail domain-add":   {"DOMAIN", "Add a Mail sending domain"},
	"mail suppressions": {"", "List, add (--add) or remove (--remove) Mail suppressions"},
	"mail queue":        {"", "Show Mail deferred queue summary (or --list for messages)"},
	"mail send":         {"", "Send a transactional email via the Mail service facade"},
	"mail action":       {"ACTION", "Invoke a Mail service action by name"},

	"dns zones":   {"", "List Org-scoped Platform DNS zones"},
	"dns records": {"ZONE", "List DNS records in a zone (by ID or domain name)"},
	"dns set":     {"ZONE TYPE HOST VALUE", "Create or update a DNS record in a zone"},
	"dns rm":      {"ZONE RECORD_ID", "Delete a DNS record from a zone"},

	"bindings list": {"", "List the environment's service bindings"},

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

	"slots list":    {"SERVICE", "List production and staging slots, active canary split, and ImpulseID protection state"},
	"slots promote": {"SERVICE", "Promote the staging slot's built image to production (all-at-once, canary split, or swap)"},
	"slots protect": {"SERVICE", "Toggle ImpulseID authentication on a service's staging slot and/or PR previews"},
	"slots clear":   {"SERVICE", "Clear the service's staging slot and retire its staging instances"},
	"slots canary":  {"SERVICE", "Start, adjust (1..99%), promote (100%), or abort (0%) a manual canary split"},

	"metrics": {"SERVICE", "Inspect per-service request volume, error rate, P50/P95/P99 latency, and cold starts"},

	"issues list":    {"SERVICE", "List auto-grouped 5xx, upstream, and crash issues for a service"},
	"issues resolve": {"SERVICE ISSUE", "Mark a grouped service issue as resolved"},
	"issues reopen":  {"SERVICE ISSUE", "Reopen a resolved or ignored service issue"},
	"issues ignore":  {"SERVICE ISSUE", "Ignore a grouped service issue"},

	"schedules list":    {"SERVICE", "List cron schedules configured on a function service"},
	"schedules trigger": {"SERVICE SCHEDULE", "Trigger a function service cron schedule immediately"},
}

// globalFlags are on every command's flag set.
var globalFlags = map[string]bool{"profile": true, "api": true, "project": true, "json": true, "debug": true}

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
	prog := a.prog()
	fmt.Fprintf(w, "%s %s: %s\n\nUsage: %s %s [flags]", prog, name, summary, prog, name)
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
	prog := a.prog()
	summary := helps[name].summary // a subcommand's group (alerts webhook)
	if c, ok := commands[name]; ok {
		summary = c.summary
	}
	fmt.Fprintf(w, "%s %s: %s\n\nUsage: %s %s SUBCOMMAND [flags] ...\n\nSubcommands:\n", prog, name, summary, prog, name)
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
	fmt.Fprintf(w, "\nRun %s %s SUBCOMMAND --help for a subcommand's flags.\n", prog, name)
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
