package app

import (
	"context"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A service's known vulnerabilities: listed, read only.

func (s *mcpServer) addVulnerabilityTools() {
	addTool(s, &mcp.Tool{Name: "vulnerability_list", Description: "The known vulnerabilities in the packages a service runs (its deployment's, or one named): each an advisory (its ID, severity, summary, whether the package is reported as malicious), the package it affects (ecosystem, name, version, where the image holds it), the version that fixes it, and whether it raises the service's vulnerability alert; with how complete the deployment's list of packages is and when the advisories were last brought up to date. Fix one by deploying with the package at its fixed version.",
		Annotations: reads()}, []string{"compute:read"}, s.vulnerabilityList)
}

type vulnerabilityListIn struct {
	Service    string `json:"service" jsonschema:"the service's name or ID"`
	Deployment string `json:"deployment,omitempty" jsonschema:"one of its deployments' IDs (omitted: the one it runs)"`
}

type vulnerabilityOut struct {
	Advisory  string   `json:"advisory"`
	Severity  string   `json:"severity"`
	Summary   string   `json:"summary"`
	Malicious bool     `json:"malicious,omitempty"`
	Ecosystem string   `json:"ecosystem"`
	Package   string   `json:"package"`
	Version   string   `json:"version"`
	Paths     []string `json:"paths"`
	FixedIn   string   `json:"fixed_in,omitempty"`
	Alerts    bool     `json:"alerts"`
	URL       string   `json:"url"`
}

type vulnerabilityListOut struct {
	Deployment          string             `json:"deployment,omitempty"`
	SBOM                string             `json:"sbom"`
	Packages            int64              `json:"packages"`
	Notes               []string           `json:"notes,omitempty"`
	AdvisoriesUpdatedAt string             `json:"advisories_updated_at,omitempty"`
	Vulnerabilities     []vulnerabilityOut `json:"vulnerabilities"`
}

func (s *mcpServer) vulnerabilityList(ctx context.Context, _ *mcp.CallToolRequest, in vulnerabilityListIn) (*mcp.CallToolResult, vulnerabilityListOut,
	error) {
	out := vulnerabilityListOut{Vulnerabilities: []vulnerabilityOut{}}
	p := &compute.ListServiceVulnerabilitiesParams{}
	if in.Deployment != "" {
		p.Deployment = &in.Deployment
	}
	for pages := 0; pages < 50; pages++ {
		page, err := s.c.ListServiceVulnerabilities(ctx, in.Service, p)
		if err != nil {
			return nil, vulnerabilityListOut{}, toolError(err)
		}
		if pages == 0 {
			out.Deployment, out.SBOM, out.Packages, out.Notes = str(page.Deployment), page.Sbom.State, page.Sbom.Packages, page.Sbom.Notes
			if r := str(page.Sbom.Reason); r != "" {
				out.SBOM += " (" + r + ")"
			}
			out.AdvisoriesUpdatedAt = str(page.AdvisoriesUpdatedAt)
			p.Deployment = page.Deployment
		}
		for _, v := range page.Items {
			out.Vulnerabilities = append(out.Vulnerabilities, vulnerabilityOut{Advisory: v.Advisory.ID, Severity: v.Advisory.Severity,
				Summary: v.Advisory.Summary, Malicious: v.Advisory.Malicious, Ecosystem: v.Package.Ecosystem, Package: v.Package.Name,
				Version: v.Package.Version, Paths: v.Package.Paths, FixedIn: str(v.FixedIn), Alerts: v.Alerts, URL: v.Advisory.URL})
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		p.Cursor = page.NextCursor
	}
	return nil, out, nil
}
