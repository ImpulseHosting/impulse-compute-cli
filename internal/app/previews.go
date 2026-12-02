package app

import (
	"fmt"
	"strconv"
	"time"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// previews lists a service's previews of its GitHub repository's open pull
// requests, and removes one until the pull request's next push.
func (a *app) previews(args []string) error {
	return a.sub("previews", args, map[string]func([]string) error{
		"list": func(args []string) error {
			fs := a.flags("previews list")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 1 {
				return usagef("previews list takes a service")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			var all []compute.Preview
			var cursor *string
			for {
				page, err := c.ListPreviewDeployments(a.ctx, pos[0], &compute.ListPreviewDeploymentsParams{Cursor: cursor})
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
			if len(all) == 0 {
				fmt.Fprintf(a.out(), "%s has no previews: each open pull request into its branch gets one while its GitHub source's previews "+
					"are on (impulse-compute services source %s shows whether they are).\n", pos[0], pos[0])
				return nil
			}
			var rows [][]string
			for _, p := range all {
				where := str(p.URL)
				if where == "" {
					where = str(p.Reason)
				}
				rows = append(rows, []string{"#" + strconv.FormatInt(p.PullRequest, 10), p.State, p.Branch, p.Author, or(where, "-")})
			}
			a.table([]string{"PULL REQUEST", "STATE", "BRANCH", "AUTHOR", "URL OR REASON"}, rows)
			return nil
		},
		"remove": func(args []string) error {
			fs := a.flags("previews remove")
			noWait := fs.Bool("no-wait", false, "answer once the removal is accepted")
			pos, err := parse(fs, args)
			if err != nil {
				return err
			}
			if len(pos) != 2 {
				return usagef("previews remove takes a service and a pull request's number")
			}
			n, err := strconv.ParseInt(pos[1], 10, 64)
			if err != nil || n < 1 {
				return usagef("previews remove takes a pull request's number, such as 42")
			}
			c, _, err := a.client()
			if err != nil {
				return err
			}
			op, err := c.DestroyPreviewDeployment(a.ctx, pos[0], n)
			if err != nil {
				return err
			}
			return a.finishOperation(c, op, *noWait, 10*time.Minute,
				fmt.Sprintf("Removed %s's preview of pull request #%d. Its next push makes it again.", pos[0], n))
		},
	})
}
