package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// A profile is an API's URL and an environment there, saved by login; its
// key is kept apart, in a file only its owner can read (C6-02 §6).

// profile is a saved login, without its key.
type profile struct {
	APIURL      string `json:"api_url"`
	Environment struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"environment"`
}

// config is config.json: the profiles and the default one.
type config struct {
	Default  string             `json:"default,omitempty"`
	Profiles map[string]profile `json:"profiles"`
}

// configDir is $XDG_CONFIG_HOME/impulse-compute, else ~/.config/impulse-compute.
func (a *app) configDir() (string, error) {
	if x := a.env.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "impulse-compute"), nil
	}
	home := a.env.Getenv("HOME")
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("no home directory for the CLI's profiles: set HOME or XDG_CONFIG_HOME")
		}
		home = h
	}
	return filepath.Join(home, ".config", "impulse-compute"), nil
}

func (a *app) loadConfig() (*config, string, error) {
	dir, err := a.configDir()
	if err != nil {
		return nil, "", err
	}
	c := &config{Profiles: map[string]profile{}}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return c, dir, nil
	case err != nil:
		return nil, "", err
	}
	if err := json.Unmarshal(b, c); err != nil {
		return nil, "", fmt.Errorf("%s: %w", filepath.Join(dir, "config.json"), err)
	}
	if c.Profiles == nil {
		c.Profiles = map[string]profile{}
	}
	return c, dir, nil
}

// loadKeys reads credentials.json, refusing it when anyone but its owner
// can read it, as ssh refuses a private key.
func loadKeys(dir string) (map[string]string, error) {
	p := filepath.Join(dir, "credentials.json")
	st, err := os.Stat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return map[string]string{}, nil
	case err != nil:
		return nil, err
	}
	if st.Mode().Perm()&0o077 != 0 {
		return nil, usagef("%s can be read by others (mode %04o): run chmod 600 %s", p, st.Mode().Perm(), p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	keys := map[string]string{}
	if err := json.Unmarshal(b, &keys); err != nil {
		return nil, fmt.Errorf("%s: not the CLI's credentials", p)
	}
	return keys, nil
}

// writeFile replaces path with b, mode 0600, in a 0700 directory.
func writeFile(dir, name string, b []byte) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+name+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, name))
}

func saveConfig(dir string, c *config) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(dir, "config.json", append(b, '\n'))
}

func saveKeys(dir string, keys map[string]string) error {
	b, err := json.MarshalIndent(keys, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(dir, "credentials.json", append(b, '\n'))
}

// target is where a command's calls go, and with which key.
type target struct {
	apiURL  string
	key     string
	profile string // empty for a key from COMPUTE_API_KEY
}

// resolve finds the key a command uses: COMPUTE_API_KEY (with --api or
// COMPUTE_API_URL), else a profile (--profile, COMPUTE_PROFILE, else the
// default). A profile's key goes only to its own API.
func (a *app) resolve() (*target, error) {
	if k := a.env.Getenv("COMPUTE_API_KEY"); k != "" {
		u := or(a.api, or(a.env.Getenv("COMPUTE_API_URL"), compute.DefaultBaseURL))
		return &target{apiURL: strings.TrimRight(u, "/"), key: k}, nil
	}
	cfg, dir, err := a.loadConfig()
	if err != nil {
		return nil, err
	}
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), cfg.Default))
	if name == "" {
		return nil, usagef("no key: run impulse-compute login, or set COMPUTE_API_KEY")
	}
	p, ok := cfg.Profiles[name]
	if !ok {
		return nil, usagef("no profile %q: run impulse-compute login --profile %s", name, name)
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return nil, err
	}
	k := keys[name]
	if k == "" {
		return nil, usagef("profile %q has no key: run impulse-compute login --profile %s", name, name)
	}
	if a.api != "" && strings.TrimRight(a.api, "/") != p.APIURL {
		return nil, usagef("profile %q's key goes only to %s: log in to another profile for %s", name, p.APIURL, a.api)
	}
	return &target{apiURL: p.APIURL, key: k, profile: name}, nil
}

// client is a Compute API client for the command's key.
func (a *app) client() (*compute.Client, *target, error) {
	t, err := a.resolve()
	if err != nil {
		return nil, nil, err
	}
	c, err := a.clientFor(t.apiURL, t.key)
	return c, t, err
}

func (a *app) clientFor(apiURL, key string) (*compute.Client, error) {
	opts := []compute.Option{compute.WithAPIKey(key), compute.WithBaseURL(apiURL),
		compute.WithUserAgent(or(a.agent, "impulse-compute-cli") + "/" + a.env.Version)}
	hc := a.env.HTTPClient
	if a.debug {
		hc = a.debugClient(hc)
	}
	if hc != nil {
		opts = append(opts, compute.WithHTTPClient(hc))
	}
	c, err := compute.New(opts...)
	if err != nil {
		return nil, usagef("%v", err)
	}
	return c, nil
}
