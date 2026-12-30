package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/manifest"
)

// effectiveEnvSlot returns the validated target environment slot from --env,
// IMPULSE_ENV, or the default "production".
func (a *app) effectiveEnvSlot() (string, error) {
	slot := or(a.envSlot, a.env.Getenv("IMPULSE_ENV"))
	if slot == "" {
		return "production", nil
	}
	if !manifest.ValidEnvironmentSlot(slot) {
		return "", usagef("invalid --env slot %q (must match ^[a-z][a-z0-9-]{0,31}$)", slot)
	}
	return slot, nil
}

// isStorageBindingType reports whether a Compute binding service_type is an
// Objects storage binding that supports key prefix scoping.
func isStorageBindingType(serviceType string) bool {
	switch strings.ToLower(strings.TrimSpace(serviceType)) {
	case "storage", "objects", "s3":
		return true
	default:
		return false
	}
}

// resolveStorageBindings queries Compute bindings and returns the set of
// binding names backed by Objects storage.
func (a *app) resolveStorageBindings(c *compute.Client) map[string]bool {
	out := map[string]bool{}
	if c == nil {
		return out
	}
	resp, err := c.ListBindings(a.ctx)
	if err != nil || resp == nil {
		return out
	}
	for _, b := range resp.Items {
		if isStorageBindingType(b.ServiceType) {
			out[b.Name] = true
		}
	}
	return out
}

// applySlotBindingPrefixes scopes Objects storage manifest bindings under
// env/<slot>/... for lightweight non-production environment slots. Non-storage
// bindings (Postgres, Cache, Auth, Search, etc.) are never given a Prefix.
func applySlotBindingPrefixes(specs []manifest.BindingSpec, slot string, storageBindings map[string]bool) []manifest.BindingSpec {
	if len(specs) == 0 {
		return specs
	}
	slotPrefix := "env/" + slot + "/"
	out := make([]manifest.BindingSpec, len(specs))
	for i, b := range specs {
		cp := b
		isStorage := storageBindings[b.Binding] || b.Prefix != "" || len(b.Prefixes) > 0
		if isStorage {
			if b.Prefix != "" || len(b.Prefixes) == 0 {
				cp.Prefix = prependSlotPrefix(b.Prefix, slotPrefix)
			}
			if len(b.Prefixes) > 0 {
				cp.Prefixes = make([]string, len(b.Prefixes))
				for j, p := range b.Prefixes {
					cp.Prefixes[j] = prependSlotPrefix(p, slotPrefix)
				}
			}
		}
		out[i] = cp
	}
	return out
}

// resolveSlotIsolation determines whether a non-production slot should use
// lightweight isolation (<service>-<slot>). It fails closed to lightweight even
// when impulse.yaml declares isolation: dedicated unless either --dedicated was
// explicitly passed OR the Platform API confirms isolation == "dedicated" with
// a non-empty run_service_id.
func (a *app) resolveSlotIsolation(slot string, manifestWantsDedicated, explicitDedicated bool) bool {
	if slot == "production" {
		return false
	}
	if explicitDedicated {
		return false
	}
	if !manifestWantsDedicated {
		return true
	}
	if pc, pt, hasPlatform, err := a.tryPlatformClient(); hasPlatform && err == nil && pc != nil {
		if pid, err := a.resolveProjectID(pc, pt); err == nil {
			if env, err := pc.GetEnvironment(a.ctx, pid, slot); err == nil && env != nil {
				if env.Isolation == manifest.IsolationDedicated && env.RunServiceID != nil && strings.TrimSpace(*env.RunServiceID) != "" {
					return false
				}
			}
		}
	}
	a.say("warning: manifest declares isolation: dedicated for slot %q, but Platform did not confirm a dedicated run_service_id; defaulting fail-closed to lightweight slot isolation (pass --dedicated to override)", slot)
	return true
}

func prependSlotPrefix(existing, slotPrefix string) string {
	trimmed := strings.TrimPrefix(existing, "/")
	if trimmed == "" {
		return slotPrefix
	}
	if strings.HasPrefix(trimmed, slotPrefix) {
		return trimmed
	}
	return slotPrefix + trimmed
}

// mapSlotServiceName returns the Compute service name for a slot:
// lightweight non-production slots map to <service>-<slot>, while production
// and dedicated slots keep <service>.
func mapSlotServiceName(serviceName, slot string, lightweightNonProd, fromManifest bool) string {
	if !lightweightNonProd || serviceName == "" {
		return serviceName
	}
	suffix := "-" + slot
	if !fromManifest && strings.HasSuffix(serviceName, suffix) {
		return serviceName
	}
	return serviceName + suffix
}

