// Package platform is the Impulse Platform v1 REST API client used by the
// unified `impulse` CLI and MCP server. It mirrors internal/compute's safety
// discipline: HTTPS or loopback URLs only, no redirect following (so Bearer
// tokens never leak), fresh X-Request-Id per call, Idempotency-Key kept across
// retries on mutations, and bounded retries on 429/502/503/504.
package platform

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the Impulse Platform API's public origin.
const DefaultBaseURL = "https://api.impulse.host"

// Version is stamped by the CLI entrypoint for User-Agent identification.
var Version = "dev"

const (
	defaultTimeout = 60 * time.Second
	defaultRetries = 2
	maxRetryAfter  = time.Minute
	maxErrorBody   = 1 << 20
)

var retryStatuses = map[int]bool{429: true, 502: true, 503: true, 504: true}

// backoffBase is shortened in unit tests.
var backoffBase = 500 * time.Millisecond

// Client calls the Impulse Platform v1 API with a Platform Bearer token.
type Client struct {
	baseURL    string
	apiKey     string
	hc         *http.Client
	timeout    time.Duration
	maxRetries int
	agent      string
	headers    map[string]string
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sets the Platform API key (IMPULSE_PLATFORM_API_KEY otherwise).
func WithAPIKey(key string) Option { return func(c *Client) { c.apiKey = key } }

// WithBaseURL sets the Platform API base URL (IMPULSE_PLATFORM_API_URL otherwise).
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = u } }

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.hc = h } }

// WithTimeout sets the per-attempt request timeout.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.timeout = d } }

// WithMaxRetries sets the maximum retry attempts for transient failures.
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// WithUserAgent prepends a product name to the User-Agent header.
func WithUserAgent(product string) Option {
	return func(c *Client) { c.agent = strings.TrimSpace(product + " " + c.agent) }
}

// WithHeader adds a static header to every request.
func WithHeader(name, value string) Option {
	return func(c *Client) {
		if c.headers == nil {
			c.headers = map[string]string{}
		}
		c.headers[name] = value
	}
}

// New constructs a Platform API client.
func New(opts ...Option) (*Client, error) {
	c := &Client{
		apiKey:     firstNonEmpty(os.Getenv("IMPULSE_PLATFORM_API_KEY"), os.Getenv("IMPULSE_API_KEY")),
		baseURL:    firstNonEmpty(os.Getenv("IMPULSE_PLATFORM_API_URL"), os.Getenv("IMPULSE_API_URL")),
		timeout:    defaultTimeout,
		maxRetries: defaultRetries,
		agent:      "impulse-platform-go/" + Version,
	}
	for _, o := range opts {
		o(c)
	}
	if c.baseURL == "" {
		c.baseURL = DefaultBaseURL
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")
	if c.apiKey == "" {
		return nil, errors.New("platform: no API key: pass one, or set IMPULSE_PLATFORM_API_KEY (or IMPULSE_API_KEY)")
	}
	if err := CheckBaseURL(c.baseURL); err != nil {
		return nil, err
	}
	if c.hc == nil {
		c.hc = &http.Client{CheckRedirect: noRedirects}
	}
	if c.maxRetries < 0 {
		c.maxRetries = 0
	}
	return c, nil
}

// BaseURL returns the normalized base URL configured on the client.
func (c *Client) BaseURL() string { return c.baseURL }

// CheckBaseURL ensures tokens are only sent over HTTPS or to loopback.
func CheckBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("platform: the API's URL %q is not a URL", raw)
	}
	switch u.Scheme {
	case "https":
		return nil
	case "http":
		host := u.Hostname()
		if ip := net.ParseIP(host); host == "localhost" || (ip != nil && ip.IsLoopback()) {
			return nil
		}
		return fmt.Errorf("platform: the API's URL %q is plain http: a key is sent only over https (or to this machine)", raw)
	}
	return fmt.Errorf("platform: the API's URL %q is not https", raw)
}

func noRedirects(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// Error is a non-2xx Platform API response.
type Error struct {
	Status    int
	Code      string
	Message   string
	RequestID string
	Retryable bool
	Attempts  int
}

func (e *Error) Error() string {
	var b strings.Builder
	if e.Code != "" {
		fmt.Fprintf(&b, "%s (%d)", e.Code, e.Status)
	} else {
		fmt.Fprintf(&b, "http %d", e.Status)
	}
	if e.Message != "" {
		b.WriteString(": " + e.Message)
	}
	if e.RequestID != "" {
		b.WriteString(" [request " + e.RequestID + "]")
	}
	return b.String()
}

// ConnectionError represents a transport-level failure (DNS, TLS, reset, timeout).
type ConnectionError struct {
	Operation string
	RequestID string
	Attempts  int
	TimedOut  bool
	Err       error
}

func (e *ConnectionError) Error() string {
	if e.TimedOut {
		return fmt.Sprintf("%s: no answer in time (%d attempts) [request %s]", e.Operation, e.Attempts, e.RequestID)
	}
	msg := "no answer"
	if e.Err != nil {
		msg = sanitizeTransportErr(e.Err)
	}
	return fmt.Sprintf("%s: %s (%d attempts) [request %s]", e.Operation, msg, e.Attempts, e.RequestID)
}

func sanitizeTransportErr(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		u := ue.URL
		if p, perr := url.Parse(u); perr == nil {
			p.RawQuery, p.Fragment, p.User = "", "", nil
			u = p.String()
		} else if i := strings.IndexAny(u, "?#"); i >= 0 {
			u = u[:i]
		}
		return fmt.Sprintf("%s %s: %v", ue.Op, u, ue.Err)
	}
	return err.Error()
}

