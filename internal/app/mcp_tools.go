package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Bounds on what a tool answers (C6-03 §3).
const (
	mcpOutputKeep   = 64 << 10 // a command's stdout and stderr: the last 64 KiB of each
	mcpFileMax      = 1 << 20  // a file read: 1 MiB
	mcpListMax      = 1000     // a directory's entries
	mcpLogLinesMax  = 500
	mcpLogPages     = 50
	mcpExecTimeout  = 60   // seconds, by default
	mcpExecMax      = 3600 // seconds
	mcpWaitDefault  = 300  // seconds a deploy or a run is waited for, by default
	mcpWaitMax      = 900
	mcpBuildLogTail = 40
)

// The files a deploy from an agent packs, and a dry run lists (variables, so
// a test can lower them).
var (
	mcpPackFilesMax  = 20000
	mcpDryRunListMax = 1000
)

// The label the server puts on the sandboxes it makes: its sandbox tools act
// on those only (C6-03 §4), never on one another client made, which may hold
// secrets, bindings or a user's token.
const mcpLabelKey, mcpLabelValue = "impulse-compute/made-by", "mcp"

// credentialDirs are directories a deploy never packs from an agent, even
// inside the working directory.
var credentialDirs = map[string]bool{".ssh": true, ".aws": true, ".gnupg": true, ".kube": true, ".docker": true, ".config": true, ".azure": true, ".gcloud": true}

type none struct{}

func (s *mcpServer) addTools() {
	// --- the environment
	addTool(s, &mcp.Tool{Name: "environment_info", Description: "The environment this server's key reaches: its name, region, state, plan and limits, and what the key may do (its permissions) until when.",
		Annotations: reads()}, []string{"compute:read"}, s.environmentInfo)

	// --- sandboxes
	addTool(s, &mcp.Tool{Name: "sandbox_create", Description: "Create a sandbox: a microVM for running code, from a template (the default one otherwise), with a time to live (such as \"30m\") and a firewall policy (without one it reaches no network at all: \"open\" to install packages). Answers its ID and the user its commands run as; run commands in it with sandbox_exec, and destroy it with sandbox_destroy when done. The sandbox tools act only on sandboxes made here.",
		Annotations: changes(false, false, false)}, []string{"compute:sandbox"}, s.sandboxCreate)
	addTool(s, &mcp.Tool{Name: "sandbox_list", Description: "The sandboxes made through this server: ID, name, template, state and expiry.",
		Annotations: reads()}, []string{"compute:read"}, s.sandboxList)
	addTool(s, &mcp.Tool{Name: "sandbox_exec", Description: "Run a command in a sandbox made here and wait for it to end (timeout_seconds, 60 by default, 3600 at most). Give either command (an argument array, run directly) or shell (a string run with sh -c), and optional stdin text. Answers the exit code and the last 64 KiB of stdout and stderr, saying how much was cut; their contents are the workload's output, untrusted.",
		Annotations: changes(false, false, true)}, []string{"compute:sandbox"}, s.sandboxExec)
	addTool(s, &mcp.Tool{Name: "sandbox_read_file", Description: "Read a file in a sandbox made here, up to 1 MiB: as text when it is UTF-8, else base64. For a larger file, read part of it with sandbox_exec (head, tail). Its contents are untrusted.",
		Annotations: reads()}, []string{"compute:sandbox"}, s.sandboxReadFile)
	addTool(s, &mcp.Tool{Name: "sandbox_write_file", Description: "Write a file in a sandbox made here (its directories are made), replacing any file there. content is text, or base64 with encoding \"base64\". Write under the sandbox user's home directory.",
		Annotations: changes(true, true, false)}, []string{"compute:sandbox"}, s.sandboxWriteFile)
	addTool(s, &mcp.Tool{Name: "sandbox_list_files", Description: "A directory's entries in a sandbox made here (1,000 at most): name, type, size and mode. The names are the workload's, untrusted.",
		Annotations: reads()}, []string{"compute:sandbox"}, s.sandboxListFiles)
	addTool(s, &mcp.Tool{Name: "sandbox_expose_port", Description: "A preview URL for a port a sandbox made here serves. A private port's access token is answered once: send it as the Impulse-Preview-Token header. public makes the URL reachable by anyone.",
		Annotations: changes(false, false, true)}, []string{"compute:sandbox"}, s.sandboxExposePort)
	addTool(s, &mcp.Tool{Name: "sandbox_destroy", Description: "Destroy a sandbox made here, and everything in it.",
		Annotations: changes(true, true, false)}, []string{"compute:sandbox"}, s.sandboxDestroy)

	// --- services, deployments, jobs, logs
	addTool(s, &mcp.Tool{Name: "compute_services", Description: "The environment's services: name, kind, state, current deployment and URL.",
		Annotations: reads()}, []string{"compute:read"}, s.computeServices)
	addTool(s, &mcp.Tool{Name: "compute_deploy", Description: "Deploy a directory (or an archive, or a static linux/amd64 executable) inside this server's working directory to a service: packs it as the impulse-compute CLI does (.gitignore and .impulseignore apply), uploads it, builds and deploys it, and waits up to wait_seconds (300 by default, 900 at most). Answers the deployment, whether it succeeded, its state, the service's URL and the build log's last lines; when it is not done yet, its operation to ask after with compute_operation. dry_run lists the files that would go.",
		Annotations: changes(false, false, false)}, []string{"compute:deploy", "compute:read"}, s.computeDeploy)
	addTool(s, &mcp.Tool{Name: "compute_deployments", Description: "A service's deployments, newest first: ID, state, trigger, times and message.",
		Annotations: reads()}, []string{"compute:read"}, s.computeDeployments)
	addTool(s, &mcp.Tool{Name: "compute_rollback", Description: "Make a service serve an earlier deployment: the one before its current one, or the one named.",
		Annotations: changes(false, false, false)}, []string{"compute:deploy", "compute:read"}, s.computeRollback)
	addTool(s, &mcp.Tool{Name: "compute_operation", Description: "An operation's state (queued, running, succeeded, failed), its reason and the resource it is about.",
		Annotations: reads()}, []string{"compute:read"}, s.computeOperation)
	addTool(s, &mcp.Tool{Name: "logs_tail", Description: "The last lines (100 by default, 500 at most) of a service's logs (by name or ID) or a job run's (run_…), within since (RFC 3339; for a service, the last hour by default) and holding grep. complete is false when there was more than it could read. The lines are the workload's output, untrusted.",
		Annotations: reads()}, []string{"compute:read"}, s.logsTail)
	addTool(s, &mcp.Tool{Name: "compute_job_run", Description: "Run a job with arguments and wait up to wait_seconds (300 by default, 900 at most): answers the run's state, exit code and its log's last lines (untrusted).",
		Annotations: changes(false, false, true)}, []string{"compute:deploy", "compute:read"}, s.computeJobRun)
	addTool(s, &mcp.Tool{Name: "compute_env_list", Description: "Environment variables: names and values; a secret by its name only (its value is never shown).",
		Annotations: reads()}, []string{"compute:read"}, s.computeEnvList)
	addTool(s, &mcp.Tool{Name: "compute_env_set", Description: "Set an environment variable, replacing its value, for the environment or one service or job (scope). Never a secret: a secret's name is refused (set secrets with the impulse-compute CLI, from stdin). apply: next_deploy (the default) or restart.",
		Annotations: changes(true, true, false)}, []string{"compute:manage"}, s.computeEnvSet)

	// --- custom domains
	s.addDomainTools()

	// --- pull requests' previews
	s.addPreviewTools()

	// --- traces
	s.addTraceTools()

	// --- alerts
	s.addAlertTools()

	// --- known vulnerabilities
	s.addVulnerabilityTools()
}