// loadManifest loads an explicit manifest file, or auto-discovers impulse.yaml /
// impulse.yml in dir (falling back to ".") unless noManifest is true.
func loadManifest(dir, explicitFile string, noManifest bool) (*manifest.Manifest, string, error) {
	if explicitFile != "" {
		m, err := manifest.ParseFile(explicitFile)
		if err != nil {
			return nil, "", usagef("%v", err)
		}
		return m, explicitFile, nil
	}
	if noManifest {
		return nil, "", nil
	}
	candidates := []string{dir}
	if dir != "." && dir != "" {
		candidates = append(candidates, ".")
	}
	for _, d := range candidates {
		if d == "" {
			d = "."
		}
		st, err := os.Stat(d)
		if err != nil || !st.IsDir() {
			continue
		}
		p, err := manifest.Discover(d)
		if err != nil {
			return nil, "", usagef("%v", err)
		}
		if p != "" {
			m, err := manifest.ParseFile(p)
			if err != nil {
				return nil, "", usagef("%v", err)
			}
			return m, p, nil
		}
	}
	return nil, "", nil
}

// deploy packs a directory (or takes an archive or an executable), uploads
// it, deploys it, follows its build and waits until it serves (C6-02 §4);
// or deploys a branch or a commit of the service's git source (--git,
// C6-06), uploading nothing.
func (a *app) deploy(args []string) error {
	fs := a.flags("deploy")
	a.envFlag(fs, "environment slot to deploy to (default IMPULSE_ENV or production)")
	dedicated := fs.Bool("dedicated", false, "confirm deploying to a dedicated non-production environment (drops -<slot> service suffix)")
	service := fs.String("service", "", "the service to deploy (or from impulse.yaml when it defines one)")
	deploySlot := fs.String("slot", "production", "target built-in deployment slot: production or staging")
	create := fs.Bool("create", false, "create the service when it does not exist")
	file := fs.String("file", "", "path to impulse.yaml (auto-discovered if present)")
	fs.StringVar(file, "f", "", "shorthand for --file")
	noManifest := fs.Bool("no-manifest", false, "ignore any impulse.yaml in the directory")
	builder := fs.String("builder", "", "auto (the default), node, deno, dockerfile or binary")
	dockerfile := fs.String("dockerfile", "", "the Dockerfile's path in the source")
	root := fs.String("root", "", "the source's root within the upload")
	gitRef := fs.String("git", "", "deploy a branch, or a full commit ID, of the service's git source (its remote or GitHub repository): nothing is uploaded")
	message := fs.String("message", "", "a note kept with the deployment")
	noWait := fs.Bool("no-wait", false, "answer once the deployment is accepted")
	timeout := fs.Duration("timeout", 30*time.Minute, "how long to wait for it to serve")
	dryRun := fs.Bool("dry-run", false, "list what would be uploaded, and stop")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *file != "" && *noManifest {
		return usagef("--file and --no-manifest cannot be used together")
	}
	if *deploySlot != "production" && *deploySlot != "staging" {
		return usagef("--slot must be production or staging")
	}

	slot, err := a.effectiveEnvSlot()
	if err != nil {
		return err
	}

	discoverDir := "."
	if *gitRef == "" && len(pos) == 1 {
		discoverDir = pos[0]
	}
	m, manifestPath, err := loadManifest(discoverDir, *file, *noManifest)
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
		} else if !*dryRun {
			return usagef("multiple services in %s (%s): pass --service to choose one", manifestPath, strings.Join(m.ServiceNames(), ", "))
		}
	}

	targetService := mapSlotServiceName(serviceName, slot, lightweightNonProd, hasSpec)

	if *gitRef != "" {
		switch {
		case len(pos) > 0:
			return usagef("--git deploys the service's git source: it takes no path")
		case *create || *builder != "" || *dockerfile != "" || *root != "" || *dryRun:
			return usagef("--git deploys what the service's source says: --create, --builder, --dockerfile, --root and --dry-run are an upload's")
		case targetService == "":
			return usagef("--service names the service to deploy")
		}
		c, _, err := a.client()
		if err != nil {
			return err
		}
		if lightweightNonProd && hasSpec && len(spec.Bindings) > 0 {
			spec.Bindings = applySlotBindingPrefixes(spec.Bindings, slot, a.resolveStorageBindings(c))
		}
		if slot != "production" {
			a.say("Target environment slot %s (service %s).", slot, targetService)
		}
		if hasSpec {
			if err := a.reconcileService(c, targetService, spec, manifestPath); err != nil {
				return err
			}
			if err := a.applyManifestEnv(c, targetService, spec); err != nil {
				return err
			}
		}
		body := compute.DeploymentCreate{Source: compute.Source{Git: &compute.SourceGitGit{Ref: *gitRef}}, Trigger: compute.Ptr("cli")}
		if *deploySlot == "staging" {
			body.Slot = compute.Ptr("staging")
		}
		if *message != "" {
			body.Message = message
		}
		return a.startDeployment(c, targetService, body, *noWait, *timeout)
	}
	if len(pos) > 1 {
		return usagef("deploy takes one path (a directory, an archive or an executable)")
	}
	path := "."
	if len(pos) == 1 {
		path = pos[0]
	}
	if targetService == "" && !*dryRun {
		return usagef("--service names the service to deploy")
	}

	effectiveBuilder := *builder
	if effectiveBuilder == "" && hasSpec && spec.Builder != "" {
		effectiveBuilder = spec.Builder
	}
	effectiveDockerfile := *dockerfile
	if effectiveDockerfile == "" && hasSpec && spec.Dockerfile != "" {
		effectiveDockerfile = spec.Dockerfile
	}
	effectiveRoot := *root
	if effectiveRoot == "" && hasSpec && spec.Root != "" {
		effectiveRoot = spec.Root
	}

	opts := packOptions{home: a.env.Getenv("HOME")}
	if dir, err := a.configDir(); err == nil {
		opts.exclude = append(opts.exclude, dir)
	}
	pk, err := pack(a.ctx, path, opts)
	if err != nil {
		return err
	}
	defer pk.close()
	for _, l := range pk.outside {
		a.say("warning: %s is a symlink that leads outside %s", l, path)
	}
	for _, s := range pk.submodules {
		a.say("warning: the submodule %s is left out (deploy it as part of an archive to include it)", s)
	}
	if *dryRun {
		if a.json {
			return a.printJSON(map[string]any{"files": pk.files, "size_bytes": pk.size, "sha256": pk.sha256, "environment": slot, "service": targetService})
		}
		for _, f := range pk.files {
			fmt.Fprintln(a.out(), f)
		}
		a.say("%s: %d bytes, sha256 %s", describePack(pk), pk.size, pk.sha256)
		return nil
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	if lightweightNonProd && hasSpec && len(spec.Bindings) > 0 {
		spec.Bindings = applySlotBindingPrefixes(spec.Bindings, slot, a.resolveStorageBindings(c))
	}
	if slot != "production" {
		a.say("Target environment slot %s (service %s).", slot, targetService)
	}
	if _, err := c.GetService(a.ctx, targetService); err != nil {
		var e *compute.Error
		if !errors.As(err, &e) || e.Status != 404 {
			return err
		}
		if !*create {
			return exitWith(exitNotFound, "no service %q: create it with %s services create %s, or deploy with --create", targetService, a.prog(), targetService)
		}
		sc := buildServiceCreate(targetService, spec, hasSpec)
		if _, err := c.CreateService(a.ctx, sc); err != nil {
			return err
		}
		a.say("Created service %s.", targetService)
	} else if hasSpec {
		if err := a.reconcileService(c, targetService, spec, manifestPath); err != nil {
			return err
		}
	}
	if hasSpec {
		if err := a.applyManifestEnv(c, targetService, spec); err != nil {
			return err
		}
	}
	a.say("Uploading %s: %d bytes, sha256 %s…", describePack(pk), pk.size, pk.sha256)
	up, err := c.Upload(a.ctx, pk.file, pk.size, pk.sha256, pk.contentType)
	if err != nil {
		return err
	}
	src := compute.Source{Upload: compute.Ptr(up.ID)}
	if effectiveBuilder != "" {
		src.Builder = compute.Ptr(effectiveBuilder)
	}
	if effectiveDockerfile != "" {
		src.DockerfilePath = compute.Ptr(effectiveDockerfile)
	}
	if effectiveRoot != "" {
		src.Root = compute.Ptr(effectiveRoot)
	}
	body := compute.DeploymentCreate{Source: src, Trigger: compute.Ptr("cli")}
	if *deploySlot == "staging" {
		body.Slot = compute.Ptr("staging")
	}
	if *message != "" {
		body.Message = message
	}
	return a.startDeployment(c, targetService, body, *noWait, *timeout)
}

