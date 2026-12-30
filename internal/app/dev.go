package app

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/manifest"
)

func (a *app) devCmd(args []string) error {
	return a.localRun("dev", args)
}

func (a *app) runCmd(args []string) error {
	return a.localRun("run", args)
}

// localRun executes a local command with environment variables injected
// strictly in memory (never writing a .env file to disk).
func (a *app) localRun(name string, args []string) error {
	fs := a.flags(name)
	a.envFlag(fs, "environment slot to resolve from impulse.yaml (default IMPULSE_ENV or production)")
	dedicated := fs.Bool("dedicated", false, "confirm targeting a dedicated non-production environment (drops -<slot> service suffix)")
	service := fs.String("service", "", "the service whose config and scoped variables to load (auto-selected when impulse.yaml defines one)")
	file := fs.String("file", "", "path to impulse.yaml (auto-discovered if present)")
	fs.StringVar(file, "f", "", "shorthand for --file")
	noManifest := fs.Bool("no-manifest", false, "ignore any impulse.yaml in the working directory")
	scope := fs.String("scope", "", "env var scope (defaults to the resolved service, or environment)")
	dryRun := fs.Bool("dry-run", false, "print variable names and bindings without executing the command")
	printKeys := fs.Bool("print-keys", false, "print injected variable names (never secret values) before running")

	pos, rest, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if err := emptyFlag(fs); err != nil {
		return err
	}
	if len(pos) > 0 {
		return usagef("%s takes flags before -- and the command after -- (unexpected argument %q)", name, pos[0])
	}
	if *file != "" && *noManifest {
		return usagef("--file and --no-manifest cannot be used together")
	}

	slot, err := a.effectiveEnvSlot()
	if err != nil {
		return err
	}

	m, manifestPath, err := loadManifest(".", *file, *noManifest)
	if err != nil {
		return err
	}

	manifestWantsDedicated := false
	if m != nil {
		if envSpec, ok := m.EnvironmentSpecFor(slot); ok && envSpec.Isolation == manifest.IsolationDedicated {
			manifestWantsDedicated = true
		}
		m, err = m.ResolveEnvironment(slot)
		if err != nil {
			return usagef("%s: %v", manifestPath, err)
		}
	}
	lightweightNonProd := a.resolveSlotIsolation(slot, manifestWantsDedicated, *dedicated)

	serviceName := *service
	var spec manifest.ServiceSpec
	hasSpec := false
	if m != nil {
		if serviceName != "" {
			if s, ok := m.Services[serviceName]; ok {
				spec = s
				hasSpec = true
			}
		} else if len(m.Services) == 1 {
			only := m.ServiceNames()[0]
			serviceName = only
			spec = m.Services[only]
			hasSpec = true
		} else if name == "dev" && len(rest) == 0 && !*dryRun {
			return usagef("multiple services in %s (%s): pass --service to choose one, or pass -- COMMAND", manifestPath, strings.Join(m.ServiceNames(), ", "))
		}
	}

	targetService := mapSlotServiceName(serviceName, slot, lightweightNonProd, hasSpec)

	var cmdArgs []string
	switch {
	case len(rest) > 0:
		cmdArgs = rest
	case name == "dev" && hasSpec && strings.TrimSpace(spec.Command) != "":
		cmdArgs = []string{"sh", "-c", spec.Command}
	case !*dryRun:
		if name == "dev" {
			return usagef("usage: impulse-compute dev [--service NAME] [--file PATH] [--scope SCOPE] [-- COMMAND [ARG...]] (no command in impulse.yaml)")
		}
		return usagef("usage: impulse-compute run [--service NAME] [--file PATH] [--scope SCOPE] -- COMMAND [ARG...]")
	}

	c, _, err := a.client()
	if err != nil {
		return err
	}

	// Fetch non-secret env vars in memory: environment scope first, then target scope.
	injected := map[string]string{}
	secretNames := map[string]bool{}
	collectEnv := func(p *compute.ListEnvVarsParams) error {
		list, err := c.ListEnvVars(a.ctx, p)
		if err != nil {
			return err
		}
		for _, v := range list.Items {
			if v.Secret {
				secretNames[v.Name] = true
				continue
			}
			if v.Value != nil {
				injected[v.Name] = *v.Value
			}
		}
		return nil
	}

	targetScope := *scope
	if targetScope == "" {
		targetScope = targetService
	}

	if err := collectEnv(nil); err != nil {
		return err
	}
	if targetScope != "" && targetScope != "environment" {
		if err := collectEnv(&compute.ListEnvVarsParams{Scope: compute.Ptr(targetScope)}); err != nil {
			return err
		}
	}

	// Overlay plain env entries from impulse.yaml in memory, then enforce
	// IMPULSE_ENV so spec.Env cannot silently overwrite the active slot.
	if hasSpec && len(spec.Env) > 0 {
		for k, v := range spec.Env {
			if strings.TrimSpace(k) != "" {
				injected[k] = v
			}
		}
	}
	if slot != "production" || a.envSlot != "" || injected["IMPULSE_ENV"] != "" {
		injected["IMPULSE_ENV"] = slot
	}

	// Fetch bindings and report/warn cleanly on server-side proxied / STS-only credentials.
	bindingsResp, err := c.ListBindings(a.ctx)
	if err != nil {
		return err
	}
	if lightweightNonProd && hasSpec && len(spec.Bindings) > 0 {
		storageBindings := map[string]bool{}
		for _, b := range bindingsResp.Items {
			if isStorageBindingType(b.ServiceType) {
				storageBindings[b.Name] = true
			}
		}
		spec.Bindings = applySlotBindingPrefixes(spec.Bindings, slot, storageBindings)
	}
	var relevantBindings []compute.Binding
	if hasSpec && len(spec.Bindings) > 0 {
		byName := make(map[string]compute.Binding, len(bindingsResp.Items))
		for _, b := range bindingsResp.Items {
			byName[b.Name] = b
		}
		for _, ref := range spec.Bindings {
			if b, ok := byName[ref.Binding]; ok {
				relevantBindings = append(relevantBindings, b)
			} else {
				a.say("warning: binding %q declared in %s was not found in this environment", ref.Binding, manifestPath)
			}
		}
	} else {
		relevantBindings = bindingsResp.Items
	}

	type bindingReport struct {
		Name           string   `json:"name"`
		ServiceType    string   `json:"service_type"`
		CredentialMode string   `json:"credential_mode"`
		EnvNames       []string `json:"env_names"`
		ServerSideOnly bool     `json:"server_side_only"`
	}
	reports := make([]bindingReport, 0, len(relevantBindings))
	for _, b := range relevantBindings {
		serverSide := b.CredentialMode == "proxied" || b.CredentialMode == "per_workload"
		reports = append(reports, bindingReport{
			Name:           b.Name,
			ServiceType:    b.ServiceType,
			CredentialMode: b.CredentialMode,
			EnvNames:       orEmpty(b.EnvNames),
			ServerSideOnly: serverSide,
		})
		if serverSide {
			a.say("warning: binding %q (%s) uses %s credentials (%s); credentials are issued server-side and require a tunnel or impulse dev token for local access",
				b.Name, b.ServiceType, b.CredentialMode, or(strings.Join(b.EnvNames, ", "), "none"))
		} else if len(b.EnvNames) > 0 {
			a.say("binding %s (%s): %s", b.Name, b.ServiceType, strings.Join(b.EnvNames, ", "))
		}
	}

	keys := make([]string, 0, len(injected))
	for k := range injected {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var secretKeyList []string
	for k := range secretNames {
		secretKeyList = append(secretKeyList, k)
	}
	sort.Strings(secretKeyList)
	if len(secretKeyList) > 0 {
		a.say("note: %d secret(s) (%s) are stored server-side and not injected locally", len(secretKeyList), strings.Join(secretKeyList, ", "))
	}

	if *dryRun {
		if a.json {
			return a.printJSON(map[string]any{
				"service":        serviceName,
				"target_service": targetService,
				"environment":    slot,
				"scope":          or(targetScope, "environment"),
				"keys":           orEmpty(keys),
				"secrets":        orEmpty(secretKeyList),
				"bindings":       orEmpty(reports),
				"command":        orEmpty(cmdArgs),
			})
		}
		if len(keys) == 0 {
			fmt.Fprintln(a.out(), "Injected env keys: (none)")
		} else {
			fmt.Fprintln(a.out(), "Injected env keys:")
			for _, k := range keys {
				fmt.Fprintf(a.out(), "  %s\n", k)
			}
		}
		if len(reports) > 0 {
			fmt.Fprintln(a.out(), "Bindings:")
			for _, r := range reports {
				fmt.Fprintf(a.out(), "  %s (%s, %s): %s\n", r.Name, r.ServiceType, or(r.CredentialMode, "-"), or(strings.Join(r.EnvNames, ", "), "-"))
			}
		}
		if len(cmdArgs) > 0 {
			fmt.Fprintf(a.out(), "Command: %s\n", strings.Join(cmdArgs, " "))
		}
		return nil
	}

	if *printKeys {
		if len(keys) == 0 {
			a.say("Injected env keys: (none)")
		} else {
			a.say("Injected env keys: %s", strings.Join(keys, ", "))
		}
	}

	// Build child environment strictly in memory; never write any .env file.
	cmd := exec.CommandContext(a.ctx, cmdArgs[0], cmdArgs[1:]...)
	cmd.Env = mergeEnv(os.Environ(), injected)
	cmd.Stdin = a.env.Stdin
	cmd.Stdout = a.env.Stdout
	cmd.Stderr = a.env.Stderr

	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return &passthrough{code: exitErr.ExitCode()}
		}
		return err
	}
	return nil
}

// mergeEnv returns a copy of base with overrides applied in memory, replacing
// any existing entries with the same key.
func mergeEnv(base []string, overrides map[string]string) []string {
	out := make([]string, 0, len(base)+len(overrides))
	seen := make(map[string]int, len(base))
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if ok {
			if idx, exists := seen[k]; exists {
				out[idx] = kv
				continue
			}
			seen[k] = len(out)
		}
		out = append(out, kv)
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		entry := k + "=" + overrides[k]
		if idx, exists := seen[k]; exists {
			out[idx] = entry
		} else {
			seen[k] = len(out)
			out = append(out, entry)
		}
	}
	return out
}
