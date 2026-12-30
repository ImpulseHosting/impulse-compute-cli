package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// multi is a flag given any number of times.
type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// pairs reads K=V flags into a map.
func pairs(vs []string, what string) (map[string]string, error) {
	if len(vs) == 0 {
		return nil, nil
	}
	out := map[string]string{}
	for _, v := range vs {
		k, val, ok := strings.Cut(v, "=")
		if !ok || k == "" {
			return nil, usagef("%s takes NAME=VALUE, not %q", what, v)
		}
		out[k] = val
	}
	return out, nil
}

func (a *app) envVars(args []string) error { return a.vars("env", false, args) }
func (a *app) secrets(args []string) error { return a.vars("secrets", true, args) }

// vars is env and secrets: list, set (the value from stdin) and unset.
func (a *app) vars(name string, secret bool, args []string) error {
	return a.sub(name, args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags(name + " list")
			scope := fs.String("scope", "", "a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			p := &compute.ListEnvVarsParams{}
			if *scope != "" {
				p.Scope = scope
			}
			list, err := c.ListEnvVars(a.ctx, p)
			if err != nil {
				return err
			}
			var items []compute.EnvVar
			for _, v := range list.Items {
				if v.Secret == secret {
					items = append(items, v)
				}
			}
			if a.json {
				return a.printJSON(map[string]any{"items": orEmpty(items)})
			}
			var rows [][]string
			for _, v := range items {
				val := str(v.Value)
				if v.Secret {
					val = "(secret)"
				}
				row := []string{v.Name, v.Scope, val, str(v.UpdatedAt)}
				if secret { // whether pull requests' previews get it
					row = append(row, map[bool]string{true: "yes", false: "no"}[v.Previews != nil && *v.Previews])
				}
				rows = append(rows, row)
			}
			head := []string{"NAME", "SCOPE", "VALUE", "UPDATED"}
			if secret {
				head = append(head, "PREVIEWS")
			}
			a.table(head, rows)
			return nil
		},
		"set": func(args []string) error {
			fs := a.flags(name + " set")
			scope := fs.String("scope", "", "a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)")
			apply := fs.String("apply", "", "next_deploy (the default) or restart")
			allowEmpty := fs.Bool("allow-empty", false, "set an empty value (never a secret's)")
			var cloak, cloakHeaders multi
			var previews *string
			if secret {
				fs.Var(&cloak, "cloak", "keep the value from the workload: only a request to this host gets it (repeatable)")
				fs.Var(&cloakHeaders, "cloak-header", "the header a cloaked value may go in (repeatable)")
				previews = fs.String("previews", "", "on or off: pull requests' previews get it too (as it is when absent; off for a new one)")
			}
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("%s set takes a name; the value comes from stdin", name)
			}
			var mark *bool
			if previews != nil {
				switch *previews {
				case "":
				case "on", "off":
					mark = compute.Ptr(*previews == "on")
				default:
					return usagef("--previews takes on or off")
				}
			}
			value, err := a.readValue(secret, "Value of "+pos[0]+": ")
			if err != nil {
				return err
			}
			if value == "" && (secret || !*allowEmpty) {
				return usagef("no value on stdin for %s: pipe it in (an empty %s is refused%s)", pos[0], map[bool]string{true: "secret", false: "value"}[secret],
					map[bool]string{true: "", false: ", unless --allow-empty"}[secret])
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			body := compute.SetEnvVarRequest{Value: value}
			if secret {
				body.Secret = compute.Ptr(true)
			}
			if *apply != "" {
				body.Apply = apply
			}
			if len(cloak) > 0 {
				body.Cloak = &compute.SetEnvVarRequestCloak{Hosts: cloak, Headers: cloakHeaders}
			}
			body.Previews = mark
			p := &compute.SetEnvVarParams{}
			if *scope != "" {
				p.Scope = scope
			}
			v, err := c.SetEnvVar(a.ctx, pos[0], p, body)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(v)
			}
			fmt.Fprintf(a.out(), "Set %s (%s).\n", v.Name, v.Scope)
			return nil
		},
		"unset": func(args []string) error {
			fs := a.flags(name + " unset")
			scope := fs.String("scope", "", "a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("%s unset takes a name", name)
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			p := &compute.UnsetEnvVarParams{}
			if *scope != "" {
				p.Scope = scope
			}
			if err := c.UnsetEnvVar(a.ctx, pos[0], p); err != nil {
				return err
			}
			fmt.Fprintf(a.out(), "Unset %s.\n", pos[0])
			return nil
		},
	})
}