func buildServiceCreate(name string, spec manifest.ServiceSpec, hasSpec bool) compute.ServiceCreate {
	sc := compute.ServiceCreate{Name: name}
	if !hasSpec {
		return sc
	}
	sc.Kind = compute.Ptr(spec.ComputeKind())
	if spec.Port != nil || spec.Command != "" {
		rt := &compute.Runtime{}
		if spec.Port != nil {
			rt.Port = compute.Ptr(*spec.Port)
		}
		if spec.Command != "" {
			rt.Command = []string{"sh", "-c", spec.Command}
		}
		sc.Runtime = rt
	}
	if spec.HealthCheck != nil {
		hc := &compute.ServiceCreateHealthCheck{}
		if spec.HealthCheck.Path != "" {
			hc.Path = compute.Ptr(spec.HealthCheck.Path)
		}
		if spec.HealthCheck.TimeoutSeconds != nil {
			hc.TimeoutSeconds = compute.Ptr(*spec.HealthCheck.TimeoutSeconds)
		}
		sc.HealthCheck = hc
	}
	if spec.Scaling != nil {
		sc.Scaling = &compute.Scaling{
			MinInstances: spec.Scaling.Min,
			MaxInstances: spec.Scaling.Max,
		}
	}
	if len(spec.Bindings) > 0 {
		sc.Bindings = manifest.ToBindingRefs(spec.Bindings)
	}
	if spec.FirewallPolicy != "" {
		sc.FirewallPolicy = compute.Ptr(spec.FirewallPolicy)
	}
	return sc
}

