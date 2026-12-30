package compute

import (
	"context"
	"net/url"
	"strconv"
)

// Deployment slots, manual canary splits, per-service metrics, grouped issues,
// and on-demand function schedule triggers.

type SlotState struct {
	Name                 string      `json:"name"`
	URL                  *string     `json:"url,omitempty"`
	Deployment           *Deployment `json:"deployment,omitempty"`
	Canary               *Deployment `json:"canary,omitempty"`
	RunningInstances     int         `json:"running_instances"`
	TotalInstances       int         `json:"total_instances"`
	EnvScope             string      `json:"env_scope,omitempty"`
	EnvOverrideCount     int         `json:"env_override_count,omitempty"`
	ProtectedByImpulseID bool        `json:"protected_by_impulse_id"`
}

type ServiceSlots struct {
	Service          string               `json:"service"`
	Name             string               `json:"name"`
	Kind             string               `json:"kind"`
	PreviewProtected bool                 `json:"preview_protected"`
	Slots            map[string]SlotState `json:"slots"`
}

type SlotSettingsUpdate struct {
	ProtectedByImpulseID *bool `json:"protected_by_impulse_id,omitempty"`
	PreviewProtected     *bool `json:"preview_protected,omitempty"`
}

type PromoteSlotRequest struct {
	Strategy     string  `json:"strategy,omitempty"`
	CanaryWeight *int    `json:"canary_weight,omitempty"`
	Swap         bool    `json:"swap,omitempty"`
	Message      *string `json:"message,omitempty"`
}

type CanarySplitRequest struct {
	DeploymentID string `json:"deployment_id,omitempty"`
	Weight       int    `json:"weight"`
}

type ServiceMetricsSummary struct {
	Invocations int64   `json:"invocations"`
	Errors      int64   `json:"errors"`
	ErrorRate   float64 `json:"error_rate"`
	ColdStarts  int64   `json:"cold_starts"`
	Status2xx   int64   `json:"status_2xx"`
	Status3xx   int64   `json:"status_3xx"`
	Status4xx   int64   `json:"status_4xx"`
	Status5xx   int64   `json:"status_5xx"`
	P50Ms       float64 `json:"p50_ms"`
	P95Ms       float64 `json:"p95_ms"`
	P99Ms       float64 `json:"p99_ms"`
	AvgMs       float64 `json:"avg_ms"`
	MaxMs       float64 `json:"max_ms"`
}

type ServiceMetricsPoint struct {
	Timestamp  string  `json:"timestamp"`
	Requests   int64   `json:"requests"`
	Errors     int64   `json:"errors"`
	ColdStarts int64   `json:"cold_starts"`
	Status2xx  int64   `json:"status_2xx"`
	Status3xx  int64   `json:"status_3xx"`
	Status4xx  int64   `json:"status_4xx"`
	Status5xx  int64   `json:"status_5xx"`
	P50Ms      float64 `json:"p50_ms"`
	P95Ms      float64 `json:"p95_ms"`
	P99Ms      float64 `json:"p99_ms"`
	AvgMs      float64 `json:"avg_ms"`
}

type ServiceDeploymentMarker struct {
	ID        string  `json:"id"`
	Slot      string  `json:"slot"`
	State     string  `json:"state"`
	Trigger   string  `json:"trigger"`
	Message   *string `json:"message,omitempty"`
	Timestamp string  `json:"timestamp"`
}

type ServiceMetrics struct {
	ServiceID   string                    `json:"service_id"`
	Range       string                    `json:"range"`
	Slot        string                    `json:"slot"`
	StepSeconds int                       `json:"step_seconds"`
	From        string                    `json:"from"`
	To          string                    `json:"to"`
	Summary     ServiceMetricsSummary     `json:"summary"`
	Series      []ServiceMetricsPoint     `json:"series"`
	Deployments []ServiceDeploymentMarker `json:"deployments"`
}

type ServiceIssue struct {
	ID                 string  `json:"id"`
	ServiceID          string  `json:"service_id"`
	Slot               string  `json:"slot"`
	Fingerprint        string  `json:"fingerprint"`
	Kind               string  `json:"kind"`
	Title              string  `json:"title"`
	Method             string  `json:"method,omitempty"`
	Path               string  `json:"path,omitempty"`
	StatusCode         int     `json:"status_code,omitempty"`
	State              string  `json:"state"`
	Occurrences        int64   `json:"occurrences"`
	FirstSeenAt        string  `json:"first_seen_at"`
	LastSeenAt         string  `json:"last_seen_at"`
	ResolvedAt         *string `json:"resolved_at,omitempty"`
	SampleDeploymentID *string `json:"sample_deployment_id,omitempty"`
	SampleTraceID      *string `json:"sample_trace_id,omitempty"`
	SampleRequestID    *string `json:"sample_request_id,omitempty"`
	SampleMessage      *string `json:"sample_message,omitempty"`
}

type ServiceIssuesSummary struct {
	ActiveIssues      int64   `json:"active_issues"`
	ActiveOccurrences int64   `json:"active_occurrences"`
	ResolvedIssues    int64   `json:"resolved_issues"`
	IgnoredIssues     int64   `json:"ignored_issues"`
	LatestAt          *string `json:"latest_at,omitempty"`
}

type ServiceIssuesResponse struct {
	Service string               `json:"service"`
	State   string               `json:"state"`
	Summary ServiceIssuesSummary `json:"summary"`
	Items   []ServiceIssue       `json:"items"`
}