// --- DTOs -------------------------------------------------------------------

// Project is a Platform project returned by /v1/projects.
type Project struct {
	ID     string `json:"id"`
	OrgID  string `json:"org_id"`
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

// ServiceCapability describes whether a service capability is enabled.
type ServiceCapability struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason,omitempty"`
}

// ActionCapability describes one action advertised by a service.
type ActionCapability struct {
	Name    string   `json:"name"`
	Label   string   `json:"label"`
	Enabled bool     `json:"enabled"`
	Scopes  []string `json:"scopes,omitempty"`
	Reason  string   `json:"reason,omitempty"`
}

// ServiceCapabilities summarizes a service's available operations.
type ServiceCapabilities struct {
	Live             ServiceCapability  `json:"live"`
	RevealCredential ServiceCapability  `json:"reveal_credential"`
	RotateCredential ServiceCapability  `json:"rotate_credential"`
	Suspend          ServiceCapability  `json:"suspend"`
	Unsuspend        ServiceCapability  `json:"unsuspend"`
	Delete           ServiceCapability  `json:"delete"`
	Actions          []ActionCapability `json:"actions,omitempty"`
}

// ServiceLive holds live probe information when ?live=1 is requested.
type ServiceLive struct {
	Health   string            `json:"health"`
	Endpoint string            `json:"endpoint,omitempty"`
	Detail   map[string]string `json:"detail,omitempty"`
	Error    string            `json:"error,omitempty"`
}

// Service is a managed service within a Platform project.
type Service struct {
	ID           string              `json:"id"`
	ProjectID    string              `json:"project_id"`
	Type         string              `json:"type"`
	Plan         string              `json:"plan"`
	Name         string              `json:"name"`
	Status       string              `json:"status"`
	Endpoint     string              `json:"endpoint,omitempty"`
	ErrorMsg     string              `json:"error,omitempty"`
	Capabilities ServiceCapabilities `json:"capabilities"`
	Live         *ServiceLive        `json:"live,omitempty"`
}

// ActionResponse is returned by POST /v1/projects/{id}/services/{sid}/actions/{action}.
type ActionResponse struct {
	Action  string         `json:"action"`
	Status  string         `json:"status"`
	Message string         `json:"message,omitempty"`
	Result  map[string]any `json:"result,omitempty"`
}

// MailSendRequest is the transactional mail payload for POST .../mail/send.
type MailSendRequest struct {
	From    string   `json:"from"`
	To      []string `json:"to"`
	Subject string   `json:"subject"`
	Text    string   `json:"text,omitempty"`
	HTML    string   `json:"html,omitempty"`
	ReplyTo string   `json:"reply_to,omitempty"`
}

// EnvironmentResource describes one resource provisioned for a deployment slot.
type EnvironmentResource struct {
	ID              string `json:"id"`
	EnvironmentID   string `json:"environment_id"`
	ProjectID       string `json:"project_id"`
	SourceServiceID string `json:"source_service_id"`
	ServiceType     string `json:"service_type"`
	Mode            string `json:"mode"`
	ExternalRef     string `json:"external_ref,omitempty"`
	Status          string `json:"status"`
	ErrorMsg        string `json:"error_msg,omitempty"`
	CreatedAt       string `json:"created_at,omitempty"`
	UpdatedAt       string `json:"updated_at,omitempty"`
}

// Environment is a project deployment slot (production, staging, dev, pr-*).
type Environment struct {
	ID                  string                `json:"id"`
	OrgID               string                `json:"org_id,omitempty"`
	ProjectID           string                `json:"project_id"`
	Slug                string                `json:"slug"`
	Kind                string                `json:"kind,omitempty"`
	Isolation           string                `json:"isolation"`
	Status              string                `json:"status"`
	SourceEnvironmentID *string               `json:"source_environment_id,omitempty"`
	RunServiceID        *string               `json:"run_service_id,omitempty"`
	RequireApproval     bool                  `json:"require_approval,omitempty"`
	ExpiresAt           string                `json:"expires_at,omitempty"`
	GitBranch           string                `json:"git_branch,omitempty"`
	PRNumber            *int                  `json:"pr_number,omitempty"`
	Metadata            map[string]any        `json:"metadata,omitempty"`
	Resources           []EnvironmentResource `json:"resources,omitempty"`
	CreatedAt           string                `json:"created_at,omitempty"`
	UpdatedAt           string                `json:"updated_at,omitempty"`
}

