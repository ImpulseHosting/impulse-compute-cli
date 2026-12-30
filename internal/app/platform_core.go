package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/manifest"
	"github.com/ImpulseHosting/impulse-compute-cli/internal/platform"
)

// resolveProjectID determines the active Platform project ID from --project,
// IMPULSE_PROJECT_ID, active profile, or auto-selects when the key reaches one project.
func (a *app) resolveProjectID(pc *platform.Client, pt *platformTarget) (string, error) {
	if pt.projectID != "" {
		return pt.projectID, nil
	}
	projects, err := pc.ListProjects(a.ctx)
	if err != nil {
		return "", err
	}
	switch len(projects) {
	case 0:
		return "", exitWith(exitNotFound, "no projects accessible to this Platform key")
	case 1:
		return projects[0].ID, nil
	default:
		names := make([]string, 0, len(projects))
		for _, p := range projects {
			names = append(names, fmt.Sprintf("%s (%s)", p.Slug, p.ID))
		}
		return "", usagef("multiple projects found (%s): pass --project ID, set IMPULSE_PROJECT_ID, or run %s projects use PROJECT",
			strings.Join(names, ", "), a.prog())
	}
}

// resolveProjectByRef finds a project by exact ID or slug.
func (a *app) resolveProjectByRef(pc *platform.Client, ref string) (*platform.Project, error) {
	projects, err := pc.ListProjects(a.ctx)
	if err != nil {
		return nil, err
	}
	for i := range projects {
		if projects[i].ID == ref || projects[i].Slug == ref {
			return &projects[i], nil
		}
	}
	return pc.GetProject(a.ctx, ref)
}

// resolvePlatformService selects a service within projectID. When selector is
// empty and serviceType is set, it auto-selects the sole active service of that
// type; when selector is given, it matches by ID or name (verifying serviceType
// if non-empty).
func (a *app) resolvePlatformService(pc *platform.Client, projectID, serviceType, selector string) (*platform.Service, error) {
	svcs, err := pc.ListServices(a.ctx, projectID)
	if err != nil {
		return nil, err
	}
	if selector != "" {
		for i := range svcs {
			s := &svcs[i]
			if s.ID == selector || s.Name == selector {
				if serviceType != "" && s.Type != serviceType {
					return nil, usagef("service %q is of type %q, expected %q", selector, s.Type, serviceType)
				}
				return s, nil
			}
		}
		// When no explicit serviceType was given (generic `action`), allow selecting by type name.
		if serviceType == "" {
			normalized := normalizeServiceTypeAlias(selector)
			var byType []platform.Service
			for _, s := range svcs {
				if s.Type == normalized && s.Status != "deleted" {
					byType = append(byType, s)
				}
			}
			switch len(byType) {
			case 1:
				return &byType[0], nil
			case 0:
				return nil, exitWith(exitNotFound, "no service %q in project %s", selector, projectID)
			default:
				return nil, usagef("multiple %s services in project %s (%s): pass the service ID or name",
					normalized, projectID, joinServiceNames(byType))
			}
		}
		return nil, exitWith(exitNotFound, "no %s service %q in project %s", serviceType, selector, projectID)
	}

	var matched []platform.Service
	for _, s := range svcs {
		if (serviceType == "" || s.Type == serviceType) && s.Status != "deleted" {
			matched = append(matched, s)
		}
	}
	switch len(matched) {
	case 0:
		return nil, exitWith(exitNotFound, "no %s service in project %s", or(serviceType, "active"), projectID)
	case 1:
		return &matched[0], nil
	default:
		return nil, usagef("multiple %s services in project %s (%s): pass --service ID|NAME",
			serviceType, projectID, joinServiceNames(matched))
	}
}

func normalizeServiceTypeAlias(in string) string {
	switch strings.ToLower(strings.TrimSpace(in)) {
	case "db", "pg":
		return "postgres"
	case "vault":
		return "secrets"
	case "valkey", "redis":
		return "cache"
	case "s3", "storage":
		return "objects"
	case "messages", "msg":
		return "messaging"
	default:
		return strings.ToLower(strings.TrimSpace(in))
	}
}