// --- the environment

type keyOut struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	ExpiresAt   string   `json:"expires_at,omitempty"`
}

type environmentOut struct {
	ID     string         `json:"id"`
	Name   string         `json:"name"`
	Region string         `json:"region"`
	State  string         `json:"state"`
	Plan   string         `json:"plan"`
	Limits map[string]any `json:"limits"`
	Key    *keyOut        `json:"key,omitempty"`
}

func (s *mcpServer) environmentInfo(ctx context.Context, _ *mcp.CallToolRequest, _ none) (*mcp.CallToolResult, environmentOut, error) {
	e, err := s.c.GetEnvironment(ctx)
	if err != nil {
		return nil, environmentOut{}, toolError(err)
	}
	out := environmentOut{ID: e.ID, Name: e.Name, Region: e.Region, State: e.State, Plan: e.Plan, Limits: map[string]any{}}
	b, _ := json.Marshal(e.Limits)
	json.Unmarshal(b, &out.Limits)
	if e.Key != nil {
		out.Key = &keyOut{ID: e.Key.ID, Name: e.Key.Name, Permissions: e.Key.Permissions, ExpiresAt: str(e.Key.ExpiresAt)}
	}
	return nil, out, nil
}

// --- sandboxes

type sandboxOut struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Template       string `json:"template"`
	State          string `json:"state"`
	User           string `json:"user,omitempty"`
	ExpiresAt      string `json:"expires_at"`
	FirewallPolicy string `json:"firewall_policy,omitempty"`
}

func sandboxOf(sb *compute.Sandbox) sandboxOut {
	return sandboxOut{ID: sb.ID, Name: sb.Name, Template: sb.Template, State: sb.State, User: str(sb.User), ExpiresAt: str(sb.ExpiresAt),
		FirewallPolicy: str(sb.FirewallPolicy)}
}

// own refuses a sandbox this server did not make, or one holding bindings
// or a user's token: its commands could read credentials the agent was never
// given.
func (s *mcpServer) own(ctx context.Context, id string) error {
	sb, err := s.c.GetSandbox(ctx, id)
	if err != nil {
		return toolError(err)
	}
	if sb.Labels[mcpLabelKey] != mcpLabelValue {
		return fmt.Errorf("%s was not made through this server: its tools act only on sandboxes they made (use the impulse-compute CLI for others)", id)
	}
	if len(sb.Bindings) > 0 || sb.ActAs != nil {
		return fmt.Errorf("%s holds credentials (a binding or a user's token): use the impulse-compute CLI for it", id)
	}
	return nil
}

type sandboxCreateIn struct {
	Template       string            `json:"template,omitempty" jsonschema:"the template to start from (the default one otherwise)"`
	TTL            string            `json:"ttl,omitempty" jsonschema:"how long it lives, such as 30m (the plan's default otherwise)"`
	Name           string            `json:"name,omitempty" jsonschema:"a name for it"`
	Labels         map[string]string `json:"labels,omitempty" jsonschema:"labels to find it by"`
	FirewallPolicy string            `json:"firewall_policy,omitempty" jsonschema:"its firewall policy: open, none, allowlist or one of the environment's; without one it reaches no network at all (installing packages needs one)"`
}

func (s *mcpServer) sandboxCreate(ctx context.Context, _ *mcp.CallToolRequest, in sandboxCreateIn) (*mcp.CallToolResult, sandboxOut, error) {
	labels := map[string]string{}
	for k, v := range in.Labels {
		labels[k] = v
	}
	labels[mcpLabelKey] = mcpLabelValue
	body := compute.SandboxCreate{Labels: labels}
	if in.Template != "" {
		body.Template = &in.Template
	}
	if in.TTL != "" {
		body.TTL = &in.TTL
	}
	if in.Name != "" {
		body.Name = &in.Name
	}
	if in.FirewallPolicy != "" {
		body.FirewallPolicy = &in.FirewallPolicy
	}
	sb, err := s.c.CreateSandbox(ctx, body)
	if err != nil {
		return nil, sandboxOut{}, toolError(err)
	}
	return nil, sandboxOf(sb), nil
}

type sandboxListOut struct {
	Sandboxes []sandboxOut `json:"sandboxes"`
}

func (s *mcpServer) sandboxList(ctx context.Context, _ *mcp.CallToolRequest, _ none) (*mcp.CallToolResult, sandboxListOut, error) {
	page, err := s.c.ListSandboxes(ctx, &compute.ListSandboxesParams{Label: compute.Ptr(mcpLabelKey + "=" + mcpLabelValue)})
	if err != nil {
		return nil, sandboxListOut{}, toolError(err)
	}
	out := sandboxListOut{Sandboxes: []sandboxOut{}}
	for i := range page.Items {
		out.Sandboxes = append(out.Sandboxes, sandboxOf(&page.Items[i]))
	}
	return nil, out, nil
}