// readValue reads a value: all of stdin when it is not a terminal (one
// trailing newline dropped), else a prompt (that does not echo a secret).
func (a *app) readValue(secret bool, prompt string) (string, error) {
	if !a.env.Terminal {
		b, err := readAll(a.ctx, a.env.Stdin, 1<<20)
		if err != nil {
			return "", err
		}
		s := strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
		return s, nil
	}
	if secret {
		return a.readSecret(prompt)
	}
	fmt.Fprint(a.env.Stderr, prompt)
	b, err := readLine(a.ctx, a.env.Stdin)
	return strings.TrimRight(b, "\r\n"), err
}

func readLine(ctx context.Context, r io.Reader) (string, error) {
	line := make(chan string, 1)
	go func() {
		var b []byte
		one := make([]byte, 1)
		for {
			n, err := r.Read(one)
			if n > 0 {
				b = append(b, one[0])
				if one[0] == '\n' {
					break
				}
			}
			if err != nil {
				break
			}
		}
		line <- string(b)
	}()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case s := <-line:
		return s, nil
	}
}

func (a *app) jobs(args []string) error {
	return a.sub("jobs", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("jobs list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			page, err := c.ListJobs(a.ctx, nil)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(page)
			}
			var rows [][]string
			for _, j := range page.Items {
				rows = append(rows, []string{j.Name, j.State, str(j.CurrentVersion)})
			}
			a.table([]string{"NAME", "STATE", "VERSION"}, rows)
			return nil
		},
		"run": func(args []string) error {
			fs := a.flags("jobs run")
			var runArgs multi
			fs.Var(&runArgs, "arg", "an argument for the run (repeatable)")
			wait := fs.Bool("wait", false, "wait for the run to end, and exit with its code")
			follow := fs.Bool("follow", false, "stream the run's logs until it ends, and exit with its code")
			timeout := fs.Duration("timeout", time.Hour, "how long to wait")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("jobs run takes a job")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			body := &compute.JobRunStart{}
			if len(runArgs) > 0 {
				body.Args = runArgs
			}
			op, err := c.StartJobRun(a.ctx, pos[0], body)
			if err != nil {
				return err
			}
			run := str(op.ResourceID)
			if !*wait && !*follow {
				if a.json {
					return a.printJSON(map[string]any{"run": run, "operation": op})
				}
				fmt.Fprintln(a.out(), run)
				a.say("Started %s (operation %s).", run, op.ID)
				return nil
			}
			ctx, cancel := context.WithTimeout(a.ctx, *timeout)
			defer cancel()
			if *follow {
				_, err := followLogs(ctx, func(lastID string) (*http.Response, error) {
					p := &compute.StreamLogsParams{Workload: compute.Ptr(run), Follow: compute.Ptr(true)}
					if lastID != "" {
						p.LastEventID = compute.Ptr(lastID)
					}
					return c.StreamLogs(ctx, p)
				}, a.printLine)
				if err != nil {
					return a.runWaitErr(ctx, err, op.ID)
				}
			}
			if _, err := c.WaitOperation(ctx, op.ID, nil); err != nil {
				return a.runWaitErr(ctx, err, op.ID)
			}
			r, err := c.GetJobRun(a.ctx, pos[0], run)
			if err != nil {
				return err
			}
			if a.json {
				a.event("done", map[string]any{"run": r})
			} else {
				a.say("%s %s.", r.ID, r.State)
			}
			return runExit(r)
		},
	})
}

