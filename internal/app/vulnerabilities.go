package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
)

// severityRank orders an advisory's severity, most severe first.
var severityRank = map[string]int{"critical": 4, "high": 3, "medium": 2, "low": 1}

// sbomReasons say why a deployment has no list of its packages.
var sbomReasons = map[string]string{
	"not_built":    "it has no image yet (it is building, or its build failed)",
	"not_scanned":  "it was built before packages were listed",
	"not_reported": "its build listed none",
	"not_read":     "its build's list could not be read",
}

// serviceVulnerabilities lists the known vulnerabilities in the packages a
// service runs (or one of its deployments): every page, the most severe
// first; by default those that raise its alert, with a count of the rest.
func (a *app) serviceVulnerabilities(args []string) error {
	fs := a.flags("services vulnerabilities")
	deployment := fs.String("deployment", "", "one of the service's deployments (default: the one it runs)")
	all := fs.Bool("all", false, "every one, those that raise no alert among them")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usagef("services vulnerabilities takes a service")
	}
	c, _, err := a.client()
	if err != nil {
		return err
	}
	params := &compute.ListServiceVulnerabilitiesParams{}
	if *deployment != "" {
		params.Deployment = deployment
	}
	var first *compute.VulnerabilityPage
	var items []compute.Vulnerability
	for {
		page, err := c.ListServiceVulnerabilities(a.ctx, pos[0], params)
		if err != nil {
			return err
		}
		if first == nil {
			first = page
			params.Deployment = page.Deployment // later pages read the deployment the first did
		}
		items = append(items, page.Items...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		params.Cursor = page.NextCursor
	}
	slices.SortStableFunc(items, func(x, y compute.Vulnerability) int {
		if r := rankOf(y) - rankOf(x); r != 0 {
			return r
		}
		return strings.Compare(x.Package.Ecosystem+" "+x.Package.Name+" "+x.Package.Version+" "+x.Advisory.ID,
			y.Package.Ecosystem+" "+y.Package.Name+" "+y.Package.Version+" "+y.Advisory.ID)
	})
	if a.json {
		out := *first
		out.Items, out.NextCursor = orEmpty(items), nil
		return a.printJSON(out)
	}
	w := a.out()
	if first.Deployment == nil {
		fmt.Fprintf(w, "%s runs no deployment yet.\n", pos[0])
		return nil
	}
	asOf := "advisories not read yet"
	if first.AdvisoriesUpdatedAt != nil {
		asOf = "advisories as of " + *first.AdvisoriesUpdatedAt
	}
	s := first.Sbom
	if s.State == "unavailable" {
		fmt.Fprintf(w, "Deployment %s has no list of its packages: %s. Deploying it again makes one.\n", *first.Deployment,
			or(sbomReasons[str(s.Reason)], str(s.Reason)))
		return nil
	}
	fmt.Fprintf(w, "Deployment %s: %d packages (%s), %s.\n", *first.Deployment, s.Packages, s.State, asOf)
	for _, n := range s.Notes {
		fmt.Fprintf(w, "  note: %s\n", n)
	}
	var rows [][]string
	quiet := 0
	for _, v := range items {
		if !v.Alerts && !*all {
			quiet++
			continue
		}
		sev := v.Advisory.Severity
		if v.Advisory.Malicious {
			sev = "malicious"
		}
		rows = append(rows, []string{sev, v.Advisory.ID, v.Package.Ecosystem + " " + v.Package.Name, v.Package.Version, or(str(v.FixedIn), "-")})
	}
	switch {
	case len(items) == 0:
		fmt.Fprintln(w, "No known vulnerabilities.")
		return nil
	case len(rows) > 0:
		a.table([]string{"SEVERITY", "ADVISORY", "PACKAGE", "VERSION", "FIXED IN"}, rows)
	}
	if quiet > 0 {
		fmt.Fprintf(w, "%d more raise no alert (an operating system package of the runtime image, or one with no known fix): --all shows them.\n",
			quiet)
	}
	return nil
}

// rankOf is a finding's place: a malicious package first, then by severity.
func rankOf(v compute.Vulnerability) int {
	if v.Advisory.Malicious {
		return 5
	}
	return severityRank[v.Advisory.Severity]
}