func buildServiceUpdate(spec manifest.ServiceSpec) (compute.ServiceUpdate, bool) {
	var upd compute.ServiceUpdate
	changed := false
	if spec.Bindings != nil {
		refs := manifest.ToBindingRefs(spec.Bindings)
		upd.Bindings = &refs
		changed = true
	}
	if spec.FirewallPolicy != "" {
		upd.FirewallPolicy = compute.Ptr(spec.FirewallPolicy)
		changed = true
	}
	if spec.Scaling != nil {
		upd.Scaling = &compute.Scaling{
			MinInstances: spec.Scaling.Min,
			MaxInstances: spec.Scaling.Max,
		}
		changed = true
	}
	if spec.HealthCheck != nil {
		hc := &compute.ServiceUpdateHealthCheck{}
		if spec.HealthCheck.Path != "" {
			hc.Path = compute.Ptr(spec.HealthCheck.Path)
		}
		if spec.HealthCheck.TimeoutSeconds != nil {
			hc.TimeoutSeconds = compute.Ptr(*spec.HealthCheck.TimeoutSeconds)
		}
		upd.HealthCheck = hc
		changed = true
	}
	if spec.Port != nil || spec.Command != "" {
		rt := &compute.Runtime{}
		if spec.Port != nil {
			rt.Port = compute.Ptr(*spec.Port)
		}
		if spec.Command != "" {
			rt.Command = []string{"sh", "-c", spec.Command}
		}
		upd.Runtime = rt
		changed = true
	}
	return upd, changed
}

func (a *app) reconcileService(c *compute.Client, serviceName string, spec manifest.ServiceSpec, manifestPath string) error {
	upd, changed := buildServiceUpdate(spec)
	if !changed {
		return nil
	}
	if _, err := c.UpdateService(a.ctx, serviceName, nil, upd); err != nil {
		return err
	}
	a.say("Reconciled service %s from %s.", serviceName, manifestPath)
	return nil
}

func (a *app) applyManifestEnv(c *compute.Client, serviceName string, spec manifest.ServiceSpec) error {
	if len(spec.Env) == 0 {
		return nil
	}
	keys := make([]string, 0, len(spec.Env))
	for k := range spec.Env {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		if _, err := c.SetEnvVar(a.ctx, k, &compute.SetEnvVarParams{Scope: compute.Ptr(serviceName)}, compute.SetEnvVarRequest{Value: spec.Env[k]}); err != nil {
			return err
		}
	}
	return nil
}

// startDeployment makes a deployment, then answers it or follows it.
func (a *app) startDeployment(c *compute.Client, service string, body compute.DeploymentCreate, noWait bool, timeout time.Duration) error {
	op, err := c.CreateDeployment(a.ctx, service, body)
	if err != nil {
		return err
	}
	if op.ResourceID == nil {
		return fmt.Errorf("the deployment's operation %s names no deployment", op.ID)
	}
	dpl := str(op.ResourceID)
	if noWait {
		if a.json {
			return a.printJSON(map[string]any{"deployment": dpl, "operation": op})
		}
		fmt.Fprintln(a.out(), dpl)
		a.say("Deploying %s as %s; wait for it with impulse-compute operations wait %s", service, dpl, op.ID)
		return nil
	}
	if body.Source.Git != nil {
		if d, err := c.GetDeployment(a.ctx, service, dpl); err == nil && d.Git != nil && d.Git.CommitSha != nil {
			commit := *d.Git.CommitSha
			if len(commit) > 12 {
				commit = commit[:12]
			}
			a.say("Deploying %s at %s as %s (operation %s).", service, commit, dpl, op.ID)
			return a.watchDeployment(c, service, dpl, op.ID, timeout)
		}
	}
	a.say("Deploying %s as %s (operation %s).", service, dpl, op.ID)
	return a.watchDeployment(c, service, dpl, op.ID, timeout)
}

