package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/manifest"
)

func TestInitScaffoldsValidManifestForAllTemplates(t *testing.T) {
	for _, tpl := range []string{"node", "edge", "sandbox", "docker"} {
		t.Run(tpl, func(t *testing.T) {
			dir := t.TempDir()
			res := cli(t, nil, "", "init", "--template", tpl, "--name", "demo-"+tpl, "--dir", dir)
			if res.code != 0 {
				t.Fatalf("init --template %s failed: exit %d, stderr=%s", tpl, res.code, res.stderr)
			}
			mPath := filepath.Join(dir, "impulse.yaml")
			m, err := manifest.ParseFile(mPath)
			if err != nil {
				t.Fatalf("generated impulse.yaml invalid for %s: %v", tpl, err)
			}
			if _, ok := m.Services["demo-"+tpl]; !ok {
				t.Fatalf("expected service demo-%s in manifest, got %v", tpl, m.ServiceNames())
			}

			// Refuses overwrite without --force
			dup := cli(t, nil, "", "init", "--template", tpl, "--name", "demo-"+tpl, "--dir", dir)
			if dup.code == 0 {
				t.Fatalf("expected refusal when impulse.yaml already exists without --force")
			}

			// Overwrites cleanly with --force
			forced := cli(t, nil, "", "init", "--template", tpl, "--name", "demo-"+tpl, "--dir", dir, "--force")
			if forced.code != 0 {
				t.Fatalf("expected --force overwrite to succeed: %d %s", forced.code, forced.stderr)
			}
		})
	}
}

func TestLoginBrowserPKCELoopbackFlow(t *testing.T) {
	apiFake := newFake(t)
	apiFake.json("GET /environment", 200, map[string]any{
		"id":     "env_dfw_001",
		"name":   "prod-us",
		"state":  "active",
		"plan":   "compute-pro",
		"region": "dfw",
	})

	var capturedChallenge string
	consoleSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/cli/exchange" && r.Method == http.MethodPost {
			var req struct {
				Code         string `json:"code"`
				CodeVerifier string `json:"code_verifier"`
				RedirectURI  string `json:"redirect_uri"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			sum := sha256.Sum256([]byte(req.CodeVerifier))
			if base64.RawURLEncoding.EncodeToString(sum[:]) != capturedChallenge || req.Code != "cli_code_123" {
				http.Error(w, `{"ok":false,"error":"pkce_mismatch"}`, http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":      true,
				"api_key": goodKey,
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer consoleSrv.Close()

	cfgDir := t.TempDir()
	var stdout, stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Intercept stderr writes so we can simulate the user's browser hitting the loopback callback.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer pr.Close()

	done := make(chan int, 1)
	go func() {
		code := Main(ctx, Env{
			Args:       []string{"--api", apiFake.URL, "login", "--browser", "--no-open", "--console-url", consoleSrv.URL},
			Stdin:      strings.NewReader(""),
			Stdout:     &stdout,
			Stderr:     pw,
			HTTPClient: consoleSrv.Client(),
			Getenv: func(k string) string {
				if k == "XDG_CONFIG_HOME" {
					return cfgDir
				}
				return ""
			},
		})
		_ = pw.Close()
		done <- code
	}()

	urlRe := regexp.MustCompile(`http://[^\s]+/auth/cli/start\?[^\s]+`)
	buf := make([]byte, 4096)
	var collected strings.Builder
	var startURL string
	for startURL == "" {
		n, rerr := pr.Read(buf)
		if n > 0 {
			collected.Write(buf[:n])
			stderr.Write(buf[:n])
			if m := urlRe.FindString(collected.String()); m != "" {
				startURL = m
			}
		}
		if rerr != nil {
			break
		}
	}
	if startURL == "" {
		t.Fatalf("CLI did not print browser login URL; stderr=%s", stderr.String())
	}

	u, err := url.Parse(startURL)
	if err != nil {
		t.Fatal(err)
	}
	capturedChallenge = u.Query().Get("code_challenge")
	cbURI := u.Query().Get("redirect_uri")
	state := u.Query().Get("state")

	cbResp, err := http.Get(cbURI + "?code=cli_code_123&state=" + url.QueryEscape(state))
	if err != nil {
		t.Fatalf("callback failed: %v", err)
	}
	_ = cbResp.Body.Close()

	exitCode := <-done
	if exitCode != 0 {
		t.Fatalf("login --browser exited %d; stdout=%s stderr=%s", exitCode, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "Logged in to environment prod-us") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}