// runWaitErr is a run's wait that ended first: by the caller (130), by its
// own time (124), or by an error (125). Which context ended decides.
func (a *app) runWaitErr(ctx context.Context, err error, opID string) error {
	switch {
	case a.ctx.Err() != nil:
		return exitWith(exitInterrupted, "stopped waiting; the run goes on: impulse-compute operations wait %s", opID)
	case ctx.Err() != nil:
		a.say("stopped waiting; the run goes on: impulse-compute operations wait %s", opID)
		return &passthrough{124}
	}
	a.say("impulse-compute: %v", err)
	return &passthrough{125}
}

// runExit is the exit code of a run that ended: its command's own; 124 when
// its time ran out (whatever its stopped process exited with); 125 when it
// ended with none.
func runExit(r *compute.JobRun) error {
	switch {
	case r.State == "succeeded":
		return nil
	case r.State == "timed_out":
		return &passthrough{124}
	case r.ExitCode != nil && *r.ExitCode != 0:
		return &passthrough{int(*r.ExitCode)}
	}
	return &passthrough{125}
}

func (a *app) sandbox(args []string) error {
	return a.sub("sandbox", args, map[string]func([]string) error{
		"create": func(args []string) error {
			fs := a.flags("sandbox create")
			template := fs.String("template", "", "the template (the default one otherwise)")
			name := fs.String("name", "", "a name")
			ttl := fs.String("ttl", "", "how long it lives, such as 30m")
			firewall := fs.String("firewall", "", "its firewall policy: open, none, allowlist or one of the environment's (it reaches no network without one)")
			var labels multi
			fs.Var(&labels, "label", "a label, NAME=VALUE (repeatable)")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			lab, err := pairs(labels, "--label")
			if err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			body := compute.SandboxCreate{Labels: lab}
			if *template != "" {
				body.Template = template
			}
			if *name != "" {
				body.Name = name
			}
			if *ttl != "" {
				body.TTL = ttl
			}
			if *firewall != "" {
				body.FirewallPolicy = firewall
			}
			s, err := c.CreateSandbox(a.ctx, body)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(s)
			}
			fmt.Fprintln(a.out(), s.ID)
			a.say("Sandbox %s (%s) is %s until %s.", s.ID, s.Template, s.State, s.ExpiresAt)
			return nil
		},
		"list": func(args []string) error {
			fs := a.flags("sandbox list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			page, err := c.ListSandboxes(a.ctx, nil)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(page)
			}
			var rows [][]string
			for _, s := range page.Items {
				exp := str(s.ExpiresAt)
				if exp == "" {
					exp = "persistent"
				}
				rows = append(rows, []string{s.ID, s.Name, s.Template, s.State, exp})
			}
			a.table([]string{"SANDBOX", "NAME", "TEMPLATE", "STATE", "EXPIRES"}, rows)
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("sandbox get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("sandbox get takes a sandbox")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			s, err := c.GetSandbox(a.ctx, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(s)
			}
			exp := str(s.ExpiresAt)
			if exp == "" {
				exp = "never (persistent)"
			}
			fmt.Fprintf(a.out(), "%s (%s): %s, %s, expires %s\n", s.ID, s.Name, s.Template, s.State, exp)
			return nil
		},
		"exec":    a.sandboxExec,
		"cp":      a.sandboxCopy,
		"ports":   a.sandboxPorts,
		"expose":  a.sandboxExpose,
		"destroy": a.sandboxDestroy,
	})
}

