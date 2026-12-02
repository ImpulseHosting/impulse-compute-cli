package app

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// The Impulse GitHub App (C6-06, docs/phase6/c6-06-design.md §3 and §4):
// a link that installs it and binds the installation to the environment,
// the bound installations and the repositories they read; a service's
// source, set to one of them.

func (a *app) github(args []string) error {
	return a.sub("github", args, map[string]func([]string) error{
		"link":          a.githubLink,
		"installations": a.githubInstallations,
		"repos":         a.githubRepos,
		"unbind":        a.githubUnbind,
	})
}

func (a *app) githubLink(args []string) error {
	fs := a.flags("github link")
	if pos, err := parse(fs, args); err != nil {
		return err
	} else if len(pos) != 0 {
		return usagef("github link takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	l, err := c.CreateGithubInstallLink(a.ctx)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(l)
	}
	fmt.Fprintf(a.out(), "Open this link in the browser you install the App from (it works once, until %s):\n\n  %s\n\n", l.ExpiresAt, l.URL)
	fmt.Fprintln(a.out(), "Install the App on the repositories to deploy, authorize it, then confirm the environment it is bound to.")
	return nil
}

func (a *app) githubInstallations(args []string) error {
	fs := a.flags("github installations")
	if pos, err := parse(fs, args); err != nil {
		return err
	} else if len(pos) != 0 {
		return usagef("github installations takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	ins, err := c.ListGithubInstallations(a.ctx)
	if err != nil {
		return err
	}
	if a.json {
		return a.printJSON(ins)
	}
	var rows [][]string
	for _, in := range ins.Items {
		state := "active"
		if in.Suspended != nil && *in.Suspended {
			state = "suspended"
		}
		rows = append(rows, []string{strconv.FormatInt(in.InstallationID, 10), in.Account, in.RepositorySelection, state})
	}
	a.table([]string{"INSTALLATION", "ACCOUNT", "REPOSITORIES", "STATE"}, rows)
	return nil
}

func (a *app) githubRepos(args []string) error {
	fs := a.flags("github repos")
	if pos, err := parse(fs, args); err != nil {
		return err
	} else if len(pos) != 0 {
		return usagef("github repos takes no arguments")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	var all []compute.ListGithubRepositoriesResponseItemsItem
	var cursor *string
	for {
		page, err := c.ListGithubRepositories(a.ctx, &compute.ListGithubRepositoriesParams{Cursor: cursor})
		if err != nil {
			return err
		}
		all = append(all, page.Items...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	if a.json {
		return a.printJSON(map[string]any{"items": orEmpty(all)})
	}
	var rows [][]string
	for _, r := range all {
		vis := "public"
		if r.Private != nil && *r.Private {
			vis = "private"
		}
		rows = append(rows, []string{r.FullName, r.DefaultBranch, vis})
	}
	a.table([]string{"REPOSITORY", "DEFAULT BRANCH", "VISIBILITY"}, rows)
	return nil
}

func (a *app) githubUnbind(args []string) error {
	fs := a.flags("github unbind")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("github unbind takes an installation's ID (github installations lists them)")
	}
	if _, err := strconv.ParseInt(pos[0], 10, 64); err != nil {
		return usagef("an installation's ID is a number: %q", pos[0])
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	if err := c.UnbindGithubInstallation(a.ctx, pos[0]); err != nil {
		return err
	}
	if a.json {
		return a.printJSON(map[string]any{"installation_id": pos[0], "unbound": true})
	}
	fmt.Fprintf(a.out(), "Unbound installation %s. Services connected through it deploy no more until a bound installation reads their repository.\n",
		pos[0])
	return nil
}

// serviceSource shows a service's source, or sets it: --github OWNER/NAME
// connects it to a repository a bound installation reads, --push to the
// Impulse remote.
func (a *app) serviceSource(args []string) error {
	fs := a.flags("services source")
	repo := fs.String("github", "", "connect to this GitHub repository (owner/name)")
	push := fs.Bool("push", false, "take pushes to the Impulse remote")
	branch := fs.String("branch", "", "the branch whose pushes deploy (GitHub: the repository's default)")
	root := fs.String("root", "", "the directory to build, within the repository")
	builder := fs.String("builder", "", "auto, node, deno, dockerfile or binary")
	noAuto := fs.Bool("no-auto-deploy", false, "GitHub: deploy no push on its own")
	previews := fs.String("previews", "", "GitHub: on or off, a preview for each open pull request (as it is when absent)")
	previewBots := fs.String("preview-bots", "", "GitHub: on or off, bots' pull requests previewed too (as it is when absent)")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("services source takes a service")
	}
	onOff := map[string]any{"": nil, "on": true, "off": false}
	pv, ok1 := onOff[*previews]
	pb, ok2 := onOff[*previewBots]
	if !ok1 || !ok2 {
		return usagef("--previews and --preview-bots take on or off")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	var match *compute.SetServiceSourceParams
	if *repo == "" && !*push {
		if *branch != "" || *root != "" || *builder != "" || *noAuto {
			return usagef("services source sets a source with --github OWNER/NAME or --push")
		}
		src, err := c.GetServiceSource(a.ctx, pos[0])
		if err != nil {
			return err
		}
		if pv == nil && pb == nil {
			return a.showSource(pos[0], src)
		}
		// Previews alone: the GitHub source as it is, with them changed.
		if src.Type != "github" || src.Repository == nil {
			return usagef("previews are a GitHub source's: connect one with --github OWNER/NAME")
		}
		*repo, *branch, *root, *builder = *src.Repository, src.Branch, src.Root, str(src.Builder)
		*noAuto = src.AutoDeploy != nil && !*src.AutoDeploy
		// The source as read, or nothing: one changed meanwhile answers 412,
		// never reverted by this.
		match = &compute.SetServiceSourceParams{IfMatch: compute.Ptr(src.Revision)}
	}
	if *repo != "" && *push {
		return usagef("a service deploys from GitHub or from pushes, not both")
	}
	if *push && (*noAuto || pv != nil || pb != nil) {
		return usagef("--no-auto-deploy, --previews and --preview-bots are a GitHub source's")
	}
	body := map[string]any{"type": "git_push"}
	if *repo != "" {
		body = map[string]any{"type": "github", "repository": *repo}
		if *noAuto {
			body["auto_deploy"] = false
		}
		if pv != nil {
			body["previews"] = pv
		}
		if pb != nil {
			body["preview_bots"] = pb
		}
	}
	for k, v := range map[string]string{"branch": *branch, "root": *root, "builder": *builder} {
		if v != "" {
			body[k] = v
		}
	}
	var w compute.SourceConfigWrite
	raw, _ := json.Marshal(body)
	if err := json.Unmarshal(raw, &w); err != nil {
		return err
	}
	src, err := c.SetServiceSource(a.ctx, pos[0], match, w)
	if err != nil {
		return err
	}
	return a.showSource(pos[0], src)
}

func (a *app) showSource(service string, s *compute.SourceConfig) error {
	if a.json {
		return a.printJSON(s)
	}
	switch s.Type {
	case "github":
		auto := "on"
		if s.AutoDeploy != nil && !*s.AutoDeploy {
			auto = "off"
		}
		fmt.Fprintf(a.out(), "%s deploys from GitHub: %s, branch %s, root %s (auto-deploy %s)\n", service, str(s.Repository), s.Branch, s.Root, auto)
		switch {
		case s.Previews != nil && *s.Previews && s.PreviewBots != nil && *s.PreviewBots:
			fmt.Fprintf(a.out(), "previews: on, bots' pull requests too (impulse-compute previews list %s)\n", service)
		case s.Previews != nil && *s.Previews:
			fmt.Fprintf(a.out(), "previews: on (impulse-compute previews list %s)\n", service)
		default:
			fmt.Fprintln(a.out(), "previews: off")
		}
	case "git_push":
		fmt.Fprintf(a.out(), "%s deploys pushes to its Impulse remote: branch %s, root %s\nremote: %s\n", service, s.Branch, s.Root,
			or(str(s.RemoteURL), "none"))
	default:
		fmt.Fprintf(a.out(), "%s has no source set: it takes pushes to its Impulse remote (branch %s)\n", service, s.Branch)
	}
	return nil
}