func joinServiceNames(svcs []platform.Service) string {
	names := make([]string, 0, len(svcs))
	for _, s := range svcs {
		names = append(names, fmt.Sprintf("%s (%s)", s.Name, s.ID))
	}
	return strings.Join(names, ", ")
}

func parseJSONObject(raw string) (map[string]any, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return map[string]any{}, nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return nil, usagef("--data must be a JSON object: %v", err)
	}
	if obj == nil {
		return map[string]any{}, nil
	}
	return obj, nil
}

func (a *app) invokeAndPrintAction(serviceType, serviceSelector, action string, body map[string]any) error {
	pc, pt, err := a.platformClient()
	if err != nil {
		return err
	}
	pid, err := a.resolveProjectID(pc, pt)
	if err != nil {
		return err
	}
	svc, err := a.resolvePlatformService(pc, pid, serviceType, serviceSelector)
	if err != nil {
		return err
	}
	res, err := pc.InvokeAction(a.ctx, pid, svc.ID, action, body)
	if err != nil {
		return err
	}
	return a.printActionResponse(svc, res)
}

func (a *app) printActionResponse(svc *platform.Service, res *platform.ActionResponse) error {
	if a.json {
		return a.printJSON(res)
	}
	status := or(res.Status, "ok")
	if svc != nil {
		fmt.Fprintf(a.out(), "%s (%s) %s: %s\n", svc.Name, svc.Type, or(res.Action, "action"), status)
	} else {
		fmt.Fprintf(a.out(), "%s: %s\n", or(res.Action, "action"), status)
	}
	if res.Message != "" {
		fmt.Fprintf(a.out(), "message: %s\n", res.Message)
	}
	if len(res.Result) > 0 {
		enc, err := json.MarshalIndent(res.Result, "", "  ")
		if err == nil {
			fmt.Fprintln(a.out(), string(enc))
		}
	}
	return nil
}

// --- projects ---------------------------------------------------------------

func (a *app) projects(args []string) error {
	return a.sub("projects", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("projects list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			projects, err := pc.ListProjects(a.ctx)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"projects": orEmpty(projects), "active_project_id": pt.projectID})
			}
			var rows [][]string
			for _, p := range projects {
				marker := ""
				if p.ID == pt.projectID || p.Slug == pt.projectID {
					marker = "*"
				}
				rows = append(rows, []string{marker, p.ID, p.Slug, p.Name, p.Status, p.OrgID})
			}
			a.table([]string{"ACTIVE", "ID", "SLUG", "NAME", "STATUS", "ORG"}, rows)
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("projects get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) > 1 {
				return usagef("projects get takes at most one project ID or slug")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			var proj *platform.Project
			if len(pos) == 1 {
				proj, err = a.resolveProjectByRef(pc, pos[0])
			} else {
				pid, rerr := a.resolveProjectID(pc, pt)
				if rerr != nil {
					return rerr
				}
				proj, err = pc.GetProject(a.ctx, pid)
			}
			if err != nil {
				return err
			}
			svcs, svcErr := pc.ListServices(a.ctx, proj.ID)
			if a.json {
				out := map[string]any{"project": proj}
				if svcErr == nil {
					out["services"] = orEmpty(svcs)
				}
				return a.printJSON(out)
			}
			fmt.Fprintf(a.out(), "%s (%s)\n", proj.Name, proj.ID)
			fmt.Fprintf(a.out(), "slug:   %s\norg:    %s\nstatus: %s\n", proj.Slug, proj.OrgID, proj.Status)
			if svcErr == nil {
				fmt.Fprintf(a.out(), "services: %d\n", len(svcs))
			}
			return nil
		},
		"use": func(args []string) error {
			fs := a.flags("projects use")
			a.envFlag(fs, "default environment slot to store on the profile")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("projects use takes a project ID or slug")
			}
			if a.envSlot != "" && !manifest.ValidEnvironmentSlot(a.envSlot) {
				return usagef("invalid --env slot %q", a.envSlot)
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			proj, err := a.resolveProjectByRef(pc, pos[0])
			if err != nil {
				return err
			}
			cfg, dir, err := a.loadConfig()
			if err != nil {
				return err
			}
			name := a.activeProfileName(cfg)
			p := cfg.Profiles[name]
			if p.PlatformAPIURL == "" && pt.apiURL != "" {
				p.PlatformAPIURL = pt.apiURL
			}
			p.ProjectID = proj.ID
			p.OrgID = proj.OrgID
			if a.envSlot != "" {
				p.Environment.Slot = a.envSlot
			}
			cfg.Profiles[name] = p
			if cfg.Default == "" {
				cfg.Default = name
			}
			if err := saveConfig(dir, cfg); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{
					"profile":     name,
					"project":     proj,
					"environment": or(p.Environment.Slot, "production"),
				})
			}
			fmt.Fprintf(a.out(), "Active project set to %s (%s) in profile %q.\n", proj.Slug, proj.ID, name)
			return nil
		},
	})
}