// sandboxExec runs a command in a sandbox, streaming its output and feeding
// it stdin when stdin is not a terminal, and exits with its exit code.
//
// Its flags come before the sandbox; everything after the sandbox is the
// command, verbatim (after an optional --): a command's own flags are never
// read as the CLI's.
func (a *app) sandboxExec(args []string) error {
	fs := a.flags("sandbox exec")
	cwd := fs.String("cwd", "", "the working directory")
	user := fs.String("user", "", "the user to run as")
	timeout := fs.Int64("timeout", 0, "seconds it may run (300 by default, 86400 at most); then it is killed, exit 124")
	var envs multi
	fs.Var(&envs, "env", "an environment variable, NAME=VALUE (repeatable)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return errHelp
		}
		return usagef("%v", err)
	}
	if err := emptyFlag(fs); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) < 1 {
		return usagef("usage: impulse-compute sandbox exec [--cwd D] [--user U] [--env K=V]… SANDBOX [--] COMMAND [ARG]…")
	}
	cmd := rest[1:]
	if len(cmd) > 0 && cmd[0] == "--" {
		cmd = cmd[1:]
	}
	if len(cmd) == 0 {
		return usagef("usage: impulse-compute sandbox exec [--cwd D] [--user U] [--env K=V]… SANDBOX [--] COMMAND [ARG]…")
	}
	pos := rest[:1]
	if pos[0] == "" {
		return usagef("the sandbox is empty")
	}
	env, err := pairs(envs, "--env")
	if err != nil {
		return err
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	attach := !a.env.Terminal && a.env.Stdin != nil
	body := compute.ExecCreate{Command: cmd, Env: env, Stdin: compute.Ptr(attach), Wait: compute.Ptr(false)}
	if *cwd != "" {
		body.Cwd = cwd
	}
	if *user != "" {
		body.User = user
	}
	if *timeout > 0 {
		body.TimeoutSeconds = timeout
	}
	sbx := pos[0]
	ex, err := c.StartExec(a.ctx, sbx, body)
	if err != nil {
		return exitWith(125, "%v", err)
	}
	if attach {
		go a.feedStdin(c, sbx, ex.ID)
	}
	lastID := ""
	for {
		p := &compute.StreamExecOutputParams{}
		if lastID != "" {
			p.LastEventID = compute.Ptr(lastID)
		}
		resp, err := c.StreamExecOutput(a.ctx, sbx, ex.ID, p)
		if err != nil {
			if a.ctx.Err() != nil {
				return exitWith(exitInterrupted, "stopped; the command goes on in %s", sbx)
			}
			return exitWith(125, "%v", err)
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
					a.say("(output that is not base64: %v)", err)
					continue
				}
				w := a.env.Stdout
				if ev.Name == "stderr" {
					w = a.env.Stderr
				}
				w.Write(b)
			case "gap":
				a.say("(some output was lost: %s)", ev.Data)
			case "exit":
				resp.Body.Close()
				var s compute.ExecSession
				if err := json.Unmarshal(ev.Data, &s); err != nil {
					return exitWith(125, "the command's end: %v", err)
				}
				return execExit(&s)
			case "error":
				resp.Body.Close()
				return exitWith(125, "the command's output: %s", ev.Data)
			}
		}
		resp.Body.Close()
		if er.LastID != "" {
			lastID = er.LastID
		}
		if a.ctx.Err() != nil {
			return exitWith(exitInterrupted, "stopped; the command goes on in %s", sbx)
		}
		if err := pause(a.ctx, time.Second); err != nil {
			return exitWith(exitInterrupted, "stopped; the command goes on in %s", sbx)
		}
	}
}

// feedStdin sends stdin to a command, a chunk at a time, then closes it.
func (a *app) feedStdin(c *compute.Client, sbx, exec string) {
	buf := make([]byte, 256<<10)
	for {
		n, err := a.env.Stdin.Read(buf)
		chunk := buf[:n]
		for len(chunk) > 0 {
			res, werr := c.WriteExecInput(a.ctx, sbx, exec, compute.ExecInput{Data: compute.Ptr(base64.StdEncoding.EncodeToString(chunk))})
			if werr != nil {
				return
			}
			if res.Accepted <= 0 {
				if pause(a.ctx, 100*time.Millisecond) != nil {
					return
				}
				continue
			}
			chunk = chunk[min(int(res.Accepted), len(chunk)):]
		}
		if err != nil {
			c.WriteExecInput(a.ctx, sbx, exec, compute.ExecInput{Close: compute.Ptr(true)})
			return
		}
	}
}

var signals = map[string]int{"HUP": 1, "INT": 2, "QUIT": 3, "ABRT": 6, "KILL": 9, "SEGV": 11, "PIPE": 13, "TERM": 15}