// describePack says what a pack holds.
func describePack(pk *packed) string {
	if pk.temp {
		return fmt.Sprintf("%d files", len(pk.files))
	}
	return pk.file.Name()
}

// watchDeployment follows a deployment's build logs and states until its
// operation ends, then reports how it ended.
func (a *app) watchDeployment(c *compute.Client, service, dpl, opID string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(a.ctx, timeout)
	defer cancel()
	logCtx, stopLogs := context.WithCancel(ctx)
	var logs sync.WaitGroup
	followed := false
	startLogs := func(build string) {
		followed = true
		logs.Add(1)
		go func() {
			defer logs.Done()
			followLogs(logCtx, func(lastID string) (*http.Response, error) {
				p := &compute.StreamBuildLogsParams{Follow: compute.Ptr(true)}
				if lastID != "" {
					p.LastEventID = compute.Ptr(lastID)
				}
				return c.StreamBuildLogs(logCtx, build, p)
			}, a.buildLine)
		}()
	}
	state := ""
	every := 500 * time.Millisecond
	var op *compute.Operation
	for {
		d, err := c.GetDeployment(ctx, service, dpl)
		if err != nil {
			stopLogs()
			logs.Wait()
			return a.waitErr(ctx, err, opID)
		}
		if !followed && d.Build != nil {
			startLogs(*d.Build)
		}
		if d.State != state {
			state = d.State
			if a.json {
				a.event("state", map[string]any{"deployment": dpl, "state": state})
			} else {
				a.say("→ %s", state)
			}
		}
		op, err = c.GetOperation(ctx, opID)
		if err != nil {
			stopLogs()
			logs.Wait()
			return a.waitErr(ctx, err, opID)
		}
		if op.Terminal {
			break
		}
		if err := pause(ctx, every); err != nil {
			stopLogs()
			logs.Wait()
			return a.waitErr(ctx, err, opID)
		}
		every = min(2*time.Second, every*3/2)
	}
	// The build's log ends with the build; give it a moment to say so.
	done := make(chan struct{})
	go func() { logs.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		stopLogs()
		<-done
	}
	stopLogs()
	d, err := c.GetDeployment(a.ctx, service, dpl)
	if err != nil {
		return err
	}
	// It serves only when it is active: an operation that succeeded may
	// have seen its deployment overtaken, or rolled back since.
	switch {
	case d.State == "superseded":
		if a.json {
			a.event("done", map[string]any{"deployment": d, "superseded": true})
		}
		return exitWith(exitSuperseded, "%s was overtaken: a newer deployment of %s became active first", dpl, service)
	case op.State == "succeeded" && d.State == "active":
		sv, err := c.GetService(a.ctx, service)
		if err != nil {
			return err
		}
		if a.json {
			a.event("done", map[string]any{"deployment": d, "url": sv.URL})
			return nil
		}
		a.say("%s is %s.", dpl, d.State)
		if sv.URL != nil {
			fmt.Fprintln(a.out(), *sv.URL)
		}
		return nil
	}
	if a.json {
		a.event("done", map[string]any{"deployment": d, "failed": true})
	}
	return exitWith(exitFailed, "%s %s: %s %s", dpl, d.State, or(str(d.ReasonCode), str(op.ReasonCode)), str(d.Reason))
}

// waitErr reports a wait that ended before its operation: by the caller
// (Ctrl-C), by its own time (ctx's deadline), or by an error (as it is).
// Which context ended decides, never what an error unwraps to.
func (a *app) waitErr(ctx context.Context, err error, opID string) error {
	switch {
	case a.ctx.Err() != nil:
		return exitWith(exitInterrupted, "stopped waiting; it goes on: impulse-compute operations wait %s", opID)
	case ctx.Err() != nil:
		return exitWith(exitTimedOut, "stopped waiting; it goes on: impulse-compute operations wait %s", opID)
	}
	return err
}

// buildLine writes a build's log line: to stderr, as progress, or as a
// JSON Lines event.
func (a *app) buildLine(l logLine) {
	if a.json {
		a.event("log", map[string]any{"ts": l.TS, "stream": l.Stream, "line": l.Line})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	fmt.Fprintf(a.env.Stderr, "  │ %s\n", l.Line)
}
