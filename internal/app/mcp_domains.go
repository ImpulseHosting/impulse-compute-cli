package app

import (
	"context"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Custom domains (C6-09): list, add and check. No tool removes one, as no
// tool but sandbox_destroy destroys anything (C6-03 §3).

func (s *mcpServer) addDomainTools() {
	addTool(s, &mcp.Tool{Name: "domain_list", Description: "The environment's custom domains: hostname, the service each serves, its state (pending, issuing, active, failed), what it waits for, and its DNS records as last seen.",
		Annotations: reads()}, []string{"compute:read"}, s.domainList)
	addTool(s, &mcp.Tool{Name: "domain_add", Description: "Add a custom domain (a hostname whose DNS the user controls) for a service. Answers the two DNS records the user must make at their DNS provider, exactly as given: a CNAME to the environment, and a TXT that proves the name is theirs and must stay. Its certificate follows once both are seen; follow it with domain_check.",
		Annotations: changes(false, false, false)}, []string{"compute:manage"}, s.domainAdd)
	addTool(s, &mcp.Tool{Name: "domain_check", Description: "Check a custom domain's DNS records now (by hostname or ID): answers its state, what it waits for, and which records were seen. A few checks a minute per domain.",
		Annotations: changes(false, true, true)}, []string{"compute:manage"}, s.domainCheck)
}

type domainRecordOut struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	Seen  string `json:"seen"`
}

type domainOut struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
	Service  string `json:"service,omitempty"`
	State    string `json:"state"`
	// Reason is why it waits or failed: a code and a sentence for the user.
	Reason               string            `json:"reason,omitempty"`
	ReasonMessage        string            `json:"reason_message,omitempty"`
	Records              []domainRecordOut `json:"records"`
	Proxied              bool              `json:"proxied,omitempty"`
	CertificateExpiresAt string            `json:"certificate_expires_at,omitempty"`
	// Renewal is an active domain's renewal when it isn't ok (blocked,
	// failing), and why.
	Renewal        string `json:"renewal,omitempty"`
	RenewalMessage string `json:"renewal_message,omitempty"`
}

func domainOf(d compute.Domain) domainOut {
	out := domainOut{ID: d.ID, Hostname: d.Hostname, State: d.State, Proxied: d.Proxied, Records: []domainRecordOut{}}
	if d.Service != nil {
		out.Service = d.Service.Name
	}
	if d.Reason != nil {
		out.Reason, out.ReasonMessage = d.Reason.Code, d.Reason.Message
	}
	for _, r := range d.Records {
		out.Records = append(out.Records, domainRecordOut{Type: r.Type, Name: r.Name, Value: r.Value, Seen: r.Seen})
	}
	if d.Certificate != nil {
		out.CertificateExpiresAt = d.Certificate.ExpiresAt
	}
	if d.Renewal != nil && d.Renewal.State != "ok" {
		out.Renewal = d.Renewal.State
		if d.Renewal.Reason != nil {
			out.RenewalMessage = d.Renewal.Reason.Message
		}
	}
	return out
}

type domainListIn struct {
	Service string `json:"service,omitempty" jsonschema:"only the domains this service serves (its name or ID)"`
}

type domainListOut struct {
	Domains []domainOut `json:"domains"`
}

func (s *mcpServer) domainList(ctx context.Context, _ *mcp.CallToolRequest, in domainListIn) (*mcp.CallToolResult, domainListOut, error) {
	out := domainListOut{Domains: []domainOut{}}
	var cursor *string
	for pages := 0; pages < 20; pages++ {
		p := &compute.ListDomainsParams{Cursor: cursor}
		if in.Service != "" {
			p.Service = &in.Service
		}
		page, err := s.c.ListDomains(ctx, p)
		if err != nil {
			return nil, domainListOut{}, toolError(err)
		}
		for _, d := range page.Items {
			out.Domains = append(out.Domains, domainOf(d))
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return nil, out, nil
}

type domainAddIn struct {
	Hostname string `json:"hostname" jsonschema:"the hostname, such as app.example.com"`
	Service  string `json:"service,omitempty" jsonschema:"the service it serves (its name or ID); none if absent"`
}

func (s *mcpServer) domainAdd(ctx context.Context, _ *mcp.CallToolRequest, in domainAddIn) (*mcp.CallToolResult, domainOut, error) {
	if err := s.checkPinnedComputeGlobal("domain_add"); err != nil {
		return nil, domainOut{}, err
	}
	body := compute.DomainCreate{Hostname: in.Hostname}
	if in.Service != "" {
		body.Service = &in.Service
	}
	d, err := s.c.AddDomain(ctx, body)
	if err != nil {
		return nil, domainOut{}, toolError(err)
	}
	return nil, domainOf(*d), nil
}

type domainCheckIn struct {
	Domain string `json:"domain" jsonschema:"the domain's hostname or ID"`
}

func (s *mcpServer) domainCheck(ctx context.Context, _ *mcp.CallToolRequest, in domainCheckIn) (*mcp.CallToolResult, domainOut, error) {
	if err := s.checkPinnedComputeGlobal("domain_check"); err != nil {
		return nil, domainOut{}, err
	}
	d, err := s.c.CheckDomain(ctx, in.Domain)
	if err != nil {
		return nil, domainOut{}, toolError(err)
	}
	return nil, domainOf(*d), nil
}
