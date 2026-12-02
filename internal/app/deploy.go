package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// deploy packs a directory (or takes an archive or an executable), uploads
// it, deploys it, follows its build and waits until it serves (C6-02 §4);
// or deploys a branch or a commit of the service's git source (--git,
// C6-06), uploading nothing.
func (a *app) deploy(args []string) error {
	fs := a.flags("deploy")
	service := fs.String("service", "", "the service to deploy (required)")
	create := fs.Bool("create", false, "create the service (http) when it does not exist")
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
	if *gitRef != "" {
		switch {
		case len(pos) > 0:
			return usagef("--git deploys the service's git source: it takes no path")
		case *create || *builder != "" || *dockerfile != "" || *root != "" || *dryRun:
			return usagef("--git deploys what the service's source says: --create, --builder, --dockerfile, --root and --dry-run are an upload's")
		case *service == "":
			return usagef("--service names the service to deploy")
		}
		c, _, err := a.client()
		if err != nil {
			return err
		}
		body := compute.DeploymentCreate{Source: compute.Source{Git: &compute.SourceGitGit{Ref: *gitRef}}, Trigger: compute.Ptr("cli")}
		if *message != "" {
			body.Message = message
		}
		return a.startDeployment(c, *service, body, *noWait, *timeout)
	}
	if len(pos) > 1 {
		return usagef("deploy takes one path (a directory, an archive or an executable)")
	}
	path := "."
	if len(pos) == 1 {
		path = pos[0]
	}
	if *service == "" && !*dryRun {
		return usagef("--service names the service to deploy")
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
			return a.printJSON(map[string]any{"files": pk.files, "size_bytes": pk.size, "sha256": pk.sha256})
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
	if _, err := c.GetService(a.ctx, *service); err != nil {
		var e *compute.Error
		if !errors.As(err, &e) || e.Status != 404 {
			return err
		}
		if !*create {
			return exitWith(exitNotFound, "no service %q: create it with impulse-compute services create %s, or deploy with --create", *service, *service)
		}
		if _, err := c.CreateService(a.ctx, compute.ServiceCreate{Name: *service}); err != nil {
			return err
		}
		a.say("Created service %s.", *service)
	}
	a.say("Uploading %s: %d bytes, sha256 %s…", describePack(pk), pk.size, pk.sha256)
	up, err := c.Upload(a.ctx, pk.file, pk.size, pk.sha256, pk.contentType)
	if err != nil {
		return err
	}
	src := compute.Source{Upload: compute.Ptr(up.ID)}
	if *builder != "" {
		src.Builder = builder
	}
	if *dockerfile != "" {
		src.DockerfilePath = dockerfile
	}
	if *root != "" {
		src.Root = root
	}
	body := compute.DeploymentCreate{Source: src, Trigger: compute.Ptr("cli")}
	if *message != "" {
		body.Message = message
	}
	return a.startDeployment(c, *service, body, *noWait, *timeout)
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
