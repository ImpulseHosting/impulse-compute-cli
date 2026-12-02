package compute

import (
	"context"
	"encoding/json"
	"fmt"
)

// SetTracingWithoutExport is SetTracing with the environment's export
// removed: the null that removes it, which body's export (omitted when nil)
// cannot send.
func (c *Client) SetTracingWithoutExport(ctx context.Context, body TracingChange, opts ...CallOption) (*Tracing, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("compute: setTracing: the request: %w", err)
	}
	change := map[string]any{}
	if err := json.Unmarshal(b, &change); err != nil {
		return nil, fmt.Errorf("compute: setTracing: the request: %w", err)
	}
	change["export"] = nil
	out := new(Tracing)
	if err := c.call(ctx, callSpec{operation: "setTracing", method: "PUT", path: "/observability/tracing", body: change, mutation: true,
		result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}