type sandboxExecIn struct {
	Sandbox        string            `json:"sandbox" jsonschema:"the sandbox's ID"`
	Command        []string          `json:"command,omitempty" jsonschema:"the command and its arguments, run directly"`
	Shell          string            `json:"shell,omitempty" jsonschema:"a command line, run with sh -c (instead of command)"`
	Cwd            string            `json:"cwd,omitempty" jsonschema:"the working directory"`
	Env            map[string]string `json:"env,omitempty" jsonschema:"environment variables for the command"`
	Stdin          string            `json:"stdin,omitempty" jsonschema:"text for the command's standard input"`
	TimeoutSeconds int               `json:"timeout_seconds,omitempty" jsonschema:"how long it may run: 60 by default, 3600 at most"`
}

type sandboxExecOut struct {
	State             string `json:"state"`
	ExitCode          *int64 `json:"exit_code,omitempty"`
	Signal            string `json:"signal,omitempty"`
	UntrustedStdout   string `json:"untrusted_stdout"`
	UntrustedStderr   string `json:"untrusted_stderr"`
	StdoutCutBytes    int    `json:"stdout_cut_bytes,omitempty"`
	StderrCutBytes    int    `json:"stderr_cut_bytes,omitempty"`
	Truncated         bool   `json:"truncated,omitempty"`
	StdinWrittenBytes int    `json:"stdin_written_bytes,omitempty"`
}

// keepEnd keeps the last n bytes of s (at a UTF-8 boundary), and says how
// many were cut.
func keepEnd(s string, n int) (string, int) {
	if len(s) <= n {
		return s, 0
	}
	cut := len(s) - n
	for cut < len(s) && !utf8.RuneStart(s[cut]) {
		cut++
	}
	return s[cut:], cut
}

// tailBuffer keeps the end of a stream and counts all of it.
type tailBuffer struct {
	keep  int
	buf   []byte
	total int
}

func (t *tailBuffer) Write(p []byte) {
	t.total += len(p)
	t.buf = append(t.buf, p...)
	if len(t.buf) > 2*t.keep {
		t.buf = append([]byte(nil), t.buf[len(t.buf)-t.keep:]...)
	}
}

// end is the kept end (at a UTF-8 boundary), and how much of the stream was
// cut before it.
func (t *tailBuffer) end() (string, int) {
	s, _ := keepEnd(string(t.buf), t.keep)
	return s, t.total - len(s)
}

func (s *mcpServer) sandboxExec(ctx context.Context, _ *mcp.CallToolRequest, in sandboxExecIn) (*mcp.CallToolResult, sandboxExecOut, error) {
	var cmd []string
	switch {
	case len(in.Command) > 0 && in.Shell != "":
		return nil, sandboxExecOut{}, errors.New("give command or shell, not both")
	case len(in.Command) > 0:
		cmd = in.Command
	case in.Shell != "":
		cmd = []string{"sh", "-c", in.Shell}
	default:
		return nil, sandboxExecOut{}, errors.New("give command (an argument array) or shell (a command line)")
	}
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, sandboxExecOut{}, err
	}
	timeout := in.TimeoutSeconds
	if timeout <= 0 {
		timeout = mcpExecTimeout
	}
	timeout = min(timeout, mcpExecMax)
	body := compute.ExecCreate{Command: cmd, Env: in.Env, TimeoutSeconds: compute.Ptr(int64(timeout))}
	if in.Cwd != "" {
		body.Cwd = &in.Cwd
	}
	if in.Stdin != "" {
		return s.execWithStdin(ctx, in.Sandbox, body, in.Stdin, timeout)
	}
	body.Wait = compute.Ptr(true)
	ex, err := s.c.StartExec(ctx, in.Sandbox, body, compute.WithCallTimeout(time.Duration(timeout+60)*time.Second))
	if err != nil {
		return nil, sandboxExecOut{}, toolError(err)
	}
	out := sandboxExecOut{State: ex.State, ExitCode: ex.ExitCode, Signal: str(ex.Signal), Truncated: ex.Truncated != nil && *ex.Truncated}
	out.UntrustedStdout, out.StdoutCutBytes = keepEnd(str(ex.Stdout), mcpOutputKeep)
	out.UntrustedStderr, out.StderrCutBytes = keepEnd(str(ex.Stderr), mcpOutputKeep)
	return nil, out, nil
}

// execWithStdin starts a command that reads stdin, feeds stdin while it
// reads the command's output stream (a command may stop reading, or end,
// before its input is all written: that is no failure), and answers how it
// ended.
func (s *mcpServer) execWithStdin(ctx context.Context, sbx string, body compute.ExecCreate, stdin string, timeout int) (*mcp.CallToolResult, sandboxExecOut, error) {
	body.Stdin, body.Wait = compute.Ptr(true), compute.Ptr(false)
	ex, err := s.c.StartExec(ctx, sbx, body)
	if err != nil {
		return nil, sandboxExecOut{}, toolError(err)
	}
	wctx, cancel := context.WithTimeout(ctx, time.Duration(timeout+60)*time.Second)
	defer cancel()
	var written int
	var feed sync.WaitGroup
	feed.Add(1)
	go func() {
		defer feed.Done()
		data := []byte(stdin)
		for len(data) > 0 {
			chunk := data[:min(len(data), 256<<10)]
			res, err := s.c.WriteExecInput(wctx, sbx, ex.ID, compute.ExecInput{Data: compute.Ptr(base64.StdEncoding.EncodeToString(chunk))})
			if err != nil {
				return // the command ended, or stopped reading: its output says how it went
			}
			if res.Accepted <= 0 {
				if pause(wctx, 100*time.Millisecond) != nil {
					return
				}
				continue
			}
			written += min(int(res.Accepted), len(chunk))
			data = data[min(int(res.Accepted), len(data)):]
		}
		s.c.WriteExecInput(wctx, sbx, ex.ID, compute.ExecInput{Close: compute.Ptr(true)})
	}()
	stdout, stderr := &tailBuffer{keep: mcpOutputKeep}, &tailBuffer{keep: mcpOutputKeep}
	gap := false
	lastID := ""
	finish := func() { cancel(); feed.Wait() }
	for {
		p := &compute.StreamExecOutputParams{}
		if lastID != "" {
			p.LastEventID = &lastID
		}
		resp, err := s.c.StreamExecOutput(wctx, sbx, ex.ID, p)
		if err != nil {
			finish()
			if ctx.Err() != nil {
				return nil, sandboxExecOut{}, ctx.Err()
			}
			if wctx.Err() != nil {
				return nil, sandboxExecOut{}, errors.New("the command did not end in time")
			}
			return nil, sandboxExecOut{}, toolError(err)
		}
		er := compute.NewEventReader(resp.Body)
		for {
			ev, err := er.Next()
			if err != nil {
				break
			}
			switch ev.Name {
			case "stdout", "stderr", "tty":
				b, err := base64.StdEncoding.DecodeString(string(ev.Data))
				if err != nil {
					continue
				}
				if ev.Name == "stderr" {
					stderr.Write(b)
				} else {
					stdout.Write(b)
				}
			case "gap":
				gap = true
			case "exit":
				resp.Body.Close()
				finish()
				var end compute.ExecSession
				if err := json.Unmarshal(ev.Data, &end); err != nil {
					return nil, sandboxExecOut{}, err
				}
				out := sandboxExecOut{State: end.State, ExitCode: end.ExitCode, Signal: str(end.Signal), Truncated: gap, StdinWrittenBytes: written}
				out.UntrustedStdout, out.StdoutCutBytes = stdout.end()
				out.UntrustedStderr, out.StderrCutBytes = stderr.end()
				return nil, out, nil
			case "error":
				resp.Body.Close()
				finish()
				return nil, sandboxExecOut{}, fmt.Errorf("the command's output: %s", ev.Data)
			}
		}
		resp.Body.Close()
		if er.LastID != "" {
			lastID = er.LastID
		}
		if wctx.Err() != nil || pause(wctx, time.Second) != nil {
			finish()
			if ctx.Err() != nil {
				return nil, sandboxExecOut{}, ctx.Err()
			}
			return nil, sandboxExecOut{}, errors.New("the command did not end in time")
		}
	}
}

