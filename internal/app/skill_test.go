package app

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// The agent skill (skills/impulse-compute): its references made from the
// CLI's own help and the MCP server's own tool list, so neither can drift
// from what this build does. go test ./internal/app -run Skill -update
// rewrites them.

var update = flag.Bool("update", false, "rewrite the agent skill's generated references")

const skillDir = "../../skills/impulse-compute"

// guidesDir is the customer guides', where the CLI sits in its own
// repository.
const guidesDir = "../../../docs/customer"

// helpOf runs the CLI in-process with --help after args, and answers what
// it printed.
func helpOf(t *testing.T, args ...string) string {
	t.Helper()
	r := cli(t, nil, "", append(slices.Clone(args), "--help")...)
	if r.code != 0 || r.stderr != "" {
		t.Fatalf("%s --help: exit %d, %s", strings.Join(args, " "), r.code, r.stderr)
	}
	return r.stdout
}

// subcommandsIn reads a command's subcommands from its help.
func subcommandsIn(help string) []string {
	_, list, ok := strings.Cut(help, "\nSubcommands:\n")
	if !ok {
		return nil
	}
	var subs []string
	for _, line := range strings.Split(list, "\n") {
		if strings.TrimSpace(line) == "" {
			break
		}
		subs = append(subs, strings.Fields(line)[0])
	}
	return subs
}

// commandTree is every command and subcommand, by its name ("services
// create"), with its help: the commands in order, each followed by its
// subcommands.
func commandTree(t *testing.T) ([]string, map[string]string) {
	t.Helper()
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	var order []string
	helpOut := map[string]string{}
	var walk func(path []string)
	walk = func(path []string) {
		name := strings.Join(path, " ")
		out := helpOf(t, path...)
		order, helpOut[name] = append(order, name), out
		for _, s := range subcommandsIn(out) {
			walk(append(slices.Clone(path), s))
		}
	}
	for _, n := range names {
		walk([]string{n})
	}
	return order, helpOut
}

// Every command and subcommand answers --help, as help COMMAND does: its
// summary, its usage, and (where it takes flags) each flag with what it
// does. Each one's arguments and summary are in helps, and helps holds no
// other.
func TestEveryCommandAnswersHelp(t *testing.T) {
	order, helpOut := commandTree(t)
	used := map[string]bool{}
	for _, name := range order {
		out := helpOut[name]
		head, _, _ := strings.Cut(out, "\n")
		if !strings.HasPrefix(head, "impulse-compute "+name+": ") || strings.TrimSpace(strings.TrimPrefix(head, "impulse-compute "+name+":")) == "" {
			t.Errorf("%s: its help begins %q", name, head)
		}
		if !strings.Contains(out, "\nUsage: impulse-compute "+name+" ") {
			t.Errorf("%s: no usage line in %q", name, out)
		}
		if subcommandsIn(out) == nil {
			if _, ok := helps[name]; !ok {
				t.Errorf("%s: no arguments in helps", name)
			}
			if !strings.Contains(out, "\nGlobal flags:\n  --api string") {
				t.Errorf("%s: no global flags in %q", name, out)
			}
		}
		used[name] = true
		if strings.Contains(name, " ") && helps[name].summary == "" {
			t.Errorf("%s: no summary in helps", name)
		}
		if via := cli(t, nil, "", append([]string{"help"}, strings.Fields(name)...)...); via.code != 0 || via.stdout != out {
			t.Errorf("help %s: exit %d, %q", name, via.code, via.stdout)
		}
	}
	for name := range helps {
		if !used[name] {
			t.Errorf("helps has %q, which no command is", name)
		}
	}
	// The top level points at each command's help, and help help is it.
	top := cli(t, nil, "", "--help")
	if top.code != 0 || !strings.Contains(top.stdout, "impulse-compute COMMAND --help") {
		t.Errorf("the top level's help: %d %q", top.code, top.stdout)
	}
	if hh := cli(t, nil, "", "help", "help"); hh.code != 0 || hh.stdout != top.stdout {
		t.Errorf("help help: %d %q", hh.code, hh.stdout)
	}
	// A command's flags after --help are still help, never a run.
	if got := cli(t, nil, "", "sandbox", "create", "--help", "--firewall", "open"); got.code != 0 || got.stdout != helpOut["sandbox create"] {
		t.Errorf("sandbox create --help --firewall open: %d %q", got.code, got.stdout)
	}
	// help takes names alone: a flag after them would take the --help it
	// adds as its value, and run the command.
	for _, args := range [][]string{{"help", "sandbox", "create", "--firewall"}, {"help", "logs", "--since"},
		{"help", "sandbox", "exec", "sbx_1", "ls"}, {"help", "-h"}} {
		if got := cli(t, nil, "", args...); got.code != 2 || !strings.Contains(got.stderr, "usage: impulse-compute help") {
			t.Errorf("%q: %d %q %q", args, got.code, got.stdout, got.stderr)
		}
	}
	if bad := cli(t, nil, "", "services", "nope"); bad.code == 0 || !strings.Contains(bad.stderr, `has no subcommand "nope"`) {
		t.Errorf("an unknown subcommand: %d %q", bad.code, bad.stderr)
	}
	// Each way of asking a command with subcommands for help answers the same.
	for _, word := range []string{"help", "-h", "-help", "--help"} {
		if got := cli(t, nil, "", "sandbox", word); got.code != 0 || got.stdout != helpOut["sandbox"] {
			t.Errorf("sandbox %s: exit %d, %q", word, got.code, got.stdout)
		}
	}
	// A command that answers help without printing any (none does today)
	// still says what it is, never nothing.
	commands["quiet-help"] = command{"A command whose help printed nothing", func(*app, []string) error { return errHelp }}
	defer delete(commands, "quiet-help")
	if got := cli(t, nil, "", "quiet-help", "--help"); got.code != 0 || got.stdout != "impulse-compute quiet-help: A command whose help printed nothing\n" {
		t.Errorf("a help with nothing printed: exit %d, %q", got.code, got.stdout)
	}
}