// --- status -----------------------------------------------------------------

func (a *app) statusCmd(args []string) error {
	fs := a.flags("status")
	a.envFlag(fs, "environment slot to display")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	pc, pt, hasPlatform, platErr := a.tryPlatformClient()
	cc, _, computeErr := a.client()

	if !hasPlatform && computeErr != nil {
		return usagef("no credentials configured: set IMPULSE_PLATFORM_API_KEY / COMPUTE_API_KEY, or run %s login", a.prog())
	}
	if hasPlatform && platErr != nil {
		return platErr
	}

	out := map[string]any{
		"cloudshell":       a.isCloudShell(),
		"environment_slot": or(a.envSlot, or(a.env.Getenv("IMPULSE_ENV"), "production")),
	}
	var (
		proj         *platform.Project
		envs         []platform.Environment
		svcs         []platform.Service
		computeEnv   *compute.Environment
		computeSvcs  []compute.Service
		envsDegraded bool
	)

	if hasPlatform {
		if pt.envSlot != "" {
			out["environment_slot"] = pt.envSlot
		}
		pid, err := a.resolveProjectID(pc, pt)
		if err != nil {
			return err
		}
		proj, err = pc.GetProject(a.ctx, pid)
		if err != nil {
			return err
		}
		svcs, err = pc.ListServices(a.ctx, pid)
		if err != nil {
			return err
		}
		var envErr error
		envs, envErr = pc.ListEnvironments(a.ctx, pid)
		if envErr != nil {
			var pe *platform.Error
			if errors.As(envErr, &pe) && (pe.Status == 404 || pe.Status == 501) {
				envsDegraded = true
			} else {
				return envErr
			}
		}
		out["project"] = proj
		out["services"] = orEmpty(svcs)
		if !envsDegraded {
			out["environments"] = orEmpty(envs)
		}
	}

	if computeErr == nil && cc != nil {
		if ce, err := cc.GetEnvironment(a.ctx); err == nil {
			computeEnv = ce
			if page, err := cc.ListServices(a.ctx, nil); err == nil {
				computeSvcs = page.Items
			}
			out["compute"] = map[string]any{
				"environment": computeEnv,
				"services":    orEmpty(computeSvcs),
			}
		}
	}

	if a.json {
		return a.printJSON(out)
	}

	if a.isCloudShell() {
		fmt.Fprintln(a.out(), "Mode: CloudShell (pre-wired session tokens, zero standing passwords)")
	}
	if proj != nil {
		fmt.Fprintf(a.out(), "Project: %s (%s) [%s]  slot=%s\n", proj.Name, proj.ID, proj.Status, out["environment_slot"])
	}
	if len(envs) > 0 {
		fmt.Fprintln(a.out(), "\nEnvironments:")
		var rows [][]string
		for _, e := range envs {
			rows = append(rows, []string{e.Slug, or(e.Kind, "-"), or(e.Isolation, "-"), or(e.GitBranch, "-"), or(e.Status, "-")})
		}
		a.table([]string{"SLOT", "KIND", "ISOLATION", "BRANCH", "STATUS"}, rows)
	}
	if len(svcs) > 0 {
		fmt.Fprintln(a.out(), "\nServices:")
		var rows [][]string
		for _, s := range svcs {
			rows = append(rows, []string{s.Name, s.Type, s.Plan, s.Status, or(s.Endpoint, "-")})
		}
		a.table([]string{"NAME", "TYPE", "PLAN", "STATUS", "ENDPOINT"}, rows)
	}
	if computeEnv != nil {
		fmt.Fprintf(a.out(), "\nCompute: %s (%s) region=%s plan=%s services=%d\n",
			computeEnv.Name, computeEnv.ID, computeEnv.Region, or(computeEnv.Plan, "none"), len(computeSvcs))
	}
	return nil
}