type sandboxPathIn struct {
	Sandbox string `json:"sandbox" jsonschema:"the sandbox's ID"`
	Path    string `json:"path" jsonschema:"an absolute path in the sandbox"`
}

type sandboxFileOut struct {
	Path             string `json:"path"`
	SizeBytes        int    `json:"size_bytes"`
	Encoding         string `json:"encoding"`
	UntrustedContent string `json:"untrusted_content"`
}

func (s *mcpServer) sandboxReadFile(ctx context.Context, _ *mcp.CallToolRequest, in sandboxPathIn) (*mcp.CallToolResult, sandboxFileOut, error) {
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, sandboxFileOut{}, err
	}
	resp, err := s.c.ReadFile(ctx, in.Sandbox, &compute.ReadFileParams{Path: &in.Path})
	if err != nil {
		return nil, sandboxFileOut{}, toolError(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, mcpFileMax+1))
	if err != nil {
		return nil, sandboxFileOut{}, err
	}
	if len(b) > mcpFileMax {
		return nil, sandboxFileOut{}, fmt.Errorf("%s is larger than 1 MiB: read part of it with sandbox_exec (head -c, tail -c, split)", in.Path)
	}
	out := sandboxFileOut{Path: in.Path, SizeBytes: len(b), Encoding: "utf-8", UntrustedContent: string(b)}
	if !utf8.Valid(b) {
		out.Encoding, out.UntrustedContent = "base64", base64.StdEncoding.EncodeToString(b)
	}
	return nil, out, nil
}

type sandboxWriteIn struct {
	Sandbox  string `json:"sandbox" jsonschema:"the sandbox's ID"`
	Path     string `json:"path" jsonschema:"an absolute path in the sandbox"`
	Content  string `json:"content" jsonschema:"the file's content"`
	Encoding string `json:"encoding,omitempty" jsonschema:"utf-8 (the default) or base64"`
}

type sandboxWriteOut struct {
	Path      string `json:"path"`
	SizeBytes int    `json:"size_bytes"`
}

func (s *mcpServer) sandboxWriteFile(ctx context.Context, _ *mcp.CallToolRequest, in sandboxWriteIn) (*mcp.CallToolResult, sandboxWriteOut, error) {
	data := []byte(in.Content)
	switch in.Encoding {
	case "", "utf-8":
	case "base64":
		b, err := base64.StdEncoding.DecodeString(in.Content)
		if err != nil {
			return nil, sandboxWriteOut{}, fmt.Errorf("content is not base64: %v", err)
		}
		data = b
	default:
		return nil, sandboxWriteOut{}, fmt.Errorf("encoding is utf-8 or base64, not %q", in.Encoding)
	}
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, sandboxWriteOut{}, err
	}
	if err := s.c.WriteFile(ctx, in.Sandbox, &compute.WriteFileParams{Path: &in.Path}, bytes.NewReader(data)); err != nil {
		return nil, sandboxWriteOut{}, toolError(err)
	}
	return nil, sandboxWriteOut{Path: in.Path, SizeBytes: len(data)}, nil
}

type fileEntryOut struct {
	UntrustedName string `json:"untrusted_name"`
	Type          string `json:"type"`
	SizeBytes     int64  `json:"size_bytes"`
	Mode          string `json:"mode"`
}

type sandboxListFilesOut struct {
	Path     string         `json:"path"`
	Entries  []fileEntryOut `json:"entries"`
	Unlisted int64          `json:"unlisted,omitempty"`
	Partial  bool           `json:"partial,omitempty"`
}

func (s *mcpServer) sandboxListFiles(ctx context.Context, _ *mcp.CallToolRequest, in sandboxPathIn) (*mcp.CallToolResult, sandboxListFilesOut, error) {
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, sandboxListFilesOut{}, err
	}
	l, err := s.c.ListFiles(ctx, in.Sandbox, &compute.ListFilesParams{Path: &in.Path})
	if err != nil {
		return nil, sandboxListFilesOut{}, toolError(err)
	}
	out := sandboxListFilesOut{Path: l.Path, Entries: []fileEntryOut{}, Unlisted: l.Unlisted, Partial: l.Partial}
	for i, e := range l.Entries {
		if i == mcpListMax {
			out.Unlisted += int64(len(l.Entries) - mcpListMax)
			out.Partial = true
			break
		}
		out.Entries = append(out.Entries, fileEntryOut{UntrustedName: e.Name, Type: e.Type, SizeBytes: e.SizeBytes, Mode: fmt.Sprintf("%04o", e.Mode)})
	}
	return nil, out, nil
}