// golden compares a generated reference with the skill's file, or rewrites
// the file with -update.
func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join(skillDir, "references", name)
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (go test ./internal/app -run Skill -update writes it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s is not what this build prints: go test ./internal/app -run Skill -update rewrites it", path)
	}
}

// The skill's CLI reference is the CLI's own help, every command and
// subcommand, the global flags once.
func TestTheSkillsCLIReferenceIsCurrent(t *testing.T) {
	order, helpOut := commandTree(t)
	var b bytes.Buffer
	b.WriteString(`# impulse-compute: the commands

Made from the CLI's own help, which ` + "`impulse-compute COMMAND [SUBCOMMAND] --help`" + ` prints too; do not edit by hand.

Every command also takes the global flags:

- ` + "`--profile NAME`" + `: the login profile to use (else ` + "`COMPUTE_PROFILE`" + `, else the default one)
- ` + "`--api URL`" + `: the Compute API's URL (a profile remembers its own)
- ` + "`--project ID`" + `: the Platform project ID or slug (else ` + "`IMPULSE_PROJECT_ID`" + ` or active profile)
- ` + "`--json`" + `: answer in JSON (one object per result or event), for scripts and agents
- ` + "`--debug`" + `: show each API call (method, path, status, request ID)

A key comes from ` + "`COMPUTE_API_KEY`" + ` (with ` + "`COMPUTE_API_URL`" + `), else from the profile ` + "`impulse-compute login`" + ` saved.
`)
	for _, name := range order {
		out := helpOut[name]
		if i := strings.Index(out, "\nGlobal flags:\n"); i >= 0 {
			out = out[:i+1]
		}
		level := strings.Repeat("#", 2+strings.Count(name, " "))
		fmt.Fprintf(&b, "\n%s %s\n\n```text\n%s```\n", level, name, out)
	}
	golden(t, "cli.md", b.Bytes())
}