// --- environments (alias: envs) ---------------------------------------------

func (a *app) environmentsCmd(args []string) error {
	return a.sub("environments", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("environments list")
			if _, err := parse(fs, args); err != nil {
				return err
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			envs, err := pc.ListEnvironments(a.ctx, pid)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"project_id": pid, "environments": orEmpty(envs)})
			}
			var rows [][]string
			for _, e := range envs {
				rows = append(rows, []string{e.Slug, or(e.Kind, "-"), or(e.Isolation, "-"), or(e.GitBranch, "-"), or(e.Status, "-"), or(e.CreatedAt, "-")})
			}
			a.table([]string{"SLOT", "KIND", "ISOLATION", "BRANCH", "STATUS", "CREATED"}, rows)
			return nil
		},
		"get": func(args []string) error {
			fs := a.flags("environments get")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("environments get takes an environment slot slug")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			env, err := pc.GetEnvironment(a.ctx, pid, pos[0])
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(env)
			}
			fmt.Fprintf(a.out(), "%s (%s): status=%s kind=%s isolation=%s\n", env.Slug, env.ID, or(env.Status, "-"), or(env.Kind, "-"), or(env.Isolation, "-"))
			if env.GitBranch != "" {
				fmt.Fprintf(a.out(), "git_branch:       %s\n", env.GitBranch)
			}
			if env.RequireApproval {
				fmt.Fprintf(a.out(), "require_approval: true\n")
			}
			if env.ExpiresAt != "" {
				fmt.Fprintf(a.out(), "expires_at:       %s\n", env.ExpiresAt)
			}
			if len(env.Resources) > 0 {
				fmt.Fprintln(a.out(), "resources:")
				for _, res := range env.Resources {
					fmt.Fprintf(a.out(), "  - %s (%s): mode=%s ref=%s status=%s\n", res.ServiceType, res.SourceServiceID, res.Mode, or(res.ExternalRef, "-"), res.Status)
				}
			}
			return nil
		},
		"create": func(args []string) error {
			fs := a.flags("environments create")
			kindFlag := fs.String("kind", "", "slot kind: staging, dev, preview, or custom (inferred from slug when omitted)")
			isolation := fs.String("isolation", "lightweight", "slot isolation mode: lightweight or dedicated")
			branch := fs.String("branch", "", "git branch associated with this slot")
			branchFrom := fs.String("branch-from", "", "source environment slot to branch the database from (e.g. production)")
			branchDB := fs.Bool("branch-database", false, "branch the Postgres database for this slot")
			requireApproval := fs.Bool("require-approval", false, "require two-person approval for promotions into this slot")
			prNumber := fs.Int("pr", 0, "optional pull request number for preview slots")
			ttlHours := fs.Int("ttl-hours", 0, "optional time-to-live in hours for ephemeral slots")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("environments create takes an environment slot slug")
			}
			slot := pos[0]
			if !manifest.ValidEnvironmentSlot(slot) {
				return usagef("invalid environment slot %q (must match ^[a-z][a-z0-9-]{0,31}$)", slot)
			}
			if *isolation != manifest.IsolationLightweight && *isolation != manifest.IsolationDedicated {
				return usagef("--isolation must be lightweight or dedicated")
			}
			if *ttlHours < 0 {
				return usagef("--ttl-hours must be >= 0")
			}
			if *prNumber < 0 {
				return usagef("--pr must be >= 0")
			}
			kind := strings.ToLower(strings.TrimSpace(*kindFlag))
			if kind == "" {
				kind = inferEnvironmentKind(slot)
			}
			switch kind {
			case "staging", "dev", "preview", "custom":
			default:
				return usagef("--kind must be staging, dev, preview, or custom")
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			req := platform.CreateEnvironmentRequest{
				Slug:              slot,
				Kind:              kind,
				Isolation:         *isolation,
				SourceEnvironment: *branchFrom,
				BranchDatabase:    *branchDB || *branchFrom != "",
				RequireApproval:   *requireApproval,
				GitBranch:         *branch,
			}
			if *ttlHours > 0 {
				v := *ttlHours
				req.TTLHours = &v
			}
			if *prNumber > 0 {
				v := *prNumber
				req.PRNumber = &v
			}
			env, err := pc.CreateEnvironment(a.ctx, pid, req)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(env)
			}
			fmt.Fprintf(a.out(), "Created environment %s (%s), kind=%s, isolation=%s, status=%s.\n", env.Slug, env.ID, or(env.Kind, kind), or(env.Isolation, *isolation), or(env.Status, "ready"))
			return nil
		},
		"delete": func(args []string) error {
			fs := a.flags("environments delete")
			yes := fs.Bool("yes", false, "confirm deleting this environment slot")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("environments delete takes an environment slot slug")
			}
			slot := pos[0]
			if slot == "production" {
				return usagef("refusing to delete the production environment slot")
			}
			if !*yes {
				return usagef("pass --yes to confirm deleting environment %q", slot)
			}
			pc, pt, err := a.platformClient()
			if err != nil {
				return err
			}
			pid, err := a.resolveProjectID(pc, pt)
			if err != nil {
				return err
			}
			if err := pc.DeleteEnvironment(a.ctx, pid, slot); err != nil {
				return err
			}
			if a.json {
				return a.printJSON(map[string]any{"deleted": true, "slot": slot, "project_id": pid})
			}
			fmt.Fprintf(a.out(), "Deleted environment %s.\n", slot)
			return nil
		},
	})
}