// CreateEnvironmentRequest creates a new project environment slot.
type CreateEnvironmentRequest struct {
	Slug              string         `json:"slug"`
	Kind              string         `json:"kind,omitempty"`
	Isolation         string         `json:"isolation,omitempty"`
	SourceEnvironment string         `json:"source_environment,omitempty"`
	BranchDatabase    bool           `json:"branch_database,omitempty"`
	RequireApproval   bool           `json:"require_approval,omitempty"`
	TTLHours          *int           `json:"ttl_hours,omitempty"`
	GitBranch         string         `json:"git_branch,omitempty"`
	PRNumber          *int           `json:"pr_number,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
}

// PromoteEnvironmentRequest requests promoting a release into a target environment slot.
type PromoteEnvironmentRequest struct {
	SourceEnvironment string `json:"source_environment"`
	Service           string `json:"service,omitempty"`
	DeploymentID      string `json:"deployment_id,omitempty"`
	ArtifactRef       string `json:"artifact_ref,omitempty"`
	ManifestSHA256    string `json:"manifest_sha256,omitempty"`
	DryRun            bool   `json:"dry_run,omitempty"`
	Message           string `json:"message,omitempty"`
}

// Promotion describes an environment promotion request/execution or dry-run preview.
type Promotion struct {
	ID                  string         `json:"id,omitempty"`
	OrgID               string         `json:"org_id,omitempty"`
	ProjectID           string         `json:"project_id,omitempty"`
	SourceEnvironmentID string         `json:"source_environment_id,omitempty"`
	TargetEnvironmentID string         `json:"target_environment_id,omitempty"`
	ServiceName         string         `json:"service_name,omitempty"`
	ArtifactRef         string         `json:"artifact_ref,omitempty"`
	ManifestSHA256      string         `json:"manifest_sha256,omitempty"`
	Message             string         `json:"message,omitempty"`
	Status              string         `json:"status,omitempty"`
	RequestedByKey      string         `json:"requested_by_key,omitempty"`
	RequestedByActor    string         `json:"requested_by_actor,omitempty"`
	DecidedByKey        *string        `json:"decided_by_key,omitempty"`
	DecidedByActor      *string        `json:"decided_by_actor,omitempty"`
	DecidedAt           *string        `json:"decided_at,omitempty"`
	ErrorMsg            string         `json:"error_msg,omitempty"`
	DryRun              bool           `json:"dry_run,omitempty"`
	SourceEnvironment   *Environment   `json:"source_environment,omitempty"`
	TargetEnvironment   *Environment   `json:"target_environment,omitempty"`
	Diff                map[string]any `json:"diff,omitempty"`
	CreatedAt           string         `json:"created_at,omitempty"`
	UpdatedAt           string         `json:"updated_at,omitempty"`
}

// DNSZone represents an Org-scoped Platform DNS zone.
type DNSZone struct {
	ID                string   `json:"id"`
	OrgID             string   `json:"org_id"`
	Name              string   `json:"name"`
	Authority         string   `json:"authority"`
	PoolLabel         string   `json:"pool_label,omitempty"`
	VanityNameservers []string `json:"vanity_nameservers,omitempty"`
	NSStatus          string   `json:"ns_status"`
	CreatedAt         string   `json:"created_at,omitempty"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
}

// DNSRecord represents a DNS record in a Platform DNS zone.
type DNSRecord struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"`
	Host      string  `json:"host"`
	Value     string  `json:"value"`
	TTL       int     `json:"ttl"`
	Priority  *int    `json:"priority,omitempty"`
	Note      string  `json:"note,omitempty"`
	ManagedBy string  `json:"managed_by,omitempty"`
	BindingID string  `json:"binding_id,omitempty"`
	ProjectID *string `json:"project_id,omitempty"`
	ServiceID *string `json:"service_id,omitempty"`
	Locked    bool    `json:"locked"`
	ReadOnly  bool    `json:"read_only,omitempty"`
}

// DNSRecordMutation creates or updates a DNS record.
type DNSRecordMutation struct {
	Type            string `json:"type"`
	Host            string `json:"host"`
	Value           string `json:"value"`
	TTL             int    `json:"ttl,omitempty"`
	Priority        *int   `json:"priority,omitempty"`
	Note            string `json:"note,omitempty"`
	UpdateNote      bool   `json:"update_note,omitempty"`
	ReplaceRecordID string `json:"replace_record_id,omitempty"`
	Force           bool   `json:"force,omitempty"`
}

