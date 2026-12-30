package app

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

const defaultConsoleURL = "https://app.impulsecompute.io"

func (a *app) login(args []string) error {
	fs := a.flags("login")
	a.envFlag(fs, "default environment slot to store on the profile (with --platform)")
	browser := fs.Bool("browser", false, "sign in through the browser with ImpulseID (OAuth PKCE loopback)")
	consoleURL := fs.String("console-url", "", "console origin for --browser login (default https://app.impulsecompute.io)")
	noOpen := fs.Bool("no-open", false, "print the browser login URL without launching a browser window")
	platformMode := fs.Bool("platform", false, "save a Platform API key (for projects, environments and managed services) instead of a Compute key")
	platformAPI := fs.String("platform-api", "", "the Platform API URL when logging in with --platform (default https://api.impulse.host)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return usagef("login takes no arguments: use --browser or provide the key via stdin/prompt")
	}
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), or(a.env.Getenv("IMPULSE_PROFILE"), "default")))
	if *platformMode {
		return a.loginPlatform(name, *platformAPI)
	}
	apiURL := strings.TrimRight(or(a.api, or(a.env.Getenv("COMPUTE_API_URL"), compute.DefaultBaseURL)), "/")
	if err := compute.CheckBaseURL(apiURL); err != nil {
		return usagef("%v", err)
	}

	var key string
	if *browser {
		origin := strings.TrimRight(or(*consoleURL, or(a.env.Getenv("COMPUTE_CONSOLE_URL"), defaultConsoleURL)), "/")
		if err := compute.CheckBaseURL(origin); err != nil {
			return usagef("--console-url: %v", err)
		}
		key, err = a.browserPKCELogin(origin, *noOpen)
		if err != nil {
			return err
		}
	} else {
		key, err = a.readSecret("Compute API key for " + apiURL + ": ")
		if err != nil {
			return err
		}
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
	p := cfg.Profiles[name]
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

func (a *app) loginPlatform(name, platformAPI string) error {
	apiURL := strings.TrimRight(or(platformAPI, or(a.platformEnvURL(), platform.DefaultBaseURL)), "/")
	if err := platform.CheckBaseURL(apiURL); err != nil {
		return usagef("%v", err)
	}
	key, err := a.readSecret("Platform API key for " + apiURL + ": ")
	if err != nil {
		return err
	}
	pc, err := a.platformClientFor(apiURL, key)
	if err != nil {
		return err
	}
	projects, err := pc.ListProjects(a.ctx)
	if err != nil {
		return err
	}
	cfg, dir, err := a.loadConfig()
	if err != nil {
		return err
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return err
	}
	p := cfg.Profiles[name]
	p.PlatformAPIURL = apiURL
	if a.project != "" {
		for _, pr := range projects {
			if pr.ID == a.project || pr.Slug == a.project {
				p.ProjectID = pr.ID
				p.OrgID = pr.OrgID
				break
			}
		}
	} else if p.ProjectID == "" && len(projects) == 1 {
		p.ProjectID = projects[0].ID
		p.OrgID = projects[0].OrgID
	}
	if a.envSlot != "" {
		p.Environment.Slot = a.envSlot
	}
	cfg.Profiles[name] = p
	if cfg.Default == "" {
		cfg.Default = name
	}
	keys[name+":platform"] = key
	if err := saveKeys(dir, keys); err != nil {
		return err
	}
	if err := saveConfig(dir, cfg); err != nil {
		return err
	}
	if a.json {
		return a.printJSON(map[string]any{
			"profile":          name,
			"platform_api_url": apiURL,
			"project_id":       p.ProjectID,
			"org_id":           p.OrgID,
			"projects":         projects,
		})
	}
	fmt.Fprintf(a.out(), "Logged in to Platform API at %s as profile %q (%d project(s)).\n", apiURL, name, len(projects))
	if p.ProjectID != "" {
		fmt.Fprintf(a.out(), "Active project: %s\n", p.ProjectID)
	}
	return nil
}

// browserPKCELogin starts an ephemeral 127.0.0.1 callback server, directs the
// user to the console's ImpulseID OAuth PKCE approval flow, and exchanges the
// one-time authorization code for a scoped Compute API key.
func (a *app) browserPKCELogin(consoleOrigin string, noOpen bool) (string, error) {
	verifier, err := randomB64Token(32)
	if err != nil {
		return "", err
	}
	state, err := randomB64Token(24)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("listen loopback callback: %w", err)
	}
	defer ln.Close()

	callbackURL := fmt.Sprintf("http://%s/callback", ln.Addr().String())
	authURL := fmt.Sprintf("%s/auth/cli/start?redirect_uri=%s&state=%s&code_challenge=%s&code_challenge_method=S256",
		consoleOrigin,
		url.QueryEscape(callbackURL),
		url.QueryEscape(state),
		url.QueryEscape(challenge),
	)

	type cbResult struct {
		code string
		err  error
	}
	ch := make(chan cbResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errParam := strings.TrimSpace(q.Get("error")); errParam != "" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintln(w, "ImpulseCompute CLI login was canceled. You can close this tab.")
			select {
			case ch <- cbResult{err: fmt.Errorf("browser login failed: %s", errParam)}:
			default:
			}
			return
		}
		if q.Get("state") != state {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintln(w, "Invalid OAuth state. Please retry impulse-compute login --browser.")
			return
		}
		code := strings.TrimSpace(q.Get("code"))
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintln(w, "Missing authorization code.")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<!doctype html><title>ImpulseCompute CLI</title><body style='font-family:system-ui;padding:40px;text-align:center'><h2>ImpulseCompute CLI authorized</h2><p>You can close this browser tab and return to your terminal.</p></body>")
		select {
		case ch <- cbResult{code: code}:
		default:
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	a.say("Open this URL to sign in with ImpulseID:\n  %s", authURL)
	if !noOpen {
		openBrowser(authURL)
	}

	waitCtx, cancel := context.WithTimeout(a.ctx, 3*time.Minute)
	defer cancel()

	var code string
	select {
	case <-waitCtx.Done():
		return "", fmt.Errorf("timed out waiting for browser login callback")
	case res := <-ch:
		if res.err != nil {
			return "", res.err
		}
		code = res.code
	}

	// Exchange authorization code + PKCE code_verifier for Compute API key.
	bodyBytes, err := json.Marshal(map[string]string{
		"code":          code,
		"code_verifier": verifier,
		"redirect_uri":  callbackURL,
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(waitCtx, http.MethodPost, consoleOrigin+"/auth/cli/exchange", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	hc := a.env.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("exchange browser login code: %w", err)
	}
	defer resp.Body.Close()

	var out struct {
		OK     bool   `json:"ok"`
		APIKey string `json:"api_key"`
		Error  string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&out); err != nil {
		return "", fmt.Errorf("decode login exchange response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || !out.OK || strings.TrimSpace(out.APIKey) == "" {
		return "", fmt.Errorf("browser login exchange rejected: %s", or(out.Error, resp.Status))
	}
	return strings.TrimSpace(out.APIKey), nil
}

func randomB64Token(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowser(rawURL string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", rawURL)
	case "linux":
		cmd = exec.Command("xdg-open", rawURL)
	default:
		return
	}
	_ = cmd.Start()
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
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), or(a.env.Getenv("IMPULSE_PROFILE"), cfg.Default)))
	if name == "" {
		return usagef("no profile to log out of")
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return err
	}
	_, hasCompute := keys[name]
	_, hasPlatform := keys[name+":platform"]
	if !hasCompute && !hasPlatform {
		return usagef("profile %q has no key", name)
	}
	delete(keys, name)
	delete(keys, name+":platform")
	if err := saveKeys(dir, keys); err != nil {
		return err
	}
	fmt.Fprintf(a.out(), "Forgot profile %q's key. The key itself stays valid until it is revoked where it was made.\n", name)
	return nil
}

func (a *app) whoami(args []string) error {
	fs := a.flags("whoami")
	a.envFlag(fs, "environment slot override")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	c, t, computeErr := a.client()
	pc, pt, hasPlatform, platErr := a.tryPlatformClient()
	if computeErr != nil && (!hasPlatform || platErr != nil) {
		return computeErr
	}
	if computeErr != nil && hasPlatform {
		projects, err := pc.ListProjects(a.ctx)
		if err != nil {
			return err
		}
		if a.json {
			return a.printJSON(map[string]any{
				"platform_api_url": pt.apiURL,
				"project_id":       pt.projectID,
				"environment":      or(pt.envSlot, "production"),
				"projects":         orEmpty(projects),
			})
		}
		from := "IMPULSE_PLATFORM_API_KEY"
		if pt.profile != "" {
			from = "profile " + pt.profile
		}
		fmt.Fprintf(a.out(), "Platform API at %s (%s), %d project(s), active project %s, environment %s.\n",
			pt.apiURL, from, len(projects), or(pt.projectID, "none"), or(pt.envSlot, "production"))
		return nil
	}
	env, err := c.GetEnvironment(a.ctx)
	if err != nil {
		return err
	}
	if a.json {
		if !hasPlatform {
			return a.printJSON(env)
		}
		return a.printJSON(map[string]any{
			"environment": env,
			"cloudshell":  pt.cloudShell,
			"platform": map[string]any{
				"api_url":    pt.apiURL,
				"project_id": pt.projectID,
				"slot":       or(pt.envSlot, "production"),
			},
		})
	}
	from := "COMPUTE_API_KEY"
	if t.profile != "" {
		from = "profile " + t.profile
	}
	fmt.Fprintf(a.out(), "Environment %s (%s), %s, plan %s, %s, at %s (%s).\n", env.Name, env.ID, env.State, or(env.Plan, "none"), env.Region, t.apiURL, from)
	a.describeKey(env.Key)
	if hasPlatform {
		mode := "IMPULSE_PLATFORM_API_KEY"
		if pt.cloudShell {
			mode = "CloudShell pre-wired"
		} else if pt.profile != "" {
			mode = "profile " + pt.profile
		}
		fmt.Fprintf(a.out(), "Platform %s (%s), project %s, slot %s.\n", pt.apiURL, mode, or(pt.projectID, "auto"), or(pt.envSlot, "production"))
	}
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