// --- promote ----------------------------------------------------------------

func (a *app) promoteCmd(args []string) error {
	fs := a.flags("promote")
	a.envFlag(fs, "target environment slot for --approve or --reject (default production)")
	service := fs.String("service", "", "promote only this service name")
	deployment := fs.String("deployment", "", "specific deployment ID to promote")
	dryRun := fs.Bool("dry-run", false, "preview the promotion diff without changing the target slot")
	message := fs.String("message", "", "note attached to the promotion, approval or rejection")
	approveID := fs.String("approve", "", "approve a pending promotion by ID")
	rejectID := fs.String("reject", "", "reject a pending promotion by ID")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *approveID != "" && *rejectID != "" {
		return usagef("--approve and --reject cannot be used together")
	}

	pc, pt, err := a.platformClient()
	if err != nil {
		return err
	}
	pid, err := a.resolveProjectID(pc, pt)
	if err != nil {
		return err
	}

	if *approveID != "" {
		if len(pos) != 0 {
			return usagef("--approve takes no FROM TO arguments")
		}
		targetEnv := or(a.envSlot, or(a.env.Getenv("IMPULSE_ENV"), "production"))
		prm, err := pc.ApprovePromotion(a.ctx, pid, targetEnv, *approveID, *message)
		if err != nil {
			return err
		}
		return a.printPromotion(prm)
	}
	if *rejectID != "" {
		if len(pos) != 0 {
			return usagef("--reject takes no FROM TO arguments")
		}
		targetEnv := or(a.envSlot, or(a.env.Getenv("IMPULSE_ENV"), "production"))
		prm, err := pc.RejectPromotion(a.ctx, pid, targetEnv, *rejectID, *message)
		if err != nil {
			return err
		}
		return a.printPromotion(prm)
	}

	if len(pos) != 2 {
		return usagef("usage: %s promote FROM TO [--service NAME] [--deployment ID] [--dry-run] [--message TEXT]", a.prog())
	}
	from, to := pos[0], pos[1]
	if !manifest.ValidEnvironmentSlot(from) {
		return usagef("invalid source environment slot %q", from)
	}
	if !manifest.ValidEnvironmentSlot(to) {
		return usagef("invalid target environment slot %q", to)
	}
	if from == to {
		return usagef("source and target environment slots must differ (%q)", from)
	}

	prm, err := pc.PromoteEnvironment(a.ctx, pid, to, platform.PromoteEnvironmentRequest{
		SourceEnvironment: from,
		Service:           *service,
		DeploymentID:      *deployment,
		DryRun:            *dryRun,
		Message:           *message,
	})
	if err != nil {
		return err
	}
	return a.printPromotion(prm)
}

