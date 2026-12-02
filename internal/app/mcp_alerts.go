package app

import (
	"context"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Alerts (C6-13): listed. Webhooks are set from the CLI or the API: their
// secrets are shown once, never to a tool.

func (s *mcpServer) addAlertTools() {
	addTool(s, &mcp.Tool{Name: "alert_list", Description: "The environment's open alerts (with resolved ones too when asked), newest first: each alert's kind (usage, tracing_paused, disk, held, refused, domain, vulnerability), its subject (a limit's name, a service's ID, a refusal's site and limit, a domain's ID), its level (warning or critical), its threshold (80 or 100 for a share of a limit, a cause, or the most severe advisory's severity), and its fields (a limit's value and use, a service's or domain's name, a cause, a service's advisories).",
		Annotations: reads()}, []string{"compute:read"}, s.alertList)
}

type alertOut struct {
	ID         string         `json:"id"`
	Kind       string         `json:"kind"`
	Subject    string         `json:"subject"`
	Level      string         `json:"level"`
	Threshold  string         `json:"threshold"`
	State      string         `json:"state"`
	Period     string         `json:"period,omitempty"`
	Fields     map[string]any `json:"fields"`
	OpenedAt   string         `json:"opened_at"`
	ResolvedAt string         `json:"resolved_at,omitempty"`
	Resolution string         `json:"resolution,omitempty"`
}

type alertListIn struct {
	Resolved bool `json:"resolved,omitempty" jsonschema:"resolved alerts too"`
}

type alertListOut struct {
	Alerts []alertOut `json:"alerts"`
}

func (s *mcpServer) alertList(ctx context.Context, _ *mcp.CallToolRequest, in alertListIn) (*mcp.CallToolResult, alertListOut, error) {
	out := alertListOut{Alerts: []alertOut{}}
	p := &compute.ListAlertsParams{}
	if !in.Resolved {
		open := "open"
		p.State = &open
	}
	for pages := 0; pages < 20; pages++ {
		page, err := s.c.ListAlerts(ctx, p)
		if err != nil {
			return nil, alertListOut{}, toolError(err)
		}
		for _, a := range page.Items {
			out.Alerts = append(out.Alerts, alertOut{ID: a.ID, Kind: a.Kind, Subject: a.Subject, Level: a.Level, Threshold: a.Threshold,
				State: a.State, Period: a.Period, Fields: a.Fields, OpenedAt: a.OpenedAt, ResolvedAt: str(a.ResolvedAt), Resolution: str(a.Resolution)})
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		p.Cursor = page.NextCursor
	}
	return nil, out, nil
}