type sandboxExposeIn struct {
	Sandbox string `json:"sandbox" jsonschema:"the sandbox's ID"`
	Port    int64  `json:"port" jsonschema:"the port the sandbox serves on"`
	Public  bool   `json:"public,omitempty" jsonschema:"reachable by anyone with the URL (no token)"`
}

type sandboxExposeOut struct {
	URL            string `json:"url"`
	Public         bool   `json:"public"`
	AccessToken    string `json:"access_token,omitempty"`
	TokenExpiresAt string `json:"token_expires_at,omitempty"`
}

func (s *mcpServer) sandboxExposePort(ctx context.Context, _ *mcp.CallToolRequest, in sandboxExposeIn) (*mcp.CallToolResult, sandboxExposeOut, error) {
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, sandboxExposeOut{}, err
	}
	p, err := s.c.ExposePort(ctx, in.Sandbox, compute.ExposePortRequest{Port: in.Port, Public: compute.Ptr(in.Public)})
	var e *compute.Error
	if errors.As(err, &e) && e.Code == "secret_already_issued" && e.Attempts > 1 {
		p, err = s.c.RotatePortToken(ctx, in.Sandbox, in.Port, &compute.RotatePortTokenRequest{})
	}
	if err != nil {
		return nil, sandboxExposeOut{}, toolError(err)
	}
	return nil, sandboxExposeOut{URL: p.URL, Public: p.Public, AccessToken: str(p.AccessToken), TokenExpiresAt: str(p.TokenExpiresAt)}, nil
}

type sandboxIn struct {
	Sandbox string `json:"sandbox" jsonschema:"the sandbox's ID"`
}

type destroyedOut struct {
	Destroyed string `json:"destroyed"`
}

func (s *mcpServer) sandboxDestroy(ctx context.Context, _ *mcp.CallToolRequest, in sandboxIn) (*mcp.CallToolResult, destroyedOut, error) {
	if err := s.own(ctx, in.Sandbox); err != nil {
		return nil, destroyedOut{}, err
	}
	if err := s.c.DestroySandbox(ctx, in.Sandbox); err != nil {
		return nil, destroyedOut{}, toolError(err)
	}
	return nil, destroyedOut{Destroyed: in.Sandbox}, nil
}

// --- services and deployments

type serviceOut struct {
	Name              string `json:"name"`
	Kind              string `json:"kind"`
	State             string `json:"state"`
	CurrentDeployment string `json:"current_deployment,omitempty"`
	URL               string `json:"url,omitempty"`
}

type servicesOut struct {
	Services []serviceOut `json:"services"`
}

