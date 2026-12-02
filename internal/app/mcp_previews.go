package app

import (
	"context"

	"github.com/ImpulseHosting/impulse-compute-cli/internal/compute"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Pull requests' previews (C6-08): listed. No tool removes one, as no tool
// but sandbox_destroy destroys anything (C6-03 §3).

func (s *mcpServer) addPreviewTools() {
	addTool(s, &mcp.Tool{Name: "preview_list", Description: "A service's previews of its GitHub repository's open pull requests: each pull request's number, branch and author, its preview's state (waiting, building, active, failed, destroying, refused, skipped, removed), its URL once active, and why it has none, or why its deployment waits for the plan's capacity. Previews are made once the service's GitHub source has previews on.",
		Annotations: reads()}, []string{"compute:read"}, s.previewList)
}

type previewOut struct {
	PullRequest int64  `json:"pull_request"`
	State       string `json:"state"`
	Branch      string `json:"branch"`
	Author      string `json:"author"`
	CommitSHA   string `json:"commit_sha"`
	URL         string `json:"url,omitempty"`
	Reason      string `json:"reason,omitempty"`
	Service     string `json:"service,omitempty"`
	ExpiresAt   string `json:"expires_at"`
}

type previewListIn struct {
	Service string `json:"service" jsonschema:"the service whose previews to list (its name or ID)"`
}

type previewListOut struct {
	Previews []previewOut `json:"previews"`
}

func (s *mcpServer) previewList(ctx context.Context, _ *mcp.CallToolRequest, in previewListIn) (*mcp.CallToolResult, previewListOut, error) {
	out := previewListOut{Previews: []previewOut{}}
	var cursor *string
	for pages := 0; pages < 20; pages++ {
		page, err := s.c.ListPreviewDeployments(ctx, in.Service, &compute.ListPreviewDeploymentsParams{Cursor: cursor})
		if err != nil {
			return nil, previewListOut{}, toolError(err)
		}
		for _, p := range page.Items {
			out.Previews = append(out.Previews, previewOut{PullRequest: p.PullRequest, State: p.State, Branch: p.Branch, Author: p.Author,
				CommitSHA: p.CommitSha, URL: str(p.URL), Reason: str(p.Reason), Service: str(p.Service), ExpiresAt: p.ExpiresAt})
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	return nil, out, nil
}