func inferEnvironmentKind(slot string) string {
	switch {
	case slot == "staging":
		return "staging"
	case slot == "dev":
		return "dev"
	case slot == "preview" || strings.HasPrefix(slot, "pr-"):
		return "preview"
	default:
		return "custom"
	}
}

func (a *app) printPromotion(prm *platform.Promotion) error {
	if a.json {
		return a.printJSON(prm)
	}
	prefix := "Promotion"
	if prm.DryRun {
		prefix = "Promotion dry-run"
	}
	src := prm.SourceEnvironmentID
	if prm.SourceEnvironment != nil && prm.SourceEnvironment.Slug != "" {
		src = prm.SourceEnvironment.Slug
	}
	tgt := prm.TargetEnvironmentID
	if prm.TargetEnvironment != nil && prm.TargetEnvironment.Slug != "" {
		tgt = prm.TargetEnvironment.Slug
	}
	if prm.ID != "" {
		fmt.Fprintf(a.out(), "%s %s: %s -> %s [%s]\n", prefix, prm.ID, or(src, "-"), or(tgt, "-"), or(prm.Status, "unknown"))
	} else {
		fmt.Fprintf(a.out(), "%s: %s -> %s [%s]\n", prefix, or(src, "-"), or(tgt, "-"), or(prm.Status, "unknown"))
	}
	if prm.ServiceName != "" {
		fmt.Fprintf(a.out(), "service:  %s\n", prm.ServiceName)
	}
	if prm.ArtifactRef != "" {
		fmt.Fprintf(a.out(), "artifact: %s\n", prm.ArtifactRef)
	}
	if prm.Message != "" {
		fmt.Fprintf(a.out(), "message:  %s\n", prm.Message)
	}
	if prm.ErrorMsg != "" {
		fmt.Fprintf(a.out(), "error:    %s\n", prm.ErrorMsg)
	}
	if len(prm.Diff) > 0 {
		keys := make([]string, 0, len(prm.Diff))
		for k := range prm.Diff {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b, _ := json.MarshalIndent(prm.Diff, "", "  ")
		fmt.Fprintf(a.out(), "diff:\n%s\n", string(b))
	}
	return nil
}

// --- action (generic escape hatch) ------------------------------------------

func (a *app) actionCmd(args []string) error {
	fs := a.flags("action")
	data := fs.String("data", "", "JSON object payload for the action")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usagef("usage: %s action SERVICE_TYPE_OR_ID ACTION_NAME [--data '{...}']", a.prog())
	}
	payload, err := parseJSONObject(*data)
	if err != nil {
		return err
	}
	return a.invokeAndPrintAction("", pos[0], pos[1], payload)
}