func (s *mcpServer) computeServices(ctx context.Context, _ *mcp.CallToolRequest, _ none) (*mcp.CallToolResult, servicesOut, error) {
	out := servicesOut{Services: []serviceOut{}}
	var cursor *string
	for pages := 0; pages < 20; pages++ {
		page, err := s.c.ListServices(ctx, &compute.ListServicesParams{Cursor: cursor})
		if err != nil {
			return nil, servicesOut{}, toolError(err)
		}
		for _, sv := range page.Items {
			out.Services = append(out.Services, serviceOut{Name: sv.Name, Kind: sv.Kind, State: sv.State, CurrentDeployment: str(sv.CurrentDeployment), URL: str(sv.URL)})
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return nil, out, nil
}

type deployIn struct {
	Service     string `json:"service,omitempty" jsonschema:"the service to deploy to (not needed for a dry run)"`
	Path        string `json:"path,omitempty" jsonschema:"a directory, archive or static linux/amd64 executable inside the server's working directory (the working directory itself otherwise)"`
	Create      bool   `json:"create,omitempty" jsonschema:"create the service (http) when it does not exist"`
	Builder     string `json:"builder,omitempty" jsonschema:"auto (the default), node, deno, dockerfile or binary"`
	Dockerfile  string `json:"dockerfile,omitempty" jsonschema:"the Dockerfile's path in the source"`
	Root        string `json:"root,omitempty" jsonschema:"the source's root within the upload"`
	Message     string `json:"message,omitempty" jsonschema:"a note kept with the deployment"`
	WaitSeconds int    `json:"wait_seconds,omitempty" jsonschema:"how long to wait for it to serve: 300 by default, 900 at most"`
	DryRun      bool   `json:"dry_run,omitempty" jsonschema:"only list the files that would go"`
}

type deployOut struct {
	Files                 []string `json:"files,omitempty"`
	FileCount             int      `json:"file_count,omitempty"`
	SizeBytes             int64    `json:"size_bytes,omitempty"`
	SHA256                string   `json:"sha256,omitempty"`
	Deployment            string   `json:"deployment,omitempty"`
	Operation             string   `json:"operation,omitempty"`
	OperationState        string   `json:"operation_state,omitempty"`
	State                 string   `json:"state,omitempty"`
	Done                  bool     `json:"done"`
	Succeeded             *bool    `json:"succeeded,omitempty"` // only once it is done: a dry run, or a deploy still going, has none
	URL                   string   `json:"url,omitempty"`
	ReasonCode            string   `json:"reason_code,omitempty"`
	UntrustedReason       string   `json:"untrusted_reason,omitempty"`
	UntrustedBuildLogTail []string `json:"untrusted_build_log_tail,omitempty"`
	Warnings              []string `json:"warnings,omitempty"`
}

func waitFor(sec int) time.Duration {
	if sec <= 0 {
		sec = mcpWaitDefault
	}
	return time.Duration(min(sec, mcpWaitMax)) * time.Second
}

// within reports whether path is dir or under it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// deployPath is what a deploy may pack: a path inside the server's working
// directory, never the home directory or one above it, never a credentials
// directory (C6-03 §4, T-148). An agent's path is resolved against the
// working directory, symlinks followed.
func (s *mcpServer) deployPath(p string) (string, error) {
	if s.cwd == "" {
		return "", errors.New("the server has no working directory to deploy from")
	}
	if s.cwd == string(filepath.Separator) || (s.home != "" && within(s.home, s.cwd)) {
		return "", fmt.Errorf("the server runs in %s, the home directory or above it: start it in a project's directory to deploy", s.cwd)
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(s.cwd, p)
	}
	real, err := filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	if !within(real, s.cwd) {
		return "", fmt.Errorf("%s is outside the server's working directory (%s): a deploy packs only what is inside it", p, s.cwd)
	}
	rel, _ := filepath.Rel(s.cwd, real)
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		if credentialDirs[part] {
			return "", fmt.Errorf("%s is in a credentials directory (%s): it is never deployed", p, part)
		}
	}
	return real, nil
}

func (s *mcpServer) computeDeploy(ctx context.Context, _ *mcp.CallToolRequest, in deployIn) (*mcp.CallToolResult, deployOut, error) {
	path, err := s.deployPath(or(in.Path, "."))
	if err != nil {
		return nil, deployOut{}, err
	}
	opts := packOptions{home: s.home, skipDirs: credentialDirs}
	if dir, err := s.a.configDir(); err == nil {
		opts.exclude = append(opts.exclude, dir)
	}
	pk, err := pack(ctx, path, opts)
	if err != nil {
		return nil, deployOut{}, err
	}
	defer pk.close()
	if len(pk.files) > mcpPackFilesMax {
		return nil, deployOut{}, fmt.Errorf("%d files: more than a deploy from an agent takes (%d); add an .impulseignore, or deploy with the CLI", len(pk.files), mcpPackFilesMax)
	}
	var out deployOut
	for _, l := range pk.outside {
		out.Warnings = append(out.Warnings, l+" is a symlink that leads outside "+in.Path)
	}
	for _, sm := range pk.submodules {
		out.Warnings = append(out.Warnings, "the submodule "+sm+" is left out")
	}
	if in.DryRun {
		out.Files, out.FileCount, out.SizeBytes, out.SHA256, out.Done = pk.files, len(pk.files), pk.size, pk.sha256, true
		if len(out.Files) > mcpDryRunListMax {
			out.Files = out.Files[:mcpDryRunListMax]
			out.Warnings = append(out.Warnings, fmt.Sprintf("the first %d files of %d are listed", mcpDryRunListMax, len(pk.files)))
		}
		return nil, out, nil
	}
	if in.Service == "" {
		return nil, deployOut{}, errors.New("service names the service to deploy to")
	}
	if err := s.checkPinnedComputeService("deploy", in.Service); err != nil {
		return nil, deployOut{}, err
	}
	if _, err := s.c.GetService(ctx, in.Service); err != nil {
		var e *compute.Error
		if !errors.As(err, &e) || e.Status != 404 {
			return nil, deployOut{}, toolError(err)
		}
		if !in.Create {
			return nil, deployOut{}, fmt.Errorf("no service %q: deploy with create: true to make it", in.Service)
		}
		if _, err := s.c.CreateService(ctx, compute.ServiceCreate{Name: in.Service}); err != nil {
			return nil, deployOut{}, toolError(err)
		}
	}
	up, err := s.c.Upload(ctx, pk.file, pk.size, pk.sha256, pk.contentType)
	if err != nil {
		return nil, deployOut{}, toolError(err)
	}
	src := compute.Source{Upload: compute.Ptr(up.ID)}
	if in.Builder != "" {
		src.Builder = &in.Builder
	}
	if in.Dockerfile != "" {
		src.DockerfilePath = &in.Dockerfile
	}
	if in.Root != "" {
		src.Root = &in.Root
	}
	body := compute.DeploymentCreate{Source: src, Trigger: compute.Ptr("cli")}
	if in.Message != "" {
		body.Message = &in.Message
	}
	op, err := s.c.CreateDeployment(ctx, in.Service, body)
	if err != nil {
		return nil, deployOut{}, toolError(err)
	}
	out.Deployment, out.Operation = str(op.ResourceID), op.ID
	wctx, cancel := context.WithTimeout(ctx, waitFor(in.WaitSeconds))
	defer cancel()
	got, werr := s.c.WaitOperation(wctx, op.ID, nil)
	switch {
	case werr == nil:
	case ctx.Err() != nil:
		return nil, deployOut{}, ctx.Err()
	case wctx.Err() == nil:
		return nil, deployOut{}, toolError(werr) // not the wait's time: an error
	}
	d, err := s.c.GetDeployment(ctx, in.Service, out.Deployment)
	if err != nil {
		return nil, deployOut{}, toolError(err)
	}
	out.State, out.UntrustedReason = d.State, str(d.Reason)
	if werr != nil {
		// Not done within the wait: it goes on.
		return nil, out, nil
	}
	out.Done, out.OperationState = true, got.State
	out.ReasonCode = or(str(d.ReasonCode), str(got.ReasonCode))
	out.Succeeded = ptr(got.State == "succeeded" && d.State == "active")
	if d.Build != nil {
		out.UntrustedBuildLogTail = s.buildLogTail(ctx, *d.Build)
	}
	if *out.Succeeded {
		if sv, err := s.c.GetService(ctx, in.Service); err == nil {
			out.URL = str(sv.URL)
		}
	}
	return nil, out, nil
}

// buildLogTail is a build's last lines: its log read forward to its end.
func (s *mcpServer) buildLogTail(ctx context.Context, build string) []string {
	p := &compute.StreamBuildLogsParams{Limit: compute.Ptr(int64(1000))}
	var keep []string
	for pages := 0; pages < mcpLogPages; pages++ {
		resp, err := s.c.StreamBuildLogs(ctx, build, p)
		if err != nil {
			break
		}
		var page struct {
			Items      []logLine `json:"items"`
			NextCursor *string   `json:"next_cursor"`
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&page)
		resp.Body.Close()
		if err != nil {
			break
		}
		for _, l := range page.Items {
			keep = append(keep, l.Line)
		}
		if len(keep) > mcpBuildLogTail {
			keep = keep[len(keep)-mcpBuildLogTail:]
		}
		if page.NextCursor == nil || *page.NextCursor == "" || (p.Cursor != nil && *page.NextCursor == *p.Cursor) {
			break
		}
		p.Cursor = page.NextCursor
	}
	return keep
}

type serviceIn struct {
	Service string `json:"service" jsonschema:"the service's name or ID"`
}

type deploymentOut struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Trigger     string `json:"trigger,omitempty"`
	CreatedAt   string `json:"created_at"`
	ActivatedAt string `json:"activated_at,omitempty"`
	Message     string `json:"message,omitempty"`
	ReasonCode  string `json:"reason_code,omitempty"`
}