// ObjectsSTSRule is a Web-Identity STS policy rule for an Objects service.
type ObjectsSTSRule struct {
	ID               string   `json:"id"`
	OrgID            string   `json:"org_id"`
	ProjectID        string   `json:"project_id"`
	ObjectsServiceID string   `json:"objects_service_id"`
	AuthServiceID    *string  `json:"auth_service_id,omitempty"`
	Name             string   `json:"name"`
	Bucket           string   `json:"bucket"`
	PrefixTemplate   string   `json:"prefix_template"`
	Access           string   `json:"access"`
	AllowedRoles     []string `json:"allowed_roles"`
	MaxTTLSeconds    int      `json:"max_ttl_seconds"`
	Enabled          bool     `json:"enabled"`
	CreatedAt        string   `json:"created_at,omitempty"`
	UpdatedAt        string   `json:"updated_at,omitempty"`
}

// SecretSink describes an eligible project Secrets sink target.
type SecretSink struct {
	TargetServiceID   string         `json:"target_service_id"`
	Name              string         `json:"name"`
	Status            string         `json:"status"`
	Eligible          bool           `json:"eligible"`
	Schema            map[string]any `json:"schema,omitempty"`
	UnavailableReason string         `json:"unavailable_reason,omitempty"`
}

// SecretExportDestination names a destination inside a target Secrets service.
type SecretExportDestination struct {
	Namespace string `json:"namespace,omitempty"`
	Path      string `json:"path"`
	Field     string `json:"field"`
}

// CreateSecretExportRequest requests a value-free cross-product secret export.
type CreateSecretExportRequest struct {
	SourceServiceID  string                  `json:"source_service_id"`
	SourceKind       string                  `json:"source_kind"`
	SourceResourceID string                  `json:"source_resource_id,omitempty"`
	TargetServiceID  string                  `json:"target_service_id"`
	Destination      SecretExportDestination `json:"destination"`
	Mode             string                  `json:"mode"`
	ExpectedVersion  string                  `json:"expected_version,omitempty"`
}

// SecretExport is the value-free secret export ledger record.
type SecretExport struct {
	ID                   string `json:"id"`
	OrgID                string `json:"org_id"`
	ProjectID            string `json:"project_id"`
	SourceServiceID      string `json:"source_service_id"`
	SourceKind           string `json:"source_kind"`
	SourceResourceID     string `json:"source_resource_id,omitempty"`
	SourceGeneration     int64  `json:"source_generation"`
	TargetServiceID      string `json:"target_service_id"`
	DestinationNamespace string `json:"destination_namespace,omitempty"`
	DestinationPath      string `json:"destination_path"`
	DestinationField     string `json:"destination_field"`
	Mode                 string `json:"mode"`
	TargetVersion        string `json:"target_version,omitempty"`
	State                string `json:"state"`
	ErrorCode            string `json:"error_code,omitempty"`
	AttemptCount         int    `json:"attempt_count"`
	RequestID            string `json:"request_id,omitempty"`
	WrittenAt            string `json:"written_at,omitempty"`
	CreatedAt            string `json:"created_at,omitempty"`
	UpdatedAt            string `json:"updated_at,omitempty"`
}

// CDCStream is a PostgreSQL logical-replication CDC stream targeting Realtime or Search.
type CDCStream struct {
	ID              string         `json:"id"`
	OrgID           string         `json:"org_id"`
	ProjectID       string         `json:"project_id"`
	SourceServiceID string         `json:"source_service_id"`
	TargetServiceID string         `json:"target_service_id"`
	SinkKind        string         `json:"sink_kind"`
	PublicationName string         `json:"publication_name"`
	SlotName        string         `json:"slot_name"`
	Tables          []string       `json:"tables"`
	Config          map[string]any `json:"config"`
	Status          string         `json:"status"`
	LastLSN         string         `json:"last_lsn,omitempty"`
	ErrorMsg        string         `json:"error,omitempty"`
	CreatedAt       string         `json:"created_at,omitempty"`
	UpdatedAt       string         `json:"updated_at,omitempty"`
}

// CreateCDCStreamRequest creates a new PostgreSQL logical-replication CDC stream.
type CreateCDCStreamRequest struct {
	SourceServiceID string         `json:"source_service_id"`
	TargetServiceID string         `json:"target_service_id"`
	SinkKind        string         `json:"sink_kind"`
	PublicationName string         `json:"publication_name,omitempty"`
	SlotName        string         `json:"slot_name"`
	Tables          []string       `json:"tables"`
	Config          map[string]any `json:"config,omitempty"`
}

// --- API Methods ------------------------------------------------------------

