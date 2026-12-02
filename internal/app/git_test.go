package app

import (
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// helpers is the remote's credential helpers, as git lists them (an empty
// one included).
func helpers(t *testing.T, dir, remote string) []string {
	t.Helper()
	cmd := exec.Command("git", "config", "--get-all", "--null", "credential."+remote+".helper")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git config: %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
}

// gitIn runs git in dir for a test.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// loggedIn is a fake API serving the environment and web's source, and a
// HOME with a profile dev logged in to it.
func loggedIn(t *testing.T) (*fakeAPI, map[string]string) {
	t.Helper()
	f := newFake(t)
	f.json("GET /environment", 200, testEnvironment)
	f.json("GET /services/web/source", 200, map[string]any{"type": "none", "branch": "main", "root": ".", "builder": "auto",
		"repository": nil, "auto_deploy": nil, "remote_url": nil, "last_deployed_commit": nil, "revision": "0"})
	f.on("GET /services/nope/source", func(w http.ResponseWriter, _ *http.Request, _ []byte) { problem(w, 404, "resource_not_found") })
	env := map[string]string{"HOME": t.TempDir()}
	if r := cli(t, env, goodKey+"\n", "login", "--api", f.URL, "--profile", "dev"); r.code != 0 {
		t.Fatalf("login: %+v", r)
	}
	return f, env
}

// git remote adds the service's remote, and for its URL alone a helper
// list that starts empty (no other helper asked for, or keeping, the key)
// and then names this CLI; it is idempotent, and refuses a remote of the
// name that points elsewhere, and a directory that is no work tree.
func TestGitRemote(t *testing.T) {
	f, env := loggedIn(t)
	repo := t.TempDir()
	gitIn(t, repo, "init", "--quiet", "--initial-branch=main")
	t.Chdir(repo)
	r := cli(t, env, "", "git", "remote", "web")
	remote := f.URL + "/git/env_1/web.git"
	if r.code != 0 || !strings.Contains(r.stdout, "Added the remote impulse for web: "+remote) ||
		!strings.Contains(r.stdout, "Deploy with: git push impulse main") {
		t.Fatalf("git remote: %+v", r)
	}
	if got := gitIn(t, repo, "remote", "get-url", "impulse"); got != remote {
		t.Fatalf("the remote's URL: %s", got)
	}
	self, _ := os.Executable()
	want := []string{"", "!" + shellQuote(self) + " git credential --profile 'dev'"}
	if got := helpers(t, repo, remote); len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("the remote's helpers: %q, want %q", got, want)
	}
	if cfg, _ := os.ReadFile(repo + "/.git/config"); strings.Contains(string(cfg), goodKey) {
		t.Fatal("the key is in .git/config")
	}
	if r := cli(t, env, "", "git", "remote", "web"); r.code != 0 {
		t.Fatalf("git remote again: %+v", r)
	}
	if got := helpers(t, repo, remote); len(got) != 2 {
		t.Fatalf("the helpers after a second git remote: %q", got)
	}
	gitIn(t, repo, "remote", "set-url", "impulse", "https://elsewhere.example/x.git")
	if r := cli(t, env, "", "git", "remote", "web"); r.code != 2 || !strings.Contains(r.stderr, "has a remote impulse for https://elsewhere.example") {
		t.Fatalf("a remote of the name elsewhere: %+v", r)
	}
	if r := cli(t, env, "", "git", "remote", "--name", "deploy", "nope"); r.code != 4 {
		t.Fatalf("a service the environment lacks: %+v", r)
	}
	t.Chdir(t.TempDir())
	if r := cli(t, env, "", "git", "remote", "web"); r.code != 2 || !strings.Contains(r.stderr, "work tree") {
		t.Fatalf("outside a work tree: %+v", r)
	}
}

// git credential answers the key, as the password, for its profile's API
// alone: another host, scheme or path gets nothing; store and erase keep
// nothing.
func TestGitCredential(t *testing.T) {
	f, env := loggedIn(t)
	u, _ := url.Parse(f.URL)
	ask := func(action, in string) run {
		return cli(t, env, in, "git", "credential", "--profile", "dev", action)
	}
	r := ask("get", "protocol=http\nhost="+u.Host+"\npath=git/env_1/web.git\n\n")
	if r.code != 0 || r.stdout != "username=impulse-compute\npassword="+goodKey+"\n" {
		t.Fatalf("get for its API: %+v", r)
	}
	if r := ask("get", "protocol=http\nhost="+u.Host+"\n\n"); r.code != 0 || !strings.Contains(r.stdout, goodKey) {
		t.Fatalf("get for its API, no path: %+v", r)
	}
	for name, in := range map[string]string{
		"another host":   "protocol=http\nhost=elsewhere.example\npath=git/env_1/web.git\n",
		"another scheme": "protocol=https\nhost=" + u.Host + "\n",
		"another path":   "protocol=http\nhost=" + u.Host + "\npath=other/repo.git\n",
	} {
		if r := ask("get", in); r.code != 0 || r.stdout != "" {
			t.Errorf("get for %s: %+v", name, r)
		}
	}
	for _, action := range []string{"store", "erase"} {
		if r := ask(action, "protocol=http\nhost="+u.Host+"\nusername=x\npassword=y\n"); r.code != 0 || r.stdout != "" {
			t.Errorf("%s: %+v", action, r)
		}
	}
	if r := cli(t, env, "", "git", "credential"); r.code != 2 {
		t.Fatalf("no action: %+v", r)
	}
}