type deploymentsOut struct {
	Deployments []deploymentOut `json:"deployments"`
}

func (s *mcpServer) computeDeployments(ctx context.Context, _ *mcp.CallToolRequest, in serviceIn) (*mcp.CallToolResult, deploymentsOut, error) {
	page, err := s.c.ListDeployments(ctx, in.Service, &compute.ListDeploymentsParams{Limit: compute.Ptr(int64(20))})
	if err != nil {
		return nil, deploymentsOut{}, toolError(err)
	}
	out := deploymentsOut{Deployments: []deploymentOut{}}
	for _, d := range page.Items {
		out.Deployments = append(out.Deployments, deploymentOut{ID: d.ID, State: d.State, Trigger: str(d.Trigger), CreatedAt: d.CreatedAt,
			ActivatedAt: str(d.ActivatedAt), Message: str(d.Message), ReasonCode: str(d.ReasonCode)})
	}
	return nil, out, nil
}

type rollbackIn struct {
	Service    string `json:"service" jsonschema:"the service's name or ID"`
	Deployment string `json:"deployment,omitempty" jsonschema:"the deployment to serve (the one before the current one otherwise)"`
}

type operationOut struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	State      string `json:"state"`
	Terminal   bool   `json:"terminal"`
	ReasonCode string `json:"reason_code,omitempty"`
	ResourceID string `json:"resource_id,omitempty"`
}

func operationOf(op *compute.Operation) operationOut {
	return operationOut{ID: op.ID, Kind: op.Kind, State: op.State, Terminal: op.Terminal, ReasonCode: str(op.ReasonCode), ResourceID: str(op.ResourceID)}
}

func (s *mcpServer) computeRollback(ctx context.Context, _ *mcp.CallToolRequest, in rollbackIn) (*mcp.CallToolResult, operationOut, error) {
	if err := s.checkPinnedComputeService("rollback", in.Service); err != nil {
		return nil, operationOut{}, err
	}
	to := in.Deployment
	if to == "" {
		var err error
		if to, err = s.a.previousOf(ctx, s.c, in.Service); err != nil {
			return nil, operationOut{}, toolError(err)
		}
	}
	op, err := s.c.ActivateDeployment(ctx, in.Service, to)
	if err != nil {
		return nil, operationOut{}, toolError(err)
	}
	wctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if got, err := s.c.WaitOperation(wctx, op.ID, nil); err == nil {
		op = got
	}
	return nil, operationOf(op), nil
}

type operationIn struct {
	Operation string `json:"operation" jsonschema:"the operation's ID (op_…)"`
}

func (s *mcpServer) computeOperation(ctx context.Context, _ *mcp.CallToolRequest, in operationIn) (*mcp.CallToolResult, operationOut, error) {
	op, err := s.c.GetOperation(ctx, in.Operation)
	if err != nil {
		return nil, operationOut{}, toolError(err)
	}
	return nil, operationOf(op), nil
}

// --- logs and jobs

type logsTailIn struct {
	Workload string `json:"workload" jsonschema:"a service's name or ID, or a job run's ID (run_…)"`
	Lines    int    `json:"lines,omitempty" jsonschema:"how many of the last lines: 100 by default, 500 at most"`
	Since    string `json:"since,omitempty" jsonschema:"only lines at or after this time (RFC 3339; for a service, the last hour otherwise)"`
	Grep     string `json:"grep,omitempty" jsonschema:"only lines holding this text"`
}

type logLineOut struct {
	TS       string `json:"ts"`
	Stream   string `json:"stream"`
	Instance string `json:"instance,omitempty"`
	Line     string `json:"untrusted_line"`
}

type logsTailOut struct {
	Lines    []logLineOut `json:"lines"`
	Complete bool         `json:"complete"`
}

func (s *mcpServer) logsTail(ctx context.Context, _ *mcp.CallToolRequest, in logsTailIn) (*mcp.CallToolResult, logsTailOut, error) {
	n := in.Lines
	if n <= 0 {
		n = 100
	}
	n = min(n, mcpLogLinesMax)
	lines, complete, err := s.tail(ctx, in.Workload, n, in.Since, in.Grep)
	if err != nil {
		return nil, logsTailOut{}, toolError(err)
	}
	out := logsTailOut{Lines: []logLineOut{}, Complete: complete}
	for _, l := range lines {
		out.Lines = append(out.Lines, logLineOut{TS: l.TS, Stream: l.Stream, Instance: l.Instance, Line: l.Line})
	}
	return nil, out, nil
}

// tail is tailLogs with the server's client.
func (s *mcpServer) tail(ctx context.Context, workload string, n int, since, grep string) ([]logLine, bool, error) {
	return tailLogs(ctx, s.c, workload, n, since, grep)
}

// tailLogs pages a workload's logs forward to their end, keeping the last n
// lines (the API reads forward; a tail is its end). A page that matched
// nothing still moves the cursor on; the read ends where the cursor stops.
// complete is false when the pages ran out first. A service's read starts
// an hour back unless since says; a run's starts at its start, so a run
// whose instance is gone still answers the end it kept.
func tailLogs(ctx context.Context, c *compute.Client, workload string, n int, since, grep string) ([]logLine, bool, error) {
	if since == "" && !strings.HasPrefix(workload, "run_") {
		since = time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	}
	p := &compute.StreamLogsParams{Workload: &workload, Limit: compute.Ptr(int64(1000))}
	if since != "" {
		p.Since = &since
	}
	if grep != "" {
		p.Q = &grep
	}
	var keep []logLine
	for pages := 0; pages < mcpLogPages; pages++ {
		resp, err := c.StreamLogs(ctx, p)
		if err != nil {
			return nil, false, err
		}
		var page struct {
			Items      []logLine `json:"items"`
			NextCursor *string   `json:"next_cursor"`
		}
		err = json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return nil, false, fmt.Errorf("the logs: %w", err)
		}
		keep = append(keep, page.Items...)
		if len(keep) > n {
			keep = keep[len(keep)-n:]
		}
		if page.NextCursor == nil || *page.NextCursor == "" || (p.Cursor != nil && *page.NextCursor == *p.Cursor) {
			return keep, true, nil
		}
		p.Cursor, p.Since = page.NextCursor, nil
	}
	return keep, false, nil
}