// ListProjects lists all projects accessible to the configured key.
func (c *Client) ListProjects(ctx context.Context) ([]Project, error) {
	var resp struct {
		Projects []Project `json:"projects"`
	}
	if err := c.call(ctx, "ListProjects", http.MethodGet, "/v1/projects", nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Projects == nil {
		return []Project{}, nil
	}
	return resp.Projects, nil
}

// GetProject returns a single project by ID.
func (c *Client) GetProject(ctx context.Context, projectID string) (*Project, error) {
	var p Project
	path := "/v1/projects/" + url.PathEscape(projectID)
	if err := c.call(ctx, "GetProject", http.MethodGet, path, nil, nil, false, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListServices lists all services in projectID.
func (c *Client) ListServices(ctx context.Context, projectID string) ([]Service, error) {
	var resp struct {
		Services []Service `json:"services"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/services"
	if err := c.call(ctx, "ListServices", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Services == nil {
		return []Service{}, nil
	}
	return resp.Services, nil
}

// GetService returns one service in projectID (optionally requesting live probe data).
func (c *Client) GetService(ctx context.Context, projectID, serviceID string, live bool) (*Service, error) {
	var s Service
	var q url.Values
	if live {
		q = url.Values{"live": {"1"}}
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/services/" + url.PathEscape(serviceID)
	if err := c.call(ctx, "GetService", http.MethodGet, path, q, nil, false, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// InvokeAction executes a customer-safe action against a project service.
func (c *Client) InvokeAction(ctx context.Context, projectID, serviceID, action string, body map[string]any) (*ActionResponse, error) {
	if body == nil {
		body = map[string]any{}
	}
	var out ActionResponse
	path := "/v1/projects/" + url.PathEscape(projectID) + "/services/" + url.PathEscape(serviceID) + "/actions/" + url.PathEscape(action)
	if err := c.call(ctx, "InvokeAction:"+action, http.MethodPost, path, nil, body, true, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendMail sends a transactional email through a project's Mail service facade.
func (c *Client) SendMail(ctx context.Context, projectID, serviceID string, req MailSendRequest) (map[string]any, error) {
	var out map[string]any
	path := "/v1/projects/" + url.PathEscape(projectID) + "/services/" + url.PathEscape(serviceID) + "/mail/send"
	if err := c.call(ctx, "SendMail", http.MethodPost, path, nil, req, true, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListEnvironments lists deployment environment slots in projectID.
func (c *Client) ListEnvironments(ctx context.Context, projectID string) ([]Environment, error) {
	var resp struct {
		Environments []Environment `json:"environments"`
		Items        []Environment `json:"items"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments"
	if err := c.call(ctx, "ListEnvironments", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Environments != nil {
		return resp.Environments, nil
	}
	if resp.Items != nil {
		return resp.Items, nil
	}
	return []Environment{}, nil
}

// GetEnvironment returns one environment slot by slug or ID, unwrapping
// {"environment": ..., "resources": [...]}.
func (c *Client) GetEnvironment(ctx context.Context, projectID, slot string) (*Environment, error) {
	var resp struct {
		Environment Environment           `json:"environment"`
		Resources   []EnvironmentResource `json:"resources"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments/" + url.PathEscape(slot)
	if err := c.call(ctx, "GetEnvironment", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	env := resp.Environment
	env.Resources = resp.Resources
	return &env, nil
}

// CreateEnvironment creates a new environment slot in projectID, unwrapping
// {"environment": ...}.
func (c *Client) CreateEnvironment(ctx context.Context, projectID string, req CreateEnvironmentRequest) (*Environment, error) {
	var resp struct {
		Environment Environment `json:"environment"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments"
	if err := c.call(ctx, "CreateEnvironment", http.MethodPost, path, nil, req, true, &resp); err != nil {
		return nil, err
	}
	return &resp.Environment, nil
}

// DeleteEnvironment deletes an environment slot in projectID.
func (c *Client) DeleteEnvironment(ctx context.Context, projectID, slot string) error {
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments/" + url.PathEscape(slot)
	return c.call(ctx, "DeleteEnvironment", http.MethodDelete, path, nil, nil, true, nil)
}

// PromoteEnvironment initiates (or dry-runs) a promotion into targetEnv from
// req.SourceEnvironment, unwrapping either {"promotion": ...} or the dry-run
// response {"dry_run": true, "source_environment": ..., "target_environment": ..., "diff": ...}.
func (c *Client) PromoteEnvironment(ctx context.Context, projectID, targetEnv string, req PromoteEnvironmentRequest) (*Promotion, error) {
	var resp struct {
		Promotion         *Promotion     `json:"promotion"`
		DryRun            bool           `json:"dry_run"`
		SourceEnvironment *Environment   `json:"source_environment"`
		TargetEnvironment *Environment   `json:"target_environment"`
		Diff              map[string]any `json:"diff"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments/" + url.PathEscape(targetEnv) + "/promote"
	if err := c.call(ctx, "PromoteEnvironment", http.MethodPost, path, nil, req, true, &resp); err != nil {
		return nil, err
	}
	if resp.Promotion != nil {
		return resp.Promotion, nil
	}
	out := &Promotion{
		ProjectID:         projectID,
		ServiceName:       req.Service,
		ArtifactRef:       firstNonEmpty(req.ArtifactRef, req.DeploymentID),
		ManifestSHA256:    req.ManifestSHA256,
		Message:           req.Message,
		DryRun:            resp.DryRun,
		SourceEnvironment: resp.SourceEnvironment,
		TargetEnvironment: resp.TargetEnvironment,
		Diff:              resp.Diff,
	}
	if resp.DryRun {
		out.Status = "dry_run"
	}
	if resp.SourceEnvironment != nil {
		out.SourceEnvironmentID = resp.SourceEnvironment.ID
	}
	if resp.TargetEnvironment != nil {
		out.TargetEnvironmentID = resp.TargetEnvironment.ID
	}
	return out, nil
}

// ApprovePromotion approves a pending gated environment promotion targeting targetEnv.
func (c *Client) ApprovePromotion(ctx context.Context, projectID, targetEnv, promotionID, message string) (*Promotion, error) {
	if targetEnv == "" {
		targetEnv = "production"
	}
	var resp struct {
		Promotion Promotion `json:"promotion"`
	}
	body := map[string]any{}
	if message != "" {
		body["message"] = message
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments/" + url.PathEscape(targetEnv) + "/promotions/" + url.PathEscape(promotionID) + "/approve"
	if err := c.call(ctx, "ApprovePromotion", http.MethodPost, path, nil, body, true, &resp); err != nil {
		return nil, err
	}
	return &resp.Promotion, nil
}

// RejectPromotion rejects a pending gated environment promotion targeting targetEnv.
func (c *Client) RejectPromotion(ctx context.Context, projectID, targetEnv, promotionID, reason string) (*Promotion, error) {
	if targetEnv == "" {
		targetEnv = "production"
	}
	var resp struct {
		Promotion Promotion `json:"promotion"`
	}
	body := map[string]any{}
	if reason != "" {
		body["reason"] = reason
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/environments/" + url.PathEscape(targetEnv) + "/promotions/" + url.PathEscape(promotionID) + "/reject"
	if err := c.call(ctx, "RejectPromotion", http.MethodPost, path, nil, body, true, &resp); err != nil {
		return nil, err
	}
	return &resp.Promotion, nil
}

// ListDNSZones lists Org-scoped Platform DNS zones.
func (c *Client) ListDNSZones(ctx context.Context, orgID string) ([]DNSZone, error) {
	var resp struct {
		Zones []DNSZone `json:"zones"`
	}
	var q url.Values
	if orgID != "" {
		q = url.Values{"org_id": {orgID}}
	}
	if err := c.call(ctx, "ListDNSZones", http.MethodGet, "/v1/dns/zones", q, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Zones == nil {
		return []DNSZone{}, nil
	}
	return resp.Zones, nil
}

// ListDNSRecords lists DNS records for a Platform DNS zone.
func (c *Client) ListDNSRecords(ctx context.Context, zoneID, orgID string) ([]DNSRecord, error) {
	var resp struct {
		Records []DNSRecord `json:"records"`
	}
	var q url.Values
	if orgID != "" {
		q = url.Values{"org_id": {orgID}}
	}
	path := "/v1/dns/zones/" + url.PathEscape(zoneID) + "/records"
	if err := c.call(ctx, "ListDNSRecords", http.MethodGet, path, q, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Records == nil {
		return []DNSRecord{}, nil
	}
	return resp.Records, nil
}

// UpsertDNSRecord creates or updates a DNS record in zoneID.
func (c *Client) UpsertDNSRecord(ctx context.Context, zoneID, orgID string, req DNSRecordMutation) (*DNSRecord, error) {
	var rec DNSRecord
	var q url.Values
	if orgID != "" {
		q = url.Values{"org_id": {orgID}}
	}
	path := "/v1/dns/zones/" + url.PathEscape(zoneID) + "/records"
	if err := c.call(ctx, "UpsertDNSRecord", http.MethodPost, path, q, req, true, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// DeleteDNSRecord deletes a DNS record in zoneID.
func (c *Client) DeleteDNSRecord(ctx context.Context, zoneID, recordID, orgID string, force bool) error {
	q := url.Values{}
	if orgID != "" {
		q.Set("org_id", orgID)
	}
	if force {
		q.Set("force", "true")
	}
	path := "/v1/dns/zones/" + url.PathEscape(zoneID) + "/records/" + url.PathEscape(recordID)
	return c.call(ctx, "DeleteDNSRecord", http.MethodDelete, path, q, nil, true, nil)
}

// ListObjectsSTSRules lists Objects Web-Identity STS policy rules for serviceID.
func (c *Client) ListObjectsSTSRules(ctx context.Context, projectID, serviceID string) ([]ObjectsSTSRule, error) {
	var resp struct {
		Rules []ObjectsSTSRule `json:"rules"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/services/" + url.PathEscape(serviceID) + "/sts-rules"
	if err := c.call(ctx, "ListObjectsSTSRules", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Rules == nil {
		return []ObjectsSTSRule{}, nil
	}
	return resp.Rules, nil
}

// ListSecretSinks lists eligible Secrets sink targets in projectID.
func (c *Client) ListSecretSinks(ctx context.Context, projectID string) ([]SecretSink, error) {
	var resp struct {
		Sinks []SecretSink `json:"sinks"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/secret-sinks"
	if err := c.call(ctx, "ListSecretSinks", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Sinks == nil {
		return []SecretSink{}, nil
	}
	return resp.Sinks, nil
}

// ListSecretExports lists cross-product secret exports in projectID.
func (c *Client) ListSecretExports(ctx context.Context, projectID string) ([]SecretExport, error) {
	var resp struct {
		Exports []SecretExport `json:"exports"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/secret-exports"
	if err := c.call(ctx, "ListSecretExports", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Exports == nil {
		return []SecretExport{}, nil
	}
	return resp.Exports, nil
}

// CreateSecretExport submits a value-free cross-product secret export job,
// unwrapping {"export": ...}.
func (c *Client) CreateSecretExport(ctx context.Context, projectID string, req CreateSecretExportRequest) (*SecretExport, error) {
	var resp struct {
		Export SecretExport `json:"export"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/secret-exports"
	if err := c.call(ctx, "CreateSecretExport", http.MethodPost, path, nil, req, true, &resp); err != nil {
		return nil, err
	}
	return &resp.Export, nil
}

// ListCDCStreams lists PostgreSQL logical-replication CDC streams in projectID.
func (c *Client) ListCDCStreams(ctx context.Context, projectID string) ([]CDCStream, error) {
	var resp struct {
		Streams []CDCStream `json:"streams"`
	}
	path := "/v1/projects/" + url.PathEscape(projectID) + "/cdc-streams"
	if err := c.call(ctx, "ListCDCStreams", http.MethodGet, path, nil, nil, false, &resp); err != nil {
		return nil, err
	}
	if resp.Streams == nil {
		return []CDCStream{}, nil
	}
	return resp.Streams, nil
}

// CreateCDCStream creates a PostgreSQL logical-replication CDC stream in projectID.
func (c *Client) CreateCDCStream(ctx context.Context, projectID string, req CreateCDCStreamRequest) (*CDCStream, error) {
	var stream CDCStream
	path := "/v1/projects/" + url.PathEscape(projectID) + "/cdc-streams"
	if err := c.call(ctx, "CreateCDCStream", http.MethodPost, path, nil, req, true, &stream); err != nil {
		return nil, err
	}
	return &stream, nil
}

// DeleteCDCStream deletes a PostgreSQL logical-replication CDC stream in projectID.
func (c *Client) DeleteCDCStream(ctx context.Context, projectID, streamID string) error {
	path := "/v1/projects/" + url.PathEscape(projectID) + "/cdc-streams/" + url.PathEscape(streamID)
	return c.call(ctx, "DeleteCDCStream", http.MethodDelete, path, nil, nil, true, nil)
}

// --- Transport & Retries ----------------------------------------------------

func (c *Client) call(ctx context.Context, op, method, path string, query url.Values, body any, mutation bool, out any) error {
	target := c.baseURL + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	requestID := newUUID()
	idem := ""
	if mutation {
		idem = newUUID()
	}
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("platform: %s: encode request: %w", op, err)
		}
		payload = b
	}

	for attempt := 1; ; attempt++ {
		var r io.Reader
		if payload != nil {
			r = bytes.NewReader(payload)
		}
		actx, cancel := ctx, func() {}
		if c.timeout > 0 {
			actx, cancel = context.WithTimeout(ctx, c.timeout)
		}
		req, err := http.NewRequestWithContext(actx, method, target, r)
		if err != nil {
			cancel()
			return fmt.Errorf("platform: %s: %w", op, err)
		}
		for k, v := range c.headers {
			req.Header.Set(k, v)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("X-Request-Id", requestID)
		req.Header.Set("User-Agent", c.agent)
		req.Header.Set("Accept", "application/json")
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if idem != "" {
			req.Header.Set("Idempotency-Key", idem)
		}

		resp, err := c.hc.Do(req)
		if err != nil {
			timedOut := ctx.Err() == nil && errors.Is(actx.Err(), context.DeadlineExceeded)
			cancel()
			if ctx.Err() != nil {
				return ctx.Err()
			}
			connErr := &ConnectionError{Operation: op, RequestID: requestID, Attempts: attempt, TimedOut: timedOut, Err: err}
			if attempt > c.maxRetries {
				return connErr
			}
			if err := sleepCtx(ctx, backoff(attempt)); err != nil {
				return err
			}
			continue
		}

		if resp.StatusCode/100 == 2 {
			data, readErr := io.ReadAll(resp.Body)
			resp.Body.Close()
			cancel()
			if readErr != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				connErr := &ConnectionError{Operation: op, RequestID: requestID, Attempts: attempt, Err: readErr}
				if attempt > c.maxRetries {
					return connErr
				}
				if err := sleepCtx(ctx, backoff(attempt)); err != nil {
					return err
				}
				continue
			}
			if out == nil || len(bytes.TrimSpace(data)) == 0 {
				return nil
			}
			if err := json.Unmarshal(data, out); err != nil {
				return unexpectedError(resp, firstNonEmpty(resp.Header.Get("X-Request-Id"), requestID), attempt, data)
			}
			return nil
		}

		data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		resp.Body.Close()
		cancel()
		apiErr := decodeAPIError(resp, firstNonEmpty(resp.Header.Get("X-Request-Id"), requestID), attempt, data)
		if attempt > c.maxRetries || !retryStatuses[resp.StatusCode] {
			return apiErr
		}
		wait, ok := retryDelay(resp, attempt)
		if !ok {
			return apiErr
		}
		if err := sleepCtx(ctx, wait); err != nil {
			return err
		}
	}
}

func decodeAPIError(resp *http.Response, requestID string, attempts int, body []byte) *Error {
	var wire struct {
		Error     string `json:"error"`
		Code      string `json:"code"`
		Message   string `json:"message"`
		Title     string `json:"title"`
		Detail    string `json:"detail"`
		RequestID string `json:"request_id"`
	}
	if json.Unmarshal(body, &wire) == nil && (wire.Error != "" || wire.Message != "" || wire.Detail != "" || wire.Title != "") {
		msg := firstNonEmpty(wire.Detail, wire.Error, wire.Message, wire.Title)
		code := wire.Code
		if code == "" {
			code = statusCodeName(resp.StatusCode)
		}
		reqID := firstNonEmpty(wire.RequestID, requestID)
		return &Error{
			Status:    resp.StatusCode,
			Code:      code,
			Message:   msg,
			RequestID: reqID,
			Retryable: retryStatuses[resp.StatusCode],
			Attempts:  attempts,
		}
	}
	return unexpectedError(resp, requestID, attempts, body)
}

func unexpectedError(resp *http.Response, requestID string, attempts int, body []byte) *Error {
	snippet := strings.Join(strings.Fields(string(body)), " ")
	if len(snippet) > 200 {
		snippet = snippet[:200]
	}
	msg := fmt.Sprintf("unexpected response (%s)", resp.Status)
	if snippet != "" {
		msg += ": " + snippet
	}
	return &Error{
		Status:    resp.StatusCode,
		Code:      "unexpected_response",
		Message:   msg,
		RequestID: requestID,
		Retryable: retryStatuses[resp.StatusCode],
		Attempts:  attempts,
	}
}

func statusCodeName(status int) string {
	switch status {
	case 400:
		return "bad_request"
	case 401:
		return "unauthenticated"
	case 403:
		return "forbidden"
	case 404:
		return "not_found"
	case 409:
		return "conflict"
	case 422:
		return "unprocessable_entity"
	case 429:
		return "rate_limited"
	case 501:
		return "not_implemented"
	case 502:
		return "bad_gateway"
	case 503:
		return "service_unavailable"
	case 504:
		return "gateway_timeout"
	default:
		return fmt.Sprintf("http_%d", status)
	}
}

func retryDelay(resp *http.Response, attempt int) (time.Duration, bool) {
	if h := strings.TrimSpace(resp.Header.Get("Retry-After")); h != "" {
		if secs, err := strconv.ParseFloat(h, 64); err == nil && secs >= 0 {
			d := time.Duration(secs * float64(time.Second))
			return d, d <= maxRetryAfter
		}
		if t, err := http.ParseTime(h); err == nil {
			d := max(0, time.Until(t))
			return d, d <= maxRetryAfter
		}
	}
	return backoff(attempt), true
}

func backoff(attempt int) time.Duration {
	base := min(8*time.Second, backoffBase<<min(max(0, attempt-1), 5))
	return min(8*time.Second, time.Duration(float64(base)*(0.75+rand.Float64()*0.5)))
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func newUUID() string {
	var b [16]byte
	if _, err := crand.Read(b[:]); err != nil {
		panic("platform: no randomness: " + err.Error())
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
