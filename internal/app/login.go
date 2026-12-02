package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

func (a *app) login(args []string) error {
	fs := a.flags("login")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usagef("login takes no arguments: the key comes from stdin, or a prompt")
	}
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), "default"))
	apiURL := strings.TrimRight(or(a.api, or(a.env.Getenv("COMPUTE_API_URL"), compute.DefaultBaseURL)), "/")
	if err := compute.CheckBaseURL(apiURL); err != nil {
		return usagef("%v", err)
	}
	key, err := a.readSecret("Compute API key for " + apiURL + ": ")
	if err != nil {
		return err
	}
	if !strings.HasPrefix(key, "icompk_v1_") && !strings.HasPrefix(key, "impk_") {
		return usagef("that is not a Compute key (icompk_v1_… or impk_…)")
	}
	c, err := a.clientFor(apiURL, key)
	if err != nil {
		return err
	}
	env, err := c.GetEnvironment(a.ctx)
	if err != nil {
		return err // nothing is saved
	}
	cfg, dir, err := a.loadConfig()
	if err != nil {
		return err
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return err
	}
	var p profile
	p.APIURL = apiURL
	p.Environment.ID, p.Environment.Name = env.ID, env.Name
	cfg.Profiles[name] = p
	cfg.Default = name
	keys[name] = key
	if err := saveKeys(dir, keys); err != nil {
		return err
	}
	if err := saveConfig(dir, cfg); err != nil {
		return err
	}
	if a.json {
		return a.printJSON(map[string]any{"profile": name, "api_url": apiURL, "environment": env})
	}
	fmt.Fprintf(a.out(), "Logged in to environment %s (%s) at %s, as profile %q (the default now).\n", env.Name, env.ID, apiURL, name)
	a.describeKey(env.Key)
	return nil
}

// describeKey says what a key may do, and until when.
func (a *app) describeKey(k *compute.EnvironmentKey) {
	if k == nil {
		return
	}
	until := "no expiry"
	if k.ExpiresAt != nil {
		until = "expires " + *k.ExpiresAt
	}
	fmt.Fprintf(a.out(), "Key %s (%s): %s; %s.\n", k.ID, k.Name, strings.Join(k.Permissions, ", "), until)
}

func (a *app) logout(args []string) error {
	fs := a.flags("logout")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	cfg, dir, err := a.loadConfig()
	if err != nil {
		return err
	}
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), cfg.Default))
	if name == "" {
		return usagef("no profile to log out of")
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return err
	}
	if _, ok := keys[name]; !ok {
		return usagef("profile %q has no key", name)
	}
	delete(keys, name)
	if err := saveKeys(dir, keys); err != nil {
		return err
	}
	fmt.Fprintf(a.out(), "Forgot profile %q's key. The key itself stays valid until it is revoked where it was made.\n", name)
	return nil
}

func (a *app) whoami(args []string) error {
	fs := a.flags("whoami")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	c, t, err := a.client()
	if err != nil {
		return err
	}
	env, err := c.GetEnvironment(a.ctx)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(env)
	}
	from := "COMPUTE_API_KEY"
	if t.profile != "" {
		from = "profile " + t.profile
	}
	fmt.Fprintf(a.out(), "Environment %s (%s), %s, plan %s, %s, at %s (%s).\n", env.Name, env.ID, env.State, or(env.Plan, "none"), env.Region, t.apiURL, from)
	a.describeKey(env.Key)
	return nil
}

// readSecret reads one line of secret text: all of stdin when it is not a
// terminal, else a prompt that does not echo. Never an argument.
func (a *app) readSecret(prompt string) (string, error) {
	if !a.env.Terminal {
		b, err := readAll(a.ctx, a.env.Stdin, 64<<10)
		if err != nil {
			return "", err
		}
		s := strings.TrimSpace(string(b))
		if s == "" {
			return "", usagef("nothing on stdin: pipe it in, or run in a terminal")
		}
		return s, nil
	}
	fmt.Fprint(a.env.Stderr, prompt)
	restore := noEcho()
	defer restore()
	line := make(chan string, 1)
	go func() {
		s, _ := bufio.NewReader(a.env.Stdin).ReadString('\n')
		line <- s
	}()
	select {
	case <-a.ctx.Done():
		fmt.Fprintln(a.env.Stderr)
		return "", a.ctx.Err()
	case s := <-line:
		fmt.Fprintln(a.env.Stderr)
		if strings.TrimSpace(s) == "" {
			return "", usagef("nothing was entered")
		}
		return strings.TrimSpace(s), nil
	}
}

// readAll reads r to its end (at most limit bytes), or until ctx ends: a
// pipe that never closes does not hold the CLI past Ctrl-C.
func readAll(ctx context.Context, r io.Reader, limit int64) ([]byte, error) {
	if r == nil {
		return nil, nil
	}
	type result struct {
		b   []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		b, err := io.ReadAll(io.LimitReader(r, limit))
		done <- result{b, err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-done:
		return res.b, res.err
	}
}

// noEcho turns the terminal's echo off, and answers how to turn it on.
func noEcho() func() {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return func() {}
	}
	stty := func(arg string) {
		cmd := exec.CommandContext(context.Background(), "stty", arg)
		cmd.Stdin = tty
		cmd.Run()
	}
	stty("-echo")
	return func() {
		stty("echo")
		tty.Close()
	}
}

// debugClient shows each call on stderr: its method, path (no query, which
// may hold a signature), status and request ID; never a header or a body.
func (a *app) debugClient(hc *http.Client) *http.Client {
	base := http.DefaultTransport
	if hc != nil && hc.Transport != nil {
		base = hc.Transport
	}
	out := &http.Client{Transport: debugTransport{base: base, w: a.env.Stderr}}
	if hc != nil {
		out.CheckRedirect, out.Timeout, out.Jar = hc.CheckRedirect, hc.Timeout, hc.Jar
	}
	if out.CheckRedirect == nil {
		out.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	return out
}

type debugTransport struct {
	base http.RoundTripper
	w    io.Writer
}

func (d debugTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	fmt.Fprintf(d.w, "→ %s %s://%s%s\n", r.Method, r.URL.Scheme, r.URL.Host, r.URL.Path)
	resp, err := d.base.RoundTrip(r)
	if err != nil {
		fmt.Fprintf(d.w, "← %v\n", err)
		return resp, err
	}
	fmt.Fprintf(d.w, "← %s (request %s)\n", resp.Status, or(resp.Header.Get("X-Request-Id"), r.Header.Get("X-Request-Id")))
	return resp, nil
}