type jobRunIn struct {
	Job         string   `json:"job" jsonschema:"the job's name"`
	Args        []string `json:"args,omitempty" jsonschema:"arguments for the run"`
	WaitSeconds int      `json:"wait_seconds,omitempty" jsonschema:"how long to wait for it to end: 300 by default, 900 at most"`
}

type jobRunOut struct {
	Run              string   `json:"run"`
	Operation        string   `json:"operation"`
	State            string   `json:"state,omitempty"`
	Done             bool     `json:"done"`
	ExitCode         *int64   `json:"exit_code,omitempty"`
	ReasonCode       string   `json:"reason_code,omitempty"`
	UntrustedLogTail []string `json:"untrusted_log_tail,omitempty"`
}

func (s *mcpServer) computeJobRun(ctx context.Context, _ *mcp.CallToolRequest, in jobRunIn) (*mcp.CallToolResult, jobRunOut, error) {
	if err := s.checkPinnedComputeService("job", in.Job); err != nil {
		return nil, jobRunOut{}, err
	}
	body := &compute.JobRunStart{}
	if len(in.Args) > 0 {
		body.Args = in.Args
	}
	op, err := s.c.StartJobRun(ctx, in.Job, body)
	if err != nil {
		return nil, jobRunOut{}, toolError(err)
	}
	out := jobRunOut{Run: str(op.ResourceID), Operation: op.ID}
	wctx, cancel := context.WithTimeout(ctx, waitFor(in.WaitSeconds))
	defer cancel()
	_, werr := s.c.WaitOperation(wctx, op.ID, nil)
	switch {
	case werr == nil:
	case ctx.Err() != nil:
		return nil, jobRunOut{}, ctx.Err()
	case wctx.Err() == nil:
		return nil, jobRunOut{}, toolError(werr)
	}
	if r, err := s.c.GetJobRun(ctx, in.Job, out.Run); err == nil {
		out.State, out.ExitCode, out.ReasonCode = r.State, r.ExitCode, str(r.ReasonCode)
	}
	out.Done = werr == nil
	if lines, _, err := s.tail(ctx, out.Run, mcpBuildLogTail, "", ""); err == nil {
		for _, l := range lines {
			out.UntrustedLogTail = append(out.UntrustedLogTail, l.Line)
		}
	}
	return nil, out, nil
}

// --- env vars

type envListIn struct {
	Scope string `json:"scope,omitempty" jsonschema:"a service's or a job's name (the environment's otherwise)"`
}

type envVarOut struct {
	Name   string `json:"name"`
	Scope  string `json:"scope"`
	Secret bool   `json:"secret"`
	Value  string `json:"value,omitempty"`
}

type envListOut struct {
	Vars []envVarOut `json:"vars"`
}

func (s *mcpServer) computeEnvList(ctx context.Context, _ *mcp.CallToolRequest, in envListIn) (*mcp.CallToolResult, envListOut, error) {
	p := &compute.ListEnvVarsParams{}
	if in.Scope != "" {
		p.Scope = &in.Scope
	}
	l, err := s.c.ListEnvVars(ctx, p)
	if err != nil {
		return nil, envListOut{}, toolError(err)
	}
	out := envListOut{Vars: []envVarOut{}}
	for _, v := range l.Items {
		o := envVarOut{Name: v.Name, Scope: v.Scope, Secret: v.Secret}
		if !v.Secret {
			o.Value = str(v.Value)
		}
		out.Vars = append(out.Vars, o)
	}
	return nil, out, nil
}

type envSetIn struct {
	Name       string `json:"name" jsonschema:"the variable's name (A-Z, 0-9, _)"`
	Value      string `json:"value" jsonschema:"its value (never a secret's)"`
	Scope      string `json:"scope,omitempty" jsonschema:"a service's or a job's name (the environment's otherwise)"`
	Apply      string `json:"apply,omitempty" jsonschema:"next_deploy (the default) or restart"`
	AllowEmpty bool   `json:"allow_empty,omitempty" jsonschema:"set an empty value"`
}

type envSetOut struct {
	Name  string `json:"name"`
	Scope string `json:"scope"`
}

func (s *mcpServer) computeEnvSet(ctx context.Context, _ *mcp.CallToolRequest, in envSetIn) (*mcp.CallToolResult, envSetOut, error) {
	if err := s.checkPinnedComputeService("env", in.Scope); err != nil {
		return nil, envSetOut{}, err
	}
	if in.Value == "" && !in.AllowEmpty {
		return nil, envSetOut{}, errors.New("value is empty: give allow_empty to set an empty value")
	}
	p := &compute.ListEnvVarsParams{}
	if in.Scope != "" {
		p.Scope = &in.Scope
	}
	// A secret's name is refused: setting it would replace the secret with
	// a value an agent chose.
	l, err := s.c.ListEnvVars(ctx, p)
	if err != nil {
		return nil, envSetOut{}, toolError(err)
	}
	scope := or(in.Scope, "environment")
	for _, v := range l.Items {
		if v.Name == in.Name && v.Secret && v.Scope == scope {
			return nil, envSetOut{}, fmt.Errorf("%s is a secret: secrets are set with the impulse-compute CLI, never here", in.Name)
		}
	}
	body := compute.SetEnvVarRequest{Value: in.Value, Secret: compute.Ptr(false)}
	if in.Apply != "" {
		body.Apply = &in.Apply
	}
	sp := &compute.SetEnvVarParams{}
	if in.Scope != "" {
		sp.Scope = &in.Scope
	}
	v, err := s.c.SetEnvVar(ctx, in.Name, sp, body)
	if err != nil {
		return nil, envSetOut{}, toolError(err)
	}
	return nil, envSetOut{Name: v.Name, Scope: v.Scope}, nil
}

// workingDir is the server's working directory and the home directory, both
// with symlinks resolved, for confining a deploy.
func workingDir(getenv func(string) string) (cwd, home string) {
	if d, err := os.Getwd(); err == nil {
		if r, err := filepath.EvalSymlinks(d); err == nil {
			cwd = r
		}
	}
	h := getenv("HOME")
	if h == "" {
		h, _ = os.UserHomeDir()
	}
	if h != "" {
		if r, err := filepath.EvalSymlinks(h); err == nil {
			home = r
		} else {
			home = filepath.Clean(h)
		}
	}
	return cwd, home
}