// The skill's MCP reference is the server's own tool list: each tool's
// description, what it may do, and its arguments.
func TestTheSkillsMCPReferenceIsCurrent(t *testing.T) {
	l, err := mcpSession(t, newFake(t), session{}).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	b.WriteString(`# impulse-compute mcp: the tools

Made from the MCP server's own tool list; do not edit by hand.

` + "`impulse-compute mcp`" + ` serves these over stdio, as the CLI's profile (or ` + "`COMPUTE_API_KEY`" + `), offering only the tools the key's permissions allow. ` + "`--read-only`" + ` offers only the tools that change nothing; ` + "`--tools a,b`" + ` offers only those named. Its sandbox tools act only on sandboxes it made.
`)
	for _, tl := range l.Tools {
		fmt.Fprintf(&b, "\n## %s\n\n%s\n", tl.Name, tl.Description)
		a := tl.Annotations
		switch {
		case a != nil && a.ReadOnlyHint:
			b.WriteString("\nChanges nothing.\n")
		case a != nil && a.DestructiveHint != nil && !*a.DestructiveHint:
			b.WriteString("\nChanges state; destroys nothing.\n")
		default:
			b.WriteString("\nMay replace or destroy state: confirm with the user first.\n")
		}
		raw, err := json.Marshal(tl.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema struct {
			Properties map[string]struct {
				Type        any    `json:"type"`
				Description string `json:"description"`
			} `json:"properties"`
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		if len(schema.Properties) == 0 {
			continue
		}
		b.WriteString("\nArguments:\n\n")
		args := make([]string, 0, len(schema.Properties))
		for n := range schema.Properties {
			args = append(args, n)
		}
		sort.Strings(args)
		for _, n := range args {
			p := schema.Properties[n]
			kind := fmt.Sprint(p.Type)
			if slices.Contains(schema.Required, n) {
				kind += ", required"
			}
			fmt.Fprintf(&b, "- `%s` (%s)", n, kind)
			if p.Description != "" {
				fmt.Fprintf(&b, ": %s", p.Description)
			}
			b.WriteString("\n")
		}
	}
	golden(t, "mcp.md", b.Bytes())
}

// The skill keeps the Agent Skills format (agentskills.io): its name is its
// directory's, of lowercase letters, digits and single hyphens, 64 at most;
// its description 1,024 characters at most; SKILL.md under 500 lines. Every
// relative link in it resolves to one of its files, and none of its files
// names an internal reference.
// skillFront answers SKILL.md's text, its front matter's top-level fields,
// and the fields of its metadata.
func skillFront(t *testing.T) (text string, fields, metadata map[string]string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	text = string(raw)
	front, _, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	if !strings.HasPrefix(text, "---\n") || !ok {
		t.Fatal("SKILL.md has no front matter")
	}
	fields, metadata = map[string]string{}, map[string]string{}
	in := ""
	for _, line := range strings.Split(front, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		v = strings.TrimSpace(v)
		if ok && v != "" && !plainYAML(v) {
			t.Errorf("SKILL.md's %s is not a value YAML reads as written: %q", k, v)
		}
		v = strings.Trim(v, `"`)
		switch {
		case !ok:
		case !strings.HasPrefix(line, " "):
			fields[k], in = v, k
		case in == "metadata":
			metadata[k] = v
		}
	}
	return text, fields, metadata
}

// plainYAML reports a front matter value that YAML reads as its own text:
// double-quoted with nothing to escape, or plain with no ": " or " #" in it
// and no indicator first (a block scalar, a flow collection, an anchor or
// tag): an agent whose parser read anything else would not load the skill,
// or would read another description.
func plainYAML(v string) bool {
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		return !strings.ContainsAny(v[1:len(v)-1], "\"\\")
	}
	return !strings.Contains(v, ": ") && !strings.Contains(v, " #") && !strings.HasSuffix(v, ":") &&
		!strings.ContainsAny(v[:1], ">|'\"[]{}&*!%@`,#-?")
}

func TestTheSkillsShape(t *testing.T) {
	text, fields, _ := skillFront(t)
	name, desc := fields["name"], fields["description"]
	if name != filepath.Base(skillDir) || !regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`).MatchString(name) || len(name) > 64 {
		t.Errorf("the skill's name %q", name)
	}
	if desc == "" || len(desc) > 1024 || strings.ContainsAny(desc, "<>") {
		t.Errorf("the skill's description is %d characters", len(desc))
	}
	if fields["license"] == "" {
		t.Error("the skill names no license")
	}
	if n := strings.Count(text, "\n"); n >= 500 {
		t.Errorf("SKILL.md is %d lines", n)
	}
	internal := regexp.MustCompile(`§|\bADR-?\d|\bC\d-\d\d|\bPhase \d|\bCD-\d{4}\b|\bD-\d\d\b|\bT-\d{2,3}\b|Store A|ImpulseOps|licensed lane`)
	link := regexp.MustCompile(`\]\(([^)#:]+)(#[^)]*)?\)`)
	err := filepath.WalkDir(skillDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if m := internal.Find(b); m != nil {
			t.Errorf("%s names an internal reference: %q", path, m)
		}
		for _, l := range link.FindAllStringSubmatch(string(b), -1) {
			target := filepath.Join(filepath.Dir(path), l[1])
			if rel, err := filepath.Rel(skillDir, target); err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
				t.Errorf("%s links to %s, outside the skill (an installed skill is its directory alone)", path, l[1])
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s links to %s, which is not there", path, l[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The CLI's repository is a Claude Code plugin and its marketplace: the
// plugin installs the skill and runs the CLI's MCP server with the profile
// the user's login saved, so no key is in any of its configuration. The
// plugin's version is the skill's (a release sets both), and nothing in it
// keeps it from a claude.ai install (a bin/ directory) or loads as context
// (a CLAUDE.md).
func TestThePluginInstallsTheSkillAndTheServer(t *testing.T) {
	root := filepath.Join(skillDir, "..", "..")
	read := func(name string, v any) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, ".claude-plugin", name))
		if err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		if err := dec.Decode(v); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	var plugin struct {
		Name       string                    `json:"name"`
		Version    string                    `json:"version"`
		License    string                    `json:"license"`
		MCPServers map[string]map[string]any `json:"mcpServers"`
		Skills     any                       `json:"skills"`
	}
	read("plugin.json", &plugin)
	_, fields, metadata := skillFront(t)
	if plugin.Name != fields["name"] || plugin.License != fields["license"] {
		t.Errorf("the plugin %q (%s), the skill %q (%s)", plugin.Name, plugin.License, fields["name"], fields["license"])
	}
	if plugin.Version == "" || plugin.Version != metadata["version"] {
		t.Errorf("the plugin's version %q, the skill's %q", plugin.Version, metadata["version"])
	}
	if plugin.Skills != nil {
		t.Errorf("the plugin names skills of its own (%v): skills/ is where they are", plugin.Skills)
	}
	want := map[string]map[string]any{"impulse-compute": {"command": "impulse-compute", "args": []any{"mcp"}}}
	if fmt.Sprint(plugin.MCPServers) != fmt.Sprint(want) {
		t.Errorf("the plugin's MCP servers: %v, want %v (the CLI's own, nothing more: no key, no environment)", plugin.MCPServers, want)
	}
	if _, ok := helps["mcp"]; !ok {
		t.Error("the plugin runs impulse-compute mcp, which the CLI does not have")
	}

	var market struct {
		Name  string `json:"name"`
		Owner struct {
			Name string `json:"name"`
		} `json:"owner"`
		Plugins []struct {
			Name   string `json:"name"`
			Source any    `json:"source"`
		} `json:"plugins"`
	}
	read("marketplace.json", &market)
	if market.Name == "" || market.Owner.Name == "" || len(market.Plugins) != 1 || market.Plugins[0].Name != plugin.Name ||
		market.Plugins[0].Source != "./" {
		t.Errorf("the marketplace: %+v", market)
	}

	for _, p := range []string{"bin", "CLAUDE.md", "SKILL.md", ".mcp.json", "hooks", "agents", "commands"} {
		if _, err := os.Stat(filepath.Join(root, p)); err == nil {
			t.Errorf("the plugin's root holds %s", p)
		}
	}
	skills, err := os.ReadDir(filepath.Join(root, "skills"))
	if err != nil || len(skills) != 1 || skills[0].Name() != fields["name"] {
		t.Errorf("skills/ holds %v (%v)", skills, err)
	}
}

// Every impulse-compute command line the skill's own pages give (in a code
// block or a code span) names a command the CLI has, a subcommand of it
// where it has them, and only flags that command takes: a page cannot
// teach a command that is gone or a flag it never had.
func TestTheSkillsCommandsAreTheCLIs(t *testing.T) {
	_, helpOut := commandTree(t)
	flagsOf := func(help string) map[string]bool {
		out := map[string]bool{}
		for _, line := range strings.Split(help, "\n") {
			if f, ok := strings.CutPrefix(strings.TrimSpace(line), "--"); ok {
				out[strings.Fields(f)[0]] = true
			}
		}
		return out
	}
	takesValue := func(help, flag string) bool {
		for _, line := range strings.Split(help, "\n") {
			if fs := strings.Fields(strings.TrimSpace(line)); len(fs) == 2 && fs[0] == "--"+flag {
				return true
			}
		}
		return false
	}
	checked := 0
	// The customer guides (the docs site's pages) are held to the CLI too,
	// where this module sits in its repository; the CLI's public copy has
	// the skill alone.
	dirs := []string{skillDir}
	if _, err := os.Stat(guidesDir); err == nil {
		dirs = append(dirs, guidesDir)
	}
	walk := func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") || filepath.Base(path) == "cli.md" ||
			filepath.Base(path) == "mcp.md" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, use := range regexp.MustCompile(`impulse-compute ([^\x60\n|#;&]*)`).FindAllStringSubmatch(string(b), -1) {
			words := strings.Fields(use[1])
			// Global flags first, as --name VALUE or --name=VALUE.
			for len(words) > 0 && strings.HasPrefix(words[0], "-") && words[0] != "--" {
				g, _, inline := strings.Cut(strings.TrimLeft(words[0], "-"), "=")
				if isHelp(words[0]) && len(words) == 1 {
					words = nil // the top level's own help
					break
				}
				if !globalFlags[g] {
					t.Errorf("%s: %q: %s is no global flag", path, use[0], words[0])
					words = nil
					break
				}
				words = words[1:]
				if (g == "profile" || g == "api" || g == "project") && !inline {
					words = words[min(1, len(words)):]
				}
			}
			if len(words) == 0 || !regexp.MustCompile(`^[a-z]+$`).MatchString(words[0]) {
				continue // prose about the CLI, or a placeholder (COMMAND), not a command line
			}
			name := words[0]
			if name == "help" {
				// help COMMAND [SUBCOMMAND]: names the CLI has.
				words = words[1:]
				if len(words) > 0 && regexp.MustCompile(`^[a-z]+$`).MatchString(words[0]) {
					if _, ok := commands[words[0]]; !ok {
						t.Errorf("%s: %q names no command", path, use[0])
					} else if subs := subcommandsIn(helpOut[words[0]]); subs != nil && len(words) > 1 &&
						regexp.MustCompile(`^[a-z]+$`).MatchString(words[1]) && !slices.Contains(subs, words[1]) {
						t.Errorf("%s: %q names no subcommand of %s", path, use[0], words[0])
					}
				}
				checked++
				continue
			}
			if _, ok := commands[name]; !ok {
				t.Errorf("%s: %q names no command", path, use[0])
				continue
			}
			words = words[1:]
			named := true
			for subs := subcommandsIn(helpOut[name]); subs != nil; subs = subcommandsIn(helpOut[name]) {
				if len(words) == 0 || !slices.Contains(subs, words[0]) {
					t.Errorf("%s: %q names no subcommand of %s", path, use[0], name)
					named = false
					break
				}
				name, words = name+" "+words[0], words[1:]
			}
			if !named {
				continue
			}
			own := flagsOf(helpOut[name])
			for i := 0; i < len(words); i++ {
				w := words[i]
				if w == "--" {
					break
				}
				if !strings.HasPrefix(w, "-") || w == "-" {
					continue
				}
				f, _, inline := strings.Cut(strings.TrimLeft(w, "-"), "=")
				if isHelp(w) {
					continue
				}
				if !own[f] && !globalFlags[f] {
					t.Errorf("%s: %q: %s takes no %s", path, use[0], name, w)
				}
				if !inline && takesValue(helpOut[name], f) {
					i++
				}
			}
			checked++
		}
		return nil
	}
	for _, dir := range dirs {
		if err := filepath.WalkDir(dir, walk); err != nil {
			t.Fatal(err)
		}
	}
	if checked == 0 {
		t.Fatal("the skill's pages give no command line")
	}
}

// A sandbox the CLI makes takes the firewall policy it is given (it reaches
// no network without one), and none it is not.
func TestASandboxsFirewallPolicy(t *testing.T) {
	f := newFake(t)
	f.json("POST /sandboxes", 201, map[string]any{"id": "sbx_1", "name": "sbx_1", "template": "node", "state": "running", "user": "user", "expires_at": "t",
		"created_at": "t"})
	env := map[string]string{"COMPUTE_API_KEY": goodKey, "COMPUTE_API_URL": f.URL}
	for i, c := range []struct {
		args []string
		want any
	}{{nil, nil}, {[]string{"--firewall", "open"}, "open"}, {[]string{"--firewall", "pkgs"}, "pkgs"}} {
		if r := cli(t, env, "", append([]string{"sandbox", "create", "--template", "node"}, c.args...)...); r.code != 0 {
			t.Fatalf("%v: %d %s", c.args, r.code, r.stderr)
		}
		var body map[string]any
		if err := json.Unmarshal(f.called("POST /sandboxes")[i].body, &body); err != nil {
			t.Fatal(err)
		}
		if got, ok := body["firewall_policy"]; ok != (c.want != nil) || got != c.want {
			t.Errorf("%v: asked %v", c.args, body)
		}
	}
}