// execExit is the exit code of a command that ended: its own; 128 and a
// signal's number; 124 for its time; 125 when it was lost.
func execExit(s *compute.ExecSession) error {
	switch {
	case s.State == "timed_out":
		return &passthrough{124}
	case s.Signal != nil:
		if n, ok := signals[strings.TrimPrefix(*s.Signal, "SIG")]; ok {
			return &passthrough{128 + n}
		}
		return &passthrough{137}
	case s.ExitCode != nil:
		if *s.ExitCode == 0 {
			return nil
		}
		return &passthrough{int(*s.ExitCode)}
	}
	return &passthrough{125}
}

// sandboxCopy copies a file into a sandbox or out of one: one side is
// SANDBOX:/path.
func (a *app) sandboxCopy(args []string) error {
	fs := a.flags("sandbox cp")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usagef("sandbox cp takes a source and a destination, one of them SANDBOX:/path")
	}
	src, dst := pos[0], pos[1]
	sSbx, sPath, sRemote := remote(src)
	dSbx, dPath, dRemote := remote(dst)
	if sRemote == dRemote {
		return usagef("sandbox cp copies between this machine and a sandbox: name one side SANDBOX:/path")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	if dRemote {
		f, err := os.Open(src)
		if err != nil {
			return usagef("%v", err)
		}
		defer f.Close()
		if err := c.WriteFile(a.ctx, dSbx, &compute.WriteFileParams{Path: compute.Ptr(dPath)}, f); err != nil {
			return err
		}
		a.say("Copied %s to %s:%s.", src, dSbx, dPath)
		return nil
	}
	resp, err := c.ReadFile(a.ctx, sSbx, &compute.ReadFileParams{Path: compute.Ptr(sPath)})
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	target := dst
	if st, err := os.Stat(dst); err == nil && st.IsDir() {
		target = filepath.Join(dst, filepath.Base(sPath))
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return usagef("%v", err)
	}
	if _, err := io.Copy(out, resp.Body); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	a.say("Copied %s:%s to %s.", sSbx, sPath, target)
	return nil
}

// remote reads SANDBOX:/path; a local path has no colon before its first
// slash.
func remote(s string) (string, string, bool) {
	i := strings.Index(s, ":")
	if i <= 0 || strings.Contains(s[:i], "/") || !strings.HasPrefix(s[i+1:], "/") {
		return "", s, false
	}
	return s[:i], s[i+1:], true
}

func (a *app) sandboxPorts(args []string) error {
	fs := a.flags("sandbox ports")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("sandbox ports takes a sandbox")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	list, err := c.ListPorts(a.ctx, pos[0])
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(list)
	}
	var rows [][]string
	for _, p := range list.Items {
		rows = append(rows, []string{fmt.Sprint(p.Port), p.URL, fmt.Sprint(p.Public)})
	}
	a.table([]string{"PORT", "URL", "PUBLIC"}, rows)
	return nil
}

func (a *app) sandboxExpose(args []string) error {
	fs := a.flags("sandbox expose")
	public := fs.Bool("public", false, "anyone with the URL may reach it (no token)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usagef("sandbox expose takes a sandbox and a port")
	}
	port, err := atoi64(pos[1], "the port")
	if err != nil {
		return err
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	p, err := c.ExposePort(a.ctx, pos[0], compute.ExposePortRequest{Port: port, Public: compute.Ptr(*public)})
	var e *compute.Error
	if errors.As(err, &e) && e.Code == "secret_already_issued" && e.Attempts > 1 {
		// The first attempt minted the token and its answer was lost: the
		// contract's recovery is a new token, by rotation.
		p, err = c.RotatePortToken(a.ctx, pos[0], port, &compute.RotatePortTokenRequest{})
	}
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(p)
	}
	fmt.Fprintln(a.out(), p.URL)
	if p.AccessToken != nil {
		a.say("Its access token, shown this once (send it as the Impulse-Preview-Token header): %s", *p.AccessToken)
	}
	return nil
}

func (a *app) sandboxDestroy(args []string) error {
	fs := a.flags("sandbox destroy")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("sandbox destroy takes a sandbox")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	if err := c.DestroySandbox(a.ctx, pos[0]); err != nil {
		return err
	}
	fmt.Fprintf(a.out(), "Destroyed %s.\n", pos[0])
	return nil
}
