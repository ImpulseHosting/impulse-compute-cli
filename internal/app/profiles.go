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
	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

// A profile is an API's URL and an environment there, saved by login; its
// key is kept apart, in a file only its owner can read (C6-02 §6).

// profileEnvironment stores Compute environment metadata and/or the default
// Platform environment slot. It unmarshals either an object or a plain slot string
// for backwards compatibility.
type profileEnvironment struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
	Slot string `json:"slot,omitempty"`
}

func (e *profileEnvironment) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if strings.HasPrefix(trimmed, "\"") {
		var slot string
		if err := json.Unmarshal(data, &slot); err != nil {
			return err
		}
		e.Slot = slot
		return nil
	}
	type rawProfileEnvironment profileEnvironment
	var raw rawProfileEnvironment
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*e = profileEnvironment(raw)
	return nil
}

// profile is a saved login, without its key.
type profile struct {
	APIURL         string             `json:"api_url,omitempty"`
	PlatformAPIURL string             `json:"platform_api_url,omitempty"`
	ProjectID      string             `json:"project_id,omitempty"`
	OrgID          string             `json:"org_id,omitempty"`
	Environment    profileEnvironment `json:"environment"`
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
	name := or(a.profile, or(a.env.Getenv("COMPUTE_PROFILE"), or(a.env.Getenv("IMPULSE_PROFILE"), cfg.Default)))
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

// platformEnvKey returns IMPULSE_PLATFORM_API_KEY, falling back to IMPULSE_API_KEY.
func (a *app) platformEnvKey() string {
	return or(a.env.Getenv("IMPULSE_PLATFORM_API_KEY"), a.env.Getenv("IMPULSE_API_KEY"))
}

// platformEnvURL returns IMPULSE_PLATFORM_API_URL, falling back to IMPULSE_API_URL.
func (a *app) platformEnvURL() string {
	return or(a.env.Getenv("IMPULSE_PLATFORM_API_URL"), a.env.Getenv("IMPULSE_API_URL"))
}

// isCloudShell reports whether both Platform and Compute API keys are already
// pre-wired in the process environment (e.g., inside an Impulse CloudShell VM).
func (a *app) isCloudShell() bool {
	return a.platformEnvKey() != "" && a.env.Getenv("COMPUTE_API_KEY") != ""
}

// platformTarget describes where Platform API calls go and with which key/context.
type platformTarget struct {
	apiURL     string
	key        string
	profile    string // empty when key comes from IMPULSE_PLATFORM_API_KEY / IMPULSE_API_KEY
	projectID  string
	orgID      string
	envSlot    string
	cloudShell bool
}

// resolvePlatform finds the Platform API key and active project/environment context.
func (a *app) resolvePlatform() (*platformTarget, error) {
	pt, ok, err := a.findPlatformTarget()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, usagef("no platform API key: set IMPULSE_PLATFORM_API_KEY (or IMPULSE_API_KEY) or run %s login --platform", a.prog())
	}
	return pt, nil
}

// findPlatformTarget looks up Platform credentials without failing when none are configured.
func (a *app) findPlatformTarget() (*platformTarget, bool, error) {
	if k := a.platformEnvKey(); k != "" {
		var profileProject, profileOrg, profileSlot string
		if cfg, _, err := a.loadConfig(); err == nil {
			pname := or(a.profile, or(a.env.Getenv("IMPULSE_PROFILE"), or(a.env.Getenv("COMPUTE_PROFILE"), cfg.Default)))
			if p, ok := cfg.Profiles[pname]; ok {
				profileProject = p.ProjectID
				profileOrg = p.OrgID
				profileSlot = p.Environment.Slot
			}
		}
		u := strings.TrimRight(or(a.platformEnvURL(), platform.DefaultBaseURL), "/")
		return &platformTarget{
			apiURL:     u,
			key:        k,
			projectID:  or(a.project, or(a.env.Getenv("IMPULSE_PROJECT_ID"), profileProject)),
			orgID:      or(a.env.Getenv("IMPULSE_ORG_ID"), profileOrg),
			envSlot:    or(a.envSlot, or(a.env.Getenv("IMPULSE_ENV"), profileSlot)),
			cloudShell: a.isCloudShell(),
		}, true, nil
	}
	cfg, dir, err := a.loadConfig()
	if err != nil {
		return nil, false, err
	}
	name := or(a.profile, or(a.env.Getenv("IMPULSE_PROFILE"), or(a.env.Getenv("COMPUTE_PROFILE"), cfg.Default)))
	if name == "" {
		return nil, false, nil
	}
	p, ok := cfg.Profiles[name]
	if !ok {
		if a.profile != "" {
			return nil, false, usagef("no profile %q: run %s login --platform --profile %s", name, a.prog(), name)
		}
		return nil, false, nil
	}
	keys, err := loadKeys(dir)
	if err != nil {
		return nil, false, err
	}
	k := keys[name+":platform"]
	if k == "" {
		return nil, false, nil
	}
	u := strings.TrimRight(or(p.PlatformAPIURL, or(a.platformEnvURL(), platform.DefaultBaseURL)), "/")
	return &platformTarget{
		apiURL:    u,
		key:       k,
		profile:   name,
		projectID: or(a.project, or(a.env.Getenv("IMPULSE_PROJECT_ID"), p.ProjectID)),
		orgID:     or(a.env.Getenv("IMPULSE_ORG_ID"), p.OrgID),
		envSlot:   or(a.envSlot, or(a.env.Getenv("IMPULSE_ENV"), p.Environment.Slot)),
	}, true, nil
}

// platformClient constructs a Platform API client from the resolved target.
func (a *app) platformClient() (*platform.Client, *platformTarget, error) {
	t, err := a.resolvePlatform()
	if err != nil {
		return nil, nil, err
	}
	c, err := a.platformClientFor(t.apiURL, t.key)
	return c, t, err
}

// tryPlatformClient constructs a Platform API client if Platform credentials are
// configured; returns (nil, nil, false, nil) when unconfigured.
func (a *app) tryPlatformClient() (*platform.Client, *platformTarget, bool, error) {
	t, ok, err := a.findPlatformTarget()
	if err != nil || !ok {
		return nil, nil, false, err
	}
	c, err := a.platformClientFor(t.apiURL, t.key)
	if err != nil {
		return nil, nil, true, err
	}
	return c, t, true, nil
}

func (a *app) platformClientFor(apiURL, key string) (*platform.Client, error) {
	opts := []platform.Option{
		platform.WithAPIKey(key),
		platform.WithBaseURL(apiURL),
		platform.WithUserAgent(or(a.agent, a.prog()) + "/" + a.env.Version),
	}
	hc := a.env.HTTPClient
	if a.debug {
		hc = a.debugClient(hc)
	}
	if hc != nil {
		opts = append(opts, platform.WithHTTPClient(hc))
	}
	c, err := platform.New(opts...)
	if err != nil {
		return nil, usagef("%v", err)
	}
	return c, nil
}

// activeProfileName returns the resolved profile name (or "default" when none saved).
func (a *app) activeProfileName(cfg *config) string {
	return or(a.profile, or(a.env.Getenv("IMPULSE_PROFILE"), or(a.env.Getenv("COMPUTE_PROFILE"), or(cfg.Default, "default"))))
}