type ServiceSchedule struct {
	ID        string `json:"id"`
	Service   string `json:"service"`
	Function  string `json:"function"`
	Cron      string `json:"cron"`
	Overlap   string `json:"overlap"`
	Enabled   bool   `json:"enabled"`
	NextRunAt string `json:"next_run_at,omitempty"`
	Revision  string `json:"revision,omitempty"`
}

type ServiceScheduleList struct {
	Items      []ServiceSchedule `json:"items"`
	NextCursor *string           `json:"next_cursor,omitempty"`
}

type ServiceScheduleRun struct {
	ID         string  `json:"id"`
	Schedule   string  `json:"schedule"`
	Service    string  `json:"service"`
	Function   string  `json:"function"`
	State      string  `json:"state"`
	TickAt     string  `json:"tick_at"`
	Status     *int    `json:"status,omitempty"`
	DurationMs *int64  `json:"duration_ms,omitempty"`
	ReasonCode *string `json:"reason_code,omitempty"`
	Reason     *string `json:"reason,omitempty"`
}

func (c *Client) GetServiceSlots(ctx context.Context, service string, opts ...CallOption) (*ServiceSlots, error) {
	var out ServiceSlots
	err := c.call(ctx, callSpec{operation: "getServiceSlots", method: "GET", path: "/services/" + url.PathEscape(service) + "/slots", result: resultJSON}, &out, opts)
	return &out, err
}

func (c *Client) UpdateStagingSlot(ctx context.Context, service string, body SlotSettingsUpdate, opts ...CallOption) (*ServiceSlots, error) {
	var out ServiceSlots
	err := c.call(ctx, callSpec{operation: "updateStagingSlot", method: "PATCH", path: "/services/" + url.PathEscape(service) + "/slots/staging", body: body, mutation: true, result: resultJSON}, &out, opts)
	return &out, err
}

func (c *Client) ClearStagingSlot(ctx context.Context, service string, opts ...CallOption) (*Operation, error) {
	var out Operation
	err := c.call(ctx, callSpec{operation: "clearStagingSlot", method: "DELETE", path: "/services/" + url.PathEscape(service) + "/slots/staging", mutation: true, result: resultOperation}, &out, opts)
	return &out, err
}

func (c *Client) PromoteStagingSlot(ctx context.Context, service string, body PromoteSlotRequest, opts ...CallOption) (*Operation, error) {
	var out Operation
	err := c.call(ctx, callSpec{operation: "promoteStagingSlot", method: "POST", path: "/services/" + url.PathEscape(service) + "/slots/staging/promote", body: body, mutation: true, result: resultOperation}, &out, opts)
	return &out, err
}

func (c *Client) SetServiceCanary(ctx context.Context, service string, body CanarySplitRequest, opts ...CallOption) (*Operation, error) {
	var out Operation
	err := c.call(ctx, callSpec{operation: "setServiceCanary", method: "POST", path: "/services/" + url.PathEscape(service) + "/canary", body: body, mutation: true, result: resultOperation}, &out, opts)
	return &out, err
}

func (c *Client) GetServiceMetrics(ctx context.Context, service, rangeStr, slotStr string, opts ...CallOption) (*ServiceMetrics, error) {
	q := url.Values{}
	if rangeStr != "" {
		q.Set("range", rangeStr)
	}
	if slotStr != "" {
		q.Set("slot", slotStr)
	}
	var out ServiceMetrics
	err := c.call(ctx, callSpec{operation: "getServiceMetrics", method: "GET", path: "/services/" + url.PathEscape(service) + "/metrics", query: q, result: resultJSON}, &out, opts)
	return &out, err
}

func (c *Client) ListServiceIssues(ctx context.Context, service, state string, limit int, opts ...CallOption) (*ServiceIssuesResponse, error) {
	q := url.Values{}
	if state != "" {
		q.Set("state", state)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out ServiceIssuesResponse
	err := c.call(ctx, callSpec{operation: "listServiceIssues", method: "GET", path: "/services/" + url.PathEscape(service) + "/issues", query: q, result: resultJSON}, &out, opts)
	return &out, err
}

func (c *Client) UpdateServiceIssue(ctx context.Context, service, issueID, state string, opts ...CallOption) (*ServiceIssue, error) {
	var out ServiceIssue
	err := c.call(ctx, callSpec{
		operation: "updateServiceIssue",
		method:    "PATCH",
		path:      "/services/" + url.PathEscape(service) + "/issues/" + url.PathEscape(issueID),
		body:      map[string]string{"state": state},
		mutation:  true,
		result:    resultJSON,
	}, &out, opts)
	return &out, err
}

func (c *Client) ListServiceSchedules(ctx context.Context, service string, opts ...CallOption) (*ServiceScheduleList, error) {
	var out ServiceScheduleList
	err := c.call(ctx, callSpec{operation: "listServiceSchedules", method: "GET", path: "/services/" + url.PathEscape(service) + "/schedules", result: resultJSON}, &out, opts)
	return &out, err
}

func (c *Client) TriggerServiceSchedule(ctx context.Context, service, scheduleID string, opts ...CallOption) (*ServiceScheduleRun, error) {
	var out ServiceScheduleRun
	err := c.call(ctx, callSpec{
		operation: "triggerServiceSchedule",
		method:    "POST",
		path:      "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(scheduleID) + "/trigger",
		mutation:  true,
		result:    resultJSON,
	}, &out, opts)
	return &out, err
}
