package app

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// The Impulse git remote (C6-05, docs/phase6/c6-05-design.md §7): `git
// remote SERVICE` adds a service's remote to the work tree it runs in, and
// a credential helper for that remote's URL alone, which `git credential`
// is: git asks it for the key when it pushes, so the key never sits in
// .git/config. `login` writes no git configuration (C6-02).

func (a *app) gitCommands(args []string) error {
	return a.sub("git", args, map[string]func([]string) error{
		"remote":     a.gitRemote,
		"credential": a.gitCredential,
	})
}

// gitRun runs git in dir and answers its trimmed output.
func (a *app) gitRun(dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(a.ctx, "git", args...)
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(errb.String()))
		}
		return "", fmt.Errorf("git: %v (is git installed?)", err)
	}
	return strings.TrimSpace(out.String()), nil
}

// shellQuote quotes s for the shell git runs a "!" helper in.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func (a *app) gitRemote(args []string) error {
	fs := a.flags("git remote")
	name := fs.String("name", "impulse", "the remote's name")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("git remote takes the service's name")
	}
	service := pos[0]
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	if inside, err := a.gitRun(dir, "rev-parse", "--is-inside-work-tree"); err != nil || inside != "true" {
		return usagef("run git remote in the work tree you push from (a git repository)")
	}
	c, t, err := a.client()
	if err != nil {
		return err
	}
	env, err := c.GetEnvironment(a.ctx)
	if err != nil {
		return err
	}
	branch := "main"
	switch src, err := c.GetServiceSource(a.ctx, service); {
	case err == nil:
		if src.Type == "github" {
			return usagef("%s deploys from GitHub: push there", service)
		}
		branch = src.Branch
	case isStatus(err, 404):
		return err // no such service
	}
	remote := strings.TrimRight(t.apiURL, "/") + "/git/" + env.ID + "/" + service + ".git"
	switch cur, err := a.gitRun(dir, "remote", "get-url", *name); {
	case err != nil:
		if _, err := a.gitRun(dir, "remote", "add", *name, remote); err != nil {
			return err
		}
	case cur != remote:
		return usagef("this repository has a remote %s for %s already: pass --name, or remove it (git remote remove %s)", *name, cur, *name)
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	helper := "!" + shellQuote(self) + " git credential"
	if t.profile != "" {
		helper += " --profile " + shellQuote(t.profile)
	}
	// For this remote's URL only: an empty helper first, so no other helper
	// (a keychain's included) is asked for, or keeps, the key; then this
	// CLI's.
	key := "credential." + remote + ".helper"
	if _, err := a.gitRun(dir, "config", "--local", "--replace-all", key, ""); err != nil {
		return err
	}
	if _, err := a.gitRun(dir, "config", "--local", "--add", key, helper); err != nil {
		return err
	}
	if a.json {
		return a.printJSON(map[string]any{"remote": *name, "url": remote, "branch": branch})
	}
	fmt.Fprintf(a.out(), "Added the remote %s for %s: %s\n", *name, service, remote)
	fmt.Fprintf(a.out(), "Deploy with: git push %s %s\n", *name, branch)
	return nil
}

func isStatus(err error, status int) bool {
	var e *compute.Error
	return errors.As(err, &e) && e.Status == status
}

// gitCredential is git's credential helper for the remote: it answers the
// key, as the password, only for the profile's own API (its scheme and
// host); it stores and erases nothing.
func (a *app) gitCredential(args []string) error {
	fs := a.flags("git credential")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("git credential takes get, store or erase (git runs it)")
	}
	want := map[string]string{}
	sc := bufio.NewScanner(a.env.Stdin)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			want[k] = v
		}
	}
	if pos[0] != "get" {
		return nil // store and erase: the key lives in the profile alone
	}
	t, err := a.resolve()
	if err != nil {
		return err
	}
	api, err := url.Parse(t.apiURL)
	if err != nil {
		return err
	}
	if want["protocol"] != api.Scheme || !strings.EqualFold(want["host"], api.Host) {
		return nil // not this profile's API: git asks no further, and nothing is sent
	}
	if p := want["path"]; p != "" && !strings.HasPrefix("/"+strings.TrimPrefix(p, "/"), strings.TrimRight(api.Path, "/")+"/git/") {
		return nil
	}
	fmt.Fprintf(a.env.Stdout, "username=impulse-compute\npassword=%s\n", t.key)
	return nil
}
