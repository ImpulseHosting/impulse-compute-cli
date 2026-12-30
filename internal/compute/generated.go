// Code generated from the Compute API's OpenAPI document. DO NOT EDIT.

package compute

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

var (
	_ = json.RawMessage(nil)
	_ io.Reader
	_ = strconv.Itoa
)

type Environment struct {
	ID     TypedID `json:"id"`
	Name   string  `json:"name"`
	Region string  `json:"region"`
	State  string  `json:"state"`
	Plan   string  `json:"plan"`
	Limits Limits  `json:"limits"`
	// EgressIPs: Current egress addresses (for allowlisting at third parties).
	EgressIPs []string `json:"egress_ips,omitempty"`
	// Restrictions an operator has applied (for example after an abuse report), with the notice text
	// and expiry. Shown honestly; empty when none.
	Restrictions []EnvironmentRestrictionsItem `json:"restrictions,omitempty"`
	// Key: The key this request came with, so its holder sees what it may do and until when. Null for
	// a call that came with no key of its own.
	Key *EnvironmentKey `json:"key,omitempty"`
}

type TypedID = string

type Limits struct {
	ConcurrentVCPU      *float64  `json:"concurrent_vcpu,omitempty"`
	ConcurrentMemoryMb  *int64    `json:"concurrent_memory_mb,omitempty"`
	Services            *int64    `json:"services,omitempty"`
	ConcurrentSandboxes *int64    `json:"concurrent_sandboxes,omitempty"`
	SandboxHoursMonth   *float64  `json:"sandbox_hours_month,omitempty"`
	BuildMinutesMonth   *float64  `json:"build_minutes_month,omitempty"`
	MaxSandboxTTL       *Duration `json:"max_sandbox_ttl,omitempty"`
	// DiskGb: The disk the environment may keep, in GiB: its memory snapshots and its images, as
	// used.disk_gb counts them. At or past it, new services, deployments, jobs, job versions,
	// templates and sandboxes are refused (429 quota_exceeded naming disk_gb) until disk is freed or
	// the limit is raised; what exists keeps working (services serve, sleep and wake, sandboxes pause
	// and resume, rollbacks, restarts and runs go on, and anything may be deleted).
	DiskGb             *float64  `json:"disk_gb,omitempty"`
	IdleSuspendMinimum *Duration `json:"idle_suspend_minimum,omitempty"`
	// SandboxCreatesPerMinute: Sandboxes the environment may create in any minute.
	SandboxCreatesPerMinute *int64 `json:"sandbox_creates_per_minute,omitempty"`
	// MaxFileTransferMb: The largest single file upload or download to or from a sandbox.
	MaxFileTransferMb *int64 `json:"max_file_transfer_mb,omitempty"`
	// Sandboxes the environment may have at once, awake or asleep.
	Sandboxes *int64 `json:"sandboxes,omitempty"`
	// Templates: Custom sandbox templates the environment may keep.
	Templates *int64 `json:"templates,omitempty"`
	// CustomDomains: Custom domains the environment may keep.
	CustomDomains *int64 `json:"custom_domains,omitempty"`
	// Schedules the environment's jobs may have, across them.
	Schedules *int64 `json:"schedules,omitempty"`
	// GitRepoMb: A repository's stored size on the Impulse git remote.
	GitRepoMb *int64 `json:"git_repo_mb,omitempty"`
	// GitPushMb: The largest single push to the Impulse git remote.
	GitPushMb *int64 `json:"git_push_mb,omitempty"`
	// GitPushesPerHour: Pushes to the Impulse git remote the environment may make in any hour.
	GitPushesPerHour *int64 `json:"git_pushes_per_hour,omitempty"`
	// TraceUnitsDay: Trace units the environment may keep in a UTC day: a span of up to 2 KiB as
	// stored is one.
	TraceUnitsDay *int64 `json:"trace_units_day,omitempty"`
	// Previews: Pull requests' previews the environment may keep open at once; they count toward no
	// services.
	Previews *int64 `json:"previews,omitempty"`
	// EgressGbMonth: The environment's egress allowance: what its workloads may send in a calendar
	// month (UTC), in GB (a billion bytes), before their outbound traffic is slowed. An egress pack
	// raises it.
	EgressGbMonth *float64 `json:"egress_gb_month,omitempty"`
	// EgressSlowedMbps: Past the egress allowance, the rate the workloads' outbound traffic is slowed
	// to, in megabits a second, shared between them (each keeps at least 0.1), until the allowance is
	// raised or the month ends.
	EgressSlowedMbps *float64 `json:"egress_slowed_mbps,omitempty"`
	// CiRunnerConcurrency: Maximum concurrent ephemeral Firecracker CI runner microVMs active at once
	// across all runner pools in the environment. Jobs arriving while all slots are busy remain queued
	// up to 15 minutes and auto-dispatch as slots free up.
	CiRunnerConcurrency *int64 `json:"ci_runner_concurrency,omitempty"`
	// CiRunnerMinutesMonth: Monthly hard cap of normalized 4-vCPU CI runner minutes (UTC calendar
	// month). An alert fires at 80% usage and new runner launches are blocked at 100% with $0 overage
	// charges until a CI Runner Pack is added or the month resets.
	CiRunnerMinutesMonth *int64 `json:"ci_runner_minutes_month,omitempty"`
	// CiRunnerMaxVCPU: Largest single ephemeral CI runner VM vCPU profile allowed (2, 4, 8, or 16
	// vCPU). Base plans include 2/4/8 vCPU; CI Runner Packs unlock up to 16 vCPU.
	CiRunnerMaxVCPU *int64 `json:"ci_runner_max_vcpu,omitempty"`
	// AlwaysOnAllowed: Whether services may stay always on (idle_suspend null).
	AlwaysOnAllowed *bool `json:"always_on_allowed,omitempty"`
}

type Duration = string

type EnvironmentRestrictionsItem struct {
	Type   string  `json:"type"`
	Target *string `json:"target,omitempty"`
	Notice *string `json:"notice,omitempty"`
	// Since: An RFC 3339 time.
	Since string `json:"since"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

// EnvironmentKey: The key this request came with, so its holder sees what it may do and until when.
// Null for a call that came with no key of its own.
type EnvironmentKey struct {
	// ID: The key's ID: the actor its audit events name.
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt *string `json:"expires_at"`
}

type CreateUploadRequest struct {
	SizeBytes int64  `json:"size_bytes"`
	SHA256    SHA256 `json:"sha256"`
	// ContentType: A source archive, or an executable for the binary builder. Informational: the
	// builder reads the bytes.
	ContentType *string `json:"content_type,omitempty"`
}

type SHA256 = string

type Upload struct {
	ID TypedID `json:"id"`
	// PutURL: Presigned PUT for exactly size_bytes bytes (its length is signed). One deployment can
	// take the upload; its bytes must hash as sha256.
	PutURL string `json:"put_url"`
	// PutHeaders: Headers the PUT must send: Content-Length.
	PutHeaders map[string]string `json:"put_headers,omitempty"`
	SizeBytes  *int64            `json:"size_bytes,omitempty"`
	SHA256     *SHA256           `json:"sha256,omitempty"`
	State      *string           `json:"state,omitempty"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt string `json:"expires_at"`
}

type ServicePage struct {
	Items      []Service `json:"items"`
	NextCursor *string   `json:"next_cursor"`
}

type Service struct {
	ID    TypedID `json:"id"`
	Name  string  `json:"name"`
	Kind  string  `json:"kind"`
	State string  `json:"state"`
	// URL: Null for workers. At this URL, a cookie the service's answer sets is its own hostname's
	// alone (any Domain attribute is dropped), and a Clear-Site-Data header is dropped.
	URL               *string  `json:"url,omitempty"`
	CurrentDeployment *string  `json:"current_deployment,omitempty"`
	Runtime           *Runtime `json:"runtime,omitempty"`
	// HealthCheck: HTTP services only.
	HealthCheck      *ServiceHealthCheck `json:"health_check,omitempty"`
	Scaling          *Scaling            `json:"scaling,omitempty"`
	Rollout          *Rollout            `json:"rollout,omitempty"`
	RunningInstances *int64              `json:"running_instances,omitempty"`
	IdleSuspend      *string             `json:"idle_suspend,omitempty"`
	Bindings         []WorkloadBinding   `json:"bindings,omitempty"`
	BindingRotation  *string             `json:"binding_rotation,omitempty"`
	// CustomDomains: The hostnames of the active custom domains serving it (a domain's state is at
	// /domains?service=).
	CustomDomains  []string `json:"custom_domains,omitempty"`
	FirewallPolicy *string  `json:"firewall_policy,omitempty"`
	// Functions: A function service's functions, as its active deployment serves them (empty before
	// its first deployment is active); absent for other kinds.
	Functions []FunctionInfo `json:"functions,omitempty"`
	// Warnings: A function service's: what its functions do that its settings may not make plain (a
	// function whose verify_jwt is on, with no Impulse Auth binding to verify its callers by, refuses
	// every caller); absent for other kinds.
	Warnings []string `json:"warnings,omitempty"`
	// PreviewOf: A pull request's preview alone: the name of the service it previews. A preview
	// follows its service, and the platform alone changes it: a change, a deployment, an activation, a
	// restart, a schedule, a custom domain or a variable scoped to its name is refused (409
	// preview_managed); DELETE /services/{service}/previews/{pull_request} removes it.
	PreviewOf *string `json:"preview_of,omitempty"`
	// PullRequest: A pull request's preview alone: its pull request's number.
	PullRequest *int64 `json:"pull_request,omitempty"`
	Revision    string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type Runtime struct {
	// VCPU: 0.25, 0.5, 0.75 or a whole number of vCPUs up to 32. A fraction runs as one vCPU limited
	// to that share of a CPU's time.
	VCPU     *float64 `json:"vcpu,omitempty"`
	MemoryMb *int64   `json:"memory_mb,omitempty"`
	Command  []string `json:"command,omitempty"`
	// Port: Defaults to $PORT (8080).
	Port *int64 `json:"port,omitempty"`
}

// ServiceHealthCheck: HTTP services only.
type ServiceHealthCheck struct {
	// Path: Absent: a TCP connect to the port.
	Path           *string `json:"path,omitempty"`
	TimeoutSeconds *int64  `json:"timeout_seconds,omitempty"`
}

// Scaling: Concurrency autoscaling. min_instances 0 = scale to zero. Workers scale manually (min =
// max).
type Scaling struct {
	// MinInstances: Default: `1`
	MinInstances *int64 `json:"min_instances,omitempty"`
	// MaxInstances: Default: `1`
	MaxInstances *int64 `json:"max_instances,omitempty"`
	// TargetConcurrency: In-flight requests per instance before scaling out. Default: `50`
	TargetConcurrency *int64    `json:"target_concurrency,omitempty"`
	ScaleInCooldown   *Duration `json:"scale_in_cooldown,omitempty"`
}

type Rollout struct {
	// Strategy: Default: `all_at_once`
	Strategy *string `json:"strategy,omitempty"`
	// Steps: Traffic percentages for a canary, e.g. [10, 50, 100].
	Steps        []int64   `json:"steps,omitempty"`
	StepInterval *Duration `json:"step_interval,omitempty"`
	// MaxErrorRate: Roll back if the canary's error rate (5xx responses and failed requests at the
	// gateway) exceeds this, through its steps and its rollback window.
	MaxErrorRate *float64 `json:"max_error_rate,omitempty"`
}

// WorkloadBinding: A binding the workload uses. A binding deleted since is not listed. Its
// generation names the credential the binding has now; generation_in_use, the oldest one an
// instance of the workload still running, or asleep to resume, booted with (a stopped one, or one
// asleep that its next wake boots cold, takes the binding as it is then). A generation pushed again
// with the same values (renumbered) brings nothing new: an instance booted with the earlier number
// is not stale.
type WorkloadBinding struct {
	Binding string `json:"binding"`
	Access  string `json:"access"`
	// Generation: The bound service's credential generation the binding has now.
	Generation string `json:"generation"`
	// GenerationInUse: The oldest generation the workload's instances booted with; null when none
	// runs.
	GenerationInUse *string `json:"generation_in_use"`
	// Stale: An instance of the workload booted with the binding's values older than they are now.
	Stale bool `json:"stale"`
	// Prefix: The prefix of its bucket the workload's keys reach (a per-workload storage binding's
	// opt-in alone).
	Prefix *string `json:"prefix,omitempty"`
	// Previews: Marked for its pull requests' previews too (a service's opt-in alone; absent:
	// unmarked).
	Previews *bool `json:"previews,omitempty"`
	// Shadowed: The binding's variables the workload does not take from it: the workload's own
	// variable of the name replaces them (a deployed service's as its current deployment has its
	// variables, which its instances' next boots take; any other workload's as its variables are now),
	// or an earlier binding that gives it does.
	Shadowed []string `json:"shadowed"`
}

type FunctionInfo struct {
	// Name: Served at /functions/v1/<name> and /<name>.
	Name string `json:"name"`
	// VerifyJWT: A caller must present a token the service verifies; false: anyone may call it
	// (supabase/config.toml's verify_jwt).
	VerifyJWT bool `json:"verify_jwt"`
}

type ServiceCreate struct {
	Name Name `json:"name"`
	// Kind: `http` serves $PORT; `worker` has no inbound port (consumers, pipelines); neither has a
	// wall-clock limit. `function` serves each function of a Supabase-shaped functions tree
	// (supabase/functions/<name>/ or functions/<name>/) at /functions/v1/<name> and /<name> on its
	// hostname, built by the functions builder from an upload: it takes no command, port or
	// health_check (the platform runs its runtime and checks that each function starts), at least 512
	// MB of memory, and the runtime's own limits (a request idle for 150 s, a worker running for 400
	// s). A function whose verify_jwt is on (the default; supabase/config.toml can turn it off)
	// answers 401 to a caller whose token is not verified, before the service is woken. Default:
	// `http`
	Kind    *string  `json:"kind,omitempty"`
	Runtime *Runtime `json:"runtime,omitempty"`
	Scaling *Scaling `json:"scaling,omitempty"`
	Rollout *Rollout `json:"rollout,omitempty"`
	// IdleSuspend: Suspend after this idle duration (e.g. "5m") when min_instances is 0; null =
	// always-on (plan permitting).
	IdleSuspend *string                   `json:"idle_suspend,omitempty"`
	HealthCheck *ServiceCreateHealthCheck `json:"health_check,omitempty"`
	// Bindings: The environment's bindings (GET /bindings) the service uses, in order. Each one's
	// variables join the service's environment: a binding's variable replaces the environment-wide
	// variable of the same name, and the service's own variable replaces the binding's. Two bindings
	// that give the same variable are refused. Each binding counts against what one workload takes at
	// a binding's most (32 variables, 32 KiB). A binding's egress grants (the addresses and ports its
	// service is reached at) join an allowlist firewall policy's pairs, so under an allowlist each
	// binding also counts at a binding's most grants (16) against the names and address:port pairs one
	// workload's policy takes (256); an open policy reaches them already, and none reaches nothing. A
	// change of the service's policy also counts its deployments that still run, or are on their way,
	// with the bindings each uses. A function service also gets its auth binding's SUPABASE_ANON_KEY
	// and SUPABASE_SERVICE_ROLE_KEY as SUPABASE_PUBLISHABLE_KEY and SUPABASE_SECRET_KEY, and each as
	// SUPABASE_PUBLISHABLE_KEYS and SUPABASE_SECRET_KEYS ({"default":"KEY"}, the single-key variable's
	// key), and its first database binding's URL as SUPABASE_DB_URL, each where no variable of the
	// name is set otherwise (its own, the environment's, a binding's), and while its environment stays
	// within what one workload takes.
	Bindings []BindingRef `json:"bindings,omitempty"`
	// BindingRotation: How a binding's new credential (or its deletion) reaches the service. roll: a
	// deployment of its own, a copy of its current one (its image, variables and settings as deployed,
	// without canary steps), its instances booting with the new credential, once any deployment on its
	// way has settled and a new one's rollback window has passed; the instances still running the old
	// one then go (drained first). A service asleep is not woken: its next wake boots it cold with the
	// new one. notify: nothing restarts, and the service's bindings say which one it runs older values
	// of until its next deployment. Default: `roll`
	BindingRotation *string `json:"binding_rotation,omitempty"`
	// FirewallPolicy: Default: `open`
	FirewallPolicy *string `json:"firewall_policy,omitempty"`
}

type Name = string

type ServiceCreateHealthCheck struct {
	Path *string `json:"path,omitempty"`
	// TimeoutSeconds: Default: `5`
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
}

// BindingRef: One of the environment's bindings a workload uses, by its name. The workload gets the
// binding's variables, the credential its service's control plane pushed in, and boots with their
// values as they are when it boots. A binding deleted later gives nothing, and one pushed again
// under its name is not used until it is named again.
type BindingRef struct {
	Binding string `json:"binding"`
	// Access: read_write: the binding's credential as it is. read_only is reserved, and refused.
	// Default: `read_write`
	Access *string `json:"access,omitempty"`
	// Schemas: Postgres: limit to these schemas. Reserved, and refused.
	Schemas []string `json:"schemas,omitempty"`
	// Prefixes: Not available (refused): name one prefix with prefix.
	Prefixes []string `json:"prefixes,omitempty"`
	// Prefix: A per-workload storage binding alone (refused for any other): the prefix of its bucket
	// the workload's keys reach, path segments of letters, digits, '.', '_' and '-', each followed by
	// '/', no segment '.' or '..'. The workload gets it as S3_PREFIX. Empty or absent: the whole
	// bucket. A change of it is a change of the workload's configuration, which deploys as any other.
	// A workload uses one per-workload storage binding at most. Should a later push make the binding
	// other than per-workload, a workload whose opt-in names a prefix gets nothing from it (its
	// credential would reach past the prefix) until the opt-in changes.
	Prefix *string `json:"prefix,omitempty"`
	// Previews: A service's alone: its pull requests' previews get the binding too. Unmarked, a
	// preview has none of it. Default: `false`
	Previews *bool `json:"previews,omitempty"`
}

type ServiceUpdate struct {
	Runtime     *Runtime                  `json:"runtime,omitempty"`
	Scaling     *Scaling                  `json:"scaling,omitempty"`
	Rollout     *Rollout                  `json:"rollout,omitempty"`
	IdleSuspend *string                   `json:"idle_suspend,omitempty"`
	HealthCheck *ServiceUpdateHealthCheck `json:"health_check,omitempty"`
	// Bindings: The bindings the service uses, all of them, in order (an empty list: none), taken as a
	// service's create takes them. A change redeploys the service: its instances boot with the
	// bindings' values as they are then.
	Bindings *[]BindingRef `json:"bindings,omitempty"`
	// BindingRotation: Changes how the next rotation reaches it; nothing redeploys.
	BindingRotation *string `json:"binding_rotation,omitempty"`
	FirewallPolicy  *string `json:"firewall_policy,omitempty"`
}

type ServiceUpdateHealthCheck struct {
	Path           *string `json:"path,omitempty"`
	TimeoutSeconds *int64  `json:"timeout_seconds,omitempty"`
}

type Operation struct {
	ID         OperationID `json:"id"`
	Kind       string      `json:"kind"`
	State      string      `json:"state"`
	Terminal   bool        `json:"terminal"`
	ReasonCode *string     `json:"reason_code,omitempty"`
	ResourceID *string     `json:"resource_id,omitempty"`
	// AcceptedAt: An RFC 3339 time.
	AcceptedAt string `json:"accepted_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
	// CompletedAt: An RFC 3339 time.
	CompletedAt *string `json:"completed_at,omitempty"`
}

type OperationID = string

type DeploymentPage struct {
	Items      []Deployment `json:"items"`
	NextCursor *string      `json:"next_cursor"`
}

type Deployment struct {
	ID      DeploymentID `json:"id"`
	Service string       `json:"service"`
	State   string       `json:"state"`
	// Trigger: binding_rotation is a binding's new credential (or its deletion) rolling the service.
	// platform is the platform's update of the service's guest kernel: a copy of its active deployment
	// (the same code, variables and settings), rolled out as any deployment is (its health checks, its
	// canary, its rollback window), with nothing for the customer to do.
	Trigger *string `json:"trigger,omitempty"`
	// CanaryWeight: The share of the service's requests a canary takes, in percent; null unless the
	// deployment is a canary.
	CanaryWeight *int64         `json:"canary_weight,omitempty"`
	Git          *DeploymentGit `json:"git,omitempty"`
	Build        *string        `json:"build,omitempty"`
	// ImageDigest: For an image source, the digest its reference resolved to: what the deployment
	// runs.
	ImageDigest *string `json:"image_digest,omitempty"`
	// ReasonCode: A deployment of a git commit that never built may also say why its tree was not
	// made: `commit_not_found`, `root_not_found` (the service's root is not a directory in the
	// commit), `too_large` (past the plan's upload size), `source_refused` (the repository's grant
	// ended), `source_changed` (the service's source changed first), `rate_limited` (the plan's pushes
	// in an hour are spent: a deployment from git counts as one), `source_timed_out` or
	// `source_failed`. A pull request's preview's deployment that is `starting` may say
	// `waiting_for_capacity`: the plan's awake capacity has no room for it (previews yield to
	// production, and together take at most half of it), so it waits for room instead of failing, and
	// starts once there is some. The code clears when it starts. One larger by itself than the
	// previews' half fails at once instead (`quota_exceeded`). A platform update's deployment (trigger
	// `platform`) put off on its way fails with `platform_update_put_off`: the service keeps running
	// as it was, and the update is made again later.
	ReasonCode *string `json:"reason_code,omitempty"`
	// Message: The message the deployment was created with (for a deployment from git without one, the
	// commit's subject).
	Message *string `json:"message,omitempty"`
	// Reason: Why the deployment failed or was rolled back, or why a preview's deployment waits for
	// the plan's capacity, in words (reason_code is the code).
	Reason *string `json:"reason,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// ActivatedAt: An RFC 3339 time.
	ActivatedAt *string `json:"activated_at,omitempty"`
	// Functions: A function service's deployment's functions, once its build has run (empty before);
	// absent for other kinds.
	Functions []FunctionInfo `json:"functions,omitempty"`
}

type DeploymentID = string

type DeploymentGit struct {
	CommitSha *string `json:"commit_sha,omitempty"`
	// Ref: The branch it came from (refs/heads/…); empty for a commit deployed by its ID.
	Ref *string `json:"ref,omitempty"`
	// Message: The commit's subject; empty until its tree is made.
	Message *string `json:"message,omitempty"`
	// Author: The commit's author; empty until its tree is made.
	Author *string `json:"author,omitempty"`
	// Repository: owner/name for GitHub sources; null for the Impulse remote.
	Repository *string `json:"repository,omitempty"`
}

type DeploymentCreate struct {
	Source Source `json:"source"`
	// Slot: Target deployment slot (defaults to production; use staging to smoke-test before
	// promoting). Default: `production`
	Slot    *string `json:"slot,omitempty"`
	Message *string `json:"message,omitempty"`
	// Trigger: How the request says it was made, recorded as the deployment's trigger. The client's
	// word, never used to authorize anything. Default: `api`
	Trigger *string `json:"trigger,omitempty"`
}

// Source: Exactly one of upload, git or image.
type Source struct {
	// One of its variants: set the fields of one.

	Upload *TypedID `json:"upload,omitempty"`
	// Builder: `auto` picks the source's Dockerfile, else package.json (the Node template), else
	// deno.json(c) or a Deno entrypoint (the Deno template); an executable upload is `binary`, which
	// runs a static Linux amd64 executable as nobody. `functions` builds a function service's
	// functions tree, bundling each function with its imports (nothing is fetched while it runs): a
	// function service builds with it alone (auto means it there), and no other service takes it.
	// Default: `auto`
	Builder *string `json:"builder,omitempty"`
	// DockerfilePath: Default: `Dockerfile`
	DockerfilePath *string `json:"dockerfile_path,omitempty"`
	// Root: Default: `.`
	Root *string `json:"root,omitempty"`
	// Git: Deploy a commit of the service's git source, without a push. On the Impulse git remote: its
	// deploy branch (its head, the last commit pushed to it that went live) or a full commit ID in
	// that branch's history (one it does not hold fails the deployment with `commit_not_found`). From
	// a connected GitHub repository: a branch (its head), or a full commit ID that the service's
	// branch or the repository's default branch reaches (a commit only a fork holds is refused). The
	// ref is resolved to one commit when the deployment is made (`git.commit_sha`); its tree at the
	// service's root is then made in an isolated git machine and built as an upload is. The service's
	// source gives the root and the builder.
	Git *SourceGitGit `json:"git,omitempty"`
	// Image: An OCI image reference: `name:tag` or `name@sha256:…` (a name without a registry is on
	// Docker Hub). A tag is resolved to its digest when the deployment builds, and the deployment runs
	// that digest (`image_digest`); the image runs as its config says (entrypoint, user, environment).
	// Images for linux/amd64.
	Image *string `json:"image,omitempty"`
	// RegistrySecret: The name of one of the service's secrets holding the credentials to pull the
	// image, as `username:password` (for example a registry user and an access token that can only
	// pull). Like every variable in its scope, the service sees it too. Without it the image is pulled
	// anonymously.
	RegistrySecret *string `json:"registry_secret,omitempty"`
}

type SourceUpload struct {
	Upload TypedID `json:"upload"`
	// Builder: `auto` picks the source's Dockerfile, else package.json (the Node template), else
	// deno.json(c) or a Deno entrypoint (the Deno template); an executable upload is `binary`, which
	// runs a static Linux amd64 executable as nobody. `functions` builds a function service's
	// functions tree, bundling each function with its imports (nothing is fetched while it runs): a
	// function service builds with it alone (auto means it there), and no other service takes it.
	// Default: `auto`
	Builder *string `json:"builder,omitempty"`
	// DockerfilePath: Default: `Dockerfile`
	DockerfilePath *string `json:"dockerfile_path,omitempty"`
	// Root: Default: `.`
	Root *string `json:"root,omitempty"`
}

type SourceGit struct {
	// Git: Deploy a commit of the service's git source, without a push. On the Impulse git remote: its
	// deploy branch (its head, the last commit pushed to it that went live) or a full commit ID in
	// that branch's history (one it does not hold fails the deployment with `commit_not_found`). From
	// a connected GitHub repository: a branch (its head), or a full commit ID that the service's
	// branch or the repository's default branch reaches (a commit only a fork holds is refused). The
	// ref is resolved to one commit when the deployment is made (`git.commit_sha`); its tree at the
	// service's root is then made in an isolated git machine and built as an upload is. The service's
	// source gives the root and the builder.
	Git SourceGitGit `json:"git"`
}

// SourceGitGit: Deploy a commit of the service's git source, without a push. On the Impulse git
// remote: its deploy branch (its head, the last commit pushed to it that went live) or a full
// commit ID in that branch's history (one it does not hold fails the deployment with
// `commit_not_found`). From a connected GitHub repository: a branch (its head), or a full commit ID
// that the service's branch or the repository's default branch reaches (a commit only a fork holds
// is refused). The ref is resolved to one commit when the deployment is made (`git.commit_sha`);
// its tree at the service's root is then made in an isolated git machine and built as an upload is.
// The service's source gives the root and the builder.
type SourceGitGit struct {
	// Ref: A branch name or full commit SHA; resolved to one exact SHA at request time.
	Ref string `json:"ref"`
}

type SourceImage struct {
	// Image: An OCI image reference: `name:tag` or `name@sha256:…` (a name without a registry is on
	// Docker Hub). A tag is resolved to its digest when the deployment builds, and the deployment runs
	// that digest (`image_digest`); the image runs as its config says (entrypoint, user, environment).
	// Images for linux/amd64.
	Image string `json:"image"`
	// RegistrySecret: The name of one of the service's secrets holding the credentials to pull the
	// image, as `username:password` (for example a registry user and an access token that can only
	// pull). Like every variable in its scope, the service sees it too. Without it the image is pulled
	// anonymously.
	RegistrySecret *string `json:"registry_secret,omitempty"`
}

type BuildID = string

type JobPage struct {
	Items      []Job   `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

type Job struct {
	ID   TypedID `json:"id"`
	Name string  `json:"name"`
	// State: deleted only in the answer to a retry of its create
	State          string            `json:"state"`
	Runtime        JobRuntime        `json:"runtime"`
	MaxRuntime     *string           `json:"max_runtime,omitempty"`
	MaxAttempts    int64             `json:"max_attempts"`
	FirewallPolicy string            `json:"firewall_policy"`
	Bindings       []WorkloadBinding `json:"bindings,omitempty"`
	// CurrentVersion: The version its runs start from; null until one is built.
	CurrentVersion *string `json:"current_version"`
	// LatestVersion: The version requested last, built or not.
	LatestVersion *JobVersion `json:"latest_version,omitempty"`
	// Revision: Send it as If-Match to change the job only as you read it.
	Revision string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type JobRuntime struct {
	VCPU     *float64 `json:"vcpu,omitempty"`
	MemoryMb *int64   `json:"memory_mb,omitempty"`
	Command  []string `json:"command,omitempty"`
}

type JobVersion struct {
	ID    JobVersionID `json:"id"`
	Job   string       `json:"job"`
	State string       `json:"state"`
	// Current: Whether the job's runs start from it.
	Current    bool    `json:"current"`
	Message    *string `json:"message,omitempty"`
	ReasonCode *string `json:"reason_code,omitempty"`
	Reason     *string `json:"reason,omitempty"`
	// Operation: Its build's operation.
	Operation *string `json:"operation,omitempty"`
	Build     *string `json:"build,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt *string `json:"updated_at,omitempty"`
}

type JobVersionID = string

// JobCreate: A job and its first version, built from source: an upload or an image. An image's
// registry_secret names one of the job's secrets (its own or the environment's).
type JobCreate struct {
	Name   Name   `json:"name"`
	Source Source `json:"source"`
	// Message: The first version's note.
	Message *string     `json:"message,omitempty"`
	Runtime *JobRuntime `json:"runtime,omitempty"`
	// MaxRuntime: How long an attempt of a run may take before it is stopped (timed_out). Optional,
	// customer-set, at most 720h; there is no plan wall-clock limit.
	MaxRuntime *Duration `json:"max_runtime,omitempty"`
	// MaxAttempts: How many times a run is made when its workload exits non-zero. Default: `1`
	MaxAttempts *int64 `json:"max_attempts,omitempty"`
	// Bindings: The environment's bindings (GET /bindings) the job's runs use, in order, taken as a
	// service's are (their egress grants joining an allowlist's pairs, and counted against it, alike);
	// a run's own variables replace them too. A run takes the job's bindings as they are when it
	// starts, and each of its attempts boots with their values as they are then.
	Bindings []BindingRef `json:"bindings,omitempty"`
	// FirewallPolicy: Default: `open`
	FirewallPolicy *string `json:"firewall_policy,omitempty"`
}

type JobUpdate struct {
	Runtime     *JobRuntime `json:"runtime,omitempty"`
	MaxRuntime  *Duration   `json:"max_runtime,omitempty"`
	MaxAttempts *int64      `json:"max_attempts,omitempty"`
	// Bindings: The bindings the job's runs use, all of them, in order (an empty list, none). Runs
	// under way keep theirs.
	Bindings       *[]BindingRef `json:"bindings,omitempty"`
	FirewallPolicy *string       `json:"firewall_policy,omitempty"`
}

type JobVersionPage struct {
	Items      []JobVersion `json:"items"`
	NextCursor *string      `json:"next_cursor"`
}

// JobVersionCreate: A version built from source: an upload or an image. An image's registry_secret
// names one of the job's secrets (its own or the environment's).
type JobVersionCreate struct {
	Source  Source  `json:"source"`
	Message *string `json:"message,omitempty"`
}

type JobRunPage struct {
	Items      []JobRun `json:"items"`
	NextCursor *string  `json:"next_cursor"`
}

type JobRun struct {
	ID  JobRunID `json:"id"`
	Job string   `json:"job"`
	// Version: The job's current version when the run started. Every attempt runs it.
	Version JobVersionID `json:"version"`
	// State: `starting`: its attempt is on its way, or the run waits to make its next. `running`: its
	// workload runs. `timed_out`: an attempt ran past the job's max_runtime.
	State   string `json:"state"`
	Trigger string `json:"trigger"`
	// Schedule: The schedule whose tick started it (kept after the schedule is deleted).
	Schedule *string  `json:"schedule,omitempty"`
	Args     []string `json:"args"`
	// Env: The run's own variables.
	Env map[string]string `json:"env"`
	// Attempt: The attempt under way, or the last made: 1 to the job's max_attempts.
	Attempt int64 `json:"attempt"`
	// AttemptsLost: Attempts the platform lost (a host lost, a VM gone) and made again without using
	// one.
	AttemptsLost int64 `json:"attempts_lost"`
	// ExitCode: The last exit an attempt of the run had: 128 plus the signal's number for one a signal
	// ended.
	ExitCode *int64 `json:"exit_code,omitempty"`
	// ReasonCode: Why the run ended as it did, or why its last attempt did.
	ReasonCode *string     `json:"reason_code,omitempty"`
	Reason     *string     `json:"reason,omitempty"`
	Operation  OperationID `json:"operation"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// StartedAt: An RFC 3339 time.
	StartedAt *string `json:"started_at,omitempty"`
	// FinishedAt: An RFC 3339 time.
	FinishedAt *string `json:"finished_at,omitempty"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type JobRunID = string

type JobRunStart struct {
	// Args: Arguments in the image's command's place (its entrypoint kept), or after the job's
	// `command` when it has one. Each is one argument, never joined into a shell line. With the job's
	// command, at most 256 arguments and 128 KiB as JSON encodes them.
	Args []string `json:"args,omitempty"`
	// Env: Variables of the run's own, over the environment's and the job's of the same name. They are
	// plain: shown on the run. Secrets belong in the environment's or the job's variables.
	Env map[string]string `json:"env,omitempty"`
}

type SchedulePage struct {
	Items      []Schedule `json:"items"`
	NextCursor *string    `json:"next_cursor"`
}

type Schedule struct {
	ID  ScheduleID `json:"id"`
	Job string     `json:"job"`
	// State: deleted only in the answer to a retry of its create or a change
	State string `json:"state"`
	// Cron: Its cron, its fields as written joined by single spaces.
	Cron    string          `json:"cron"`
	Overlap ScheduleOverlap `json:"overlap"`
	// Enabled: Whether it ticks. One whose cron ticks no more is disabled.
	Enabled bool `json:"enabled"`
	// NextRunAt: Its next tick; null while it is disabled. An RFC 3339 time.
	NextRunAt *string `json:"next_run_at"`
	// LastTickAt: The last tick it handled (when it was due), whether it started a run or not. Ticks
	// missed while the service was unavailable count as one: the last of them. An RFC 3339 time.
	LastTickAt *string `json:"last_tick_at"`
	// LastRun: The run its last tick that started one made.
	LastRun *string `json:"last_run"`
	// LastSkip: The last tick that started no run, and why.
	LastSkip *ScheduleSkip `json:"last_skip"`
	// Revision: Send it as If-Match to change the schedule only as you read it.
	Revision string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type ScheduleID = string

// ScheduleOverlap: What a tick does while a run the schedule started has not ended: `forbid` skips
// the tick, `allow` starts another run beside it, `replace` cancels it (its reason `replaced`) and
// starts its own. Default: `forbid`
type ScheduleOverlap string

const (
	ScheduleOverlapForbid  ScheduleOverlap = "forbid"
	ScheduleOverlapAllow   ScheduleOverlap = "allow"
	ScheduleOverlapReplace ScheduleOverlap = "replace"
)

type ScheduleSkip struct {
	// TickAt: The tick: when it was due (after an outage, the last of the ticks it stands for). An RFC
	// 3339 time.
	TickAt string `json:"tick_at"`
	// ReasonCode: `overlap` (a run it started had not ended, overlap `forbid`), `missed` (its tick
	// came more than an hour before it could start a run), `environment_suspended`,
	// `environment_terminated`, `environment_purged` or `cron_unreadable`; a job's schedule's also
	// `no_version`, `quota_exceeded`, `env_too_large`, `job_deleted` or `out_of_policy`; a function's
	// schedule's also `service_deleted` or `function_not_found` (its service's active deployment
	// serves no function of that name).
	ReasonCode string  `json:"reason_code"`
	Reason     *string `json:"reason"`
}

type ScheduleCreate struct {
	Cron    Cron             `json:"cron"`
	Overlap *ScheduleOverlap `json:"overlap,omitempty"`
	// Enabled: Default: `true`
	Enabled *bool `json:"enabled,omitempty"`
}

// Cron: Five fields separated by spaces, in UTC: the minute (0-59), the hour (0-23), the day of the
// month (1-31), the month (1-12, or JAN to DEC) and the day of the week (0-6 from Sunday, or SUN to
// SAT). Each field is a comma-separated list of `*`, a value, or a range `a-b`, any of them with a
// step (`*/15`, `0-30/10`; `5/10` runs from 5 to the field's end). The days are read as cron reads
// them: a day field that starts with `*` restricts no day, and when neither day field starts with
// `*`, a day that matches either is a day it ticks (`0 0 */2 * 1` is the odd days that are Mondays;
// `0 0 13 * 5` is the 13th and every Friday). Nothing else is taken: no seconds, no `@` names, no
// time zone, no `?`, `L`, `W` or `#`. A cron that ticks at no time in the next five years is
// refused.
type Cron = string

type ScheduleUpdate struct {
	Cron    *Cron            `json:"cron,omitempty"`
	Overlap *ScheduleOverlap `json:"overlap,omitempty"`
	Enabled *bool            `json:"enabled,omitempty"`
}

type FunctionSchedulePage struct {
	Items      []FunctionSchedule `json:"items"`
	NextCursor *string            `json:"next_cursor"`
}

type FunctionSchedule struct {
	ID       ScheduleID   `json:"id"`
	Service  string       `json:"service"`
	Function FunctionName `json:"function"`
	// State: deleted only in the answer to a retry of its create or a change
	State string `json:"state"`
	// Cron: Its cron, its fields as written joined by single spaces.
	Cron    string                  `json:"cron"`
	Overlap FunctionScheduleOverlap `json:"overlap"`
	// Enabled: Whether it ticks. One whose cron ticks no more is disabled.
	Enabled bool                 `json:"enabled"`
	Body    FunctionScheduleBody `json:"body"`
	// NextRunAt: Its next tick; null while it is disabled. An RFC 3339 time.
	NextRunAt *string `json:"next_run_at"`
	// LastTickAt: The last tick it handled (when it was due), whether it made a run or not. Ticks
	// missed while the service was unavailable count as one: the last of them. An RFC 3339 time.
	LastTickAt *string `json:"last_tick_at"`
	// LastRun: The function run its last tick that made one made.
	LastRun *string `json:"last_run"`
	// LastSkip: The last tick that made no run, and why.
	LastSkip *ScheduleSkip `json:"last_skip"`
	// Revision: Send it as If-Match to change the schedule only as you read it.
	Revision string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

// FunctionName: A function of the service, by its name (`main` and `functions` are never one).
type FunctionName = string

// FunctionScheduleOverlap: What a tick does while a run the schedule made has not ended: `forbid`
// skips the tick, `allow` makes another run beside it, `replace` stops waiting for it (its state
// `replaced`: one not yet called is never called, one whose call is open runs on) and makes its
// own. Default: `forbid`
type FunctionScheduleOverlap string

const (
	FunctionScheduleOverlapForbid  FunctionScheduleOverlap = "forbid"
	FunctionScheduleOverlapAllow   FunctionScheduleOverlap = "allow"
	FunctionScheduleOverlapReplace FunctionScheduleOverlap = "replace"
)

// FunctionScheduleBody: The body each call sends: any JSON value, at most 8 KiB, sent as given with
// `Content-Type: application/json` (shown here as the same value, without its whitespace). None
// (`null`) sends `{}`.
type FunctionScheduleBody = json.RawMessage

type FunctionScheduleCreate struct {
	Function FunctionName             `json:"function"`
	Cron     Cron                     `json:"cron"`
	Overlap  *FunctionScheduleOverlap `json:"overlap,omitempty"`
	// Enabled: Default: `true`
	Enabled *bool                 `json:"enabled,omitempty"`
	Body    *FunctionScheduleBody `json:"body,omitempty"`
}

type FunctionScheduleUpdate struct {
	Function *FunctionName            `json:"function,omitempty"`
	Cron     *Cron                    `json:"cron,omitempty"`
	Overlap  *FunctionScheduleOverlap `json:"overlap,omitempty"`
	Enabled  *bool                    `json:"enabled,omitempty"`
	Body     *FunctionScheduleBody    `json:"body,omitempty"`
}

type FunctionRunPage struct {
	Items      []FunctionRun `json:"items"`
	NextCursor *string       `json:"next_cursor"`
}

type FunctionRun struct {
	ID       FunctionRunID `json:"id"`
	Schedule ScheduleID    `json:"schedule"`
	Service  string        `json:"service"`
	Function FunctionName  `json:"function"`
	// State: `pending` (made by its tick), `calling` (its call made, or being made), then `succeeded`
	// (a 2xx answer), `failed`, `lost` (never called again: the platform lost track of its call, or
	// did not make it within an hour of its tick) or `replaced` (a later tick of its schedule stopped
	// waiting for it). A run is called at most once.
	State string `json:"state"`
	// TickAt: The tick it stands for. An RFC 3339 time.
	TickAt string `json:"tick_at"`
	// Deployment: The deployment whose instance it called; null when no call was made.
	Deployment *string `json:"deployment"`
	// Status: The answer's HTTP status; null when none came. Its body is not kept.
	Status *int64 `json:"status"`
	// DurationMs: The time from its call's start to its answer's end, or to its failure.
	DurationMs *int64 `json:"duration_ms"`
	// ReasonCode: Why it failed, or was lost or replaced: `error_status` (the function answered other
	// than 2xx), `timeout`, `no_answer`, `answer_cut`, `bad_answer` (headers past 64 KiB, or no final
	// status), `connect_failed`, `no_instance`, `capacity` (the plan's awake capacity was taken),
	// `function_not_found`, `service_deleted`, `unavailable`, `late`, `interrupted` or `replaced`.
	ReasonCode *string `json:"reason_code"`
	Reason     *string `json:"reason"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// StartedAt: An RFC 3339 time.
	StartedAt *string `json:"started_at"`
	// FinishedAt: An RFC 3339 time.
	FinishedAt *string `json:"finished_at"`
}

type FunctionRunID = string

type SandboxPage struct {
	Items      []Sandbox `json:"items"`
	NextCursor *string   `json:"next_cursor"`
}

type Sandbox struct {
	ID TypedID `json:"id"`
	// Name: Its ID when it was created without a name.
	Name     string `json:"name"`
	Template string `json:"template"`
	State    string `json:"state"`
	// User: The user its commands and files act as unless a request names another.
	User     *string  `json:"user,omitempty"`
	VCPU     *float64 `json:"vcpu,omitempty"`
	MemoryMb *int64   `json:"memory_mb,omitempty"`
	// IdleSuspend: How long it may go without activity (a command running, or a call acting on it)
	// before it is suspended; null: never.
	IdleSuspend    *string           `json:"idle_suspend,omitempty"`
	FirewallPolicy *string           `json:"firewall_policy,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
	Persistent     *bool             `json:"persistent,omitempty"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt              *string `json:"expires_at"`
	ParentSandboxID        *string `json:"parent_sandbox_id,omitempty"`
	ForkedFromCheckpointID *string `json:"forked_from_checkpoint_id,omitempty"`
	// Desktop: Present on desktop-browser sandboxes; private token-gated noVNC desktop endpoint (port
	// 6080). access_token and signed_url are returned once on creation (rotate port 6080 token to mint
	// a fresh session).
	Desktop *SandboxDesktop `json:"desktop,omitempty"`
	// Ssh: Regional SSH & SFTP gateway connection metadata for this sandbox.
	Ssh *SandboxSsh `json:"ssh,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// LastActiveAt: An RFC 3339 time.
	LastActiveAt *string `json:"last_active_at,omitempty"`
	// Bindings: Its grant as its VM booted with it (empty for a sandbox made without one).
	Bindings []SandboxGrant `json:"bindings,omitempty"`
	// ActAs: What it acts as (null for a sandbox made without act_as). Never the token.
	ActAs *SandboxActAs `json:"act_as,omitempty"`
}

// SandboxDesktop: Present on desktop-browser sandboxes; private token-gated noVNC desktop endpoint
// (port 6080). access_token and signed_url are returned once on creation (rotate port 6080 token to
// mint a fresh session).
type SandboxDesktop struct {
	Port        *int64  `json:"port,omitempty"`
	Public      *bool   `json:"public,omitempty"`
	URL         *string `json:"url,omitempty"`
	NovncURL    *string `json:"novnc_url,omitempty"`
	AccessToken *string `json:"access_token,omitempty"`
	SignedURL   *string `json:"signed_url,omitempty"`
}

// SandboxSsh: Regional SSH & SFTP gateway connection metadata for this sandbox.
type SandboxSsh struct {
	Host        *string `json:"host,omitempty"`
	Port        *int64  `json:"port,omitempty"`
	User        *string `json:"user,omitempty"`
	Command     *string `json:"command,omitempty"`
	SftpCommand *string `json:"sftp_command,omitempty"`
}

type SandboxGrant struct {
	Binding string `json:"binding"`
	Prefix  string `json:"prefix"`
	Access  string `json:"access"`
	// Generation: The bound service's credential generation the sandbox's VM booted with.
	Generation string `json:"generation"`
}

// SandboxActAs: What it acts as (null for a sandbox made without act_as). Never the token.
type SandboxActAs struct {
	// AuthBinding: The auth binding it acts through, by its name when the sandbox was made.
	AuthBinding string `json:"auth_binding"`
	// UserID: The user it acts as.
	UserID string `json:"user_id"`
	// ExpiresAt: When the token it is served ends (null once dropped). An RFC 3339 time.
	ExpiresAt *string `json:"expires_at"`
}

type SandboxCreate struct {
	Name *Name `json:"name,omitempty"`
	// Template: Built-in base | node | deno | impulse-shell | desktop-browser (2 vCPU / 2048 MiB, Xfce
	// + Chromium + Playwright + private noVNC :6080), or a custom template name. Default: `base`
	Template *string `json:"template,omitempty"`
	// TTL: Duration such as 30m (10s..2160h), or "persistent" for no automatic TTL expiration.
	TTL *string `json:"ttl,omitempty"`
	// Persistent: When true, disables automatic TTL expiration; the sandbox still sleeps on
	// idle_suspend. Default: `false`
	Persistent *bool `json:"persistent,omitempty"`
	// IdleSuspend: Default: `10m`
	IdleSuspend *string           `json:"idle_suspend,omitempty"`
	VCPU        *float64          `json:"vcpu,omitempty"`
	MemoryMb    *int64            `json:"memory_mb,omitempty"`
	Env         map[string]string `json:"env,omitempty"`
	// Secrets: Names of environment secrets to inject.
	Secrets []string `json:"secrets,omitempty"`
	// Bindings: A scoped sandbox's grant: one per-workload storage binding of the environment, the
	// prefix of its bucket the sandbox's keys reach, and their access. A grant needs a key with
	// compute:manage as well as compute:sandbox (403 permission_denied otherwise), as a service's or a
	// job's bindings do. The sandbox's VM holds no standing key: its host serves it short-lived keys
	// of that scope alone (an hour each, replaced well before they end) at the AWS SDKs'
	// container-credentials address, and the SDKs refresh them themselves. Its firewall policy lets it
	// reach the binding's Objects server by name at 443 (an allowlist gains the server's name and its
	// subdomains); under an allowlist, a binding whose Objects server is not on 443 by name is
	// refused. Once the binding is deleted, the sandbox holds no keys and an allowlist no longer
	// reaches the server. A binding of another kind, more than one grant, and a firewall policy that
	// lets nothing out are refused. The binding counts at its most against what the sandbox takes, as
	// a service's bindings do: variables with no room left for it are refused (422), as is an
	// allowlist with no room left for its grants and the server's names (409 quota_exceeded). Should
	// the Objects server not answer for the sandbox's first key, the create answers 503 and nothing is
	// started (a retry, even with the same Idempotency-Key, makes another); should it refuse, or no
	// key be had for the binding, 409 capability_unavailable, again nothing started (a retry is
	// answered the same).
	Bindings []SandboxBindingRef `json:"bindings,omitempty"`
	// ActAs: Act as one of an Impulse Auth service's users: the access token the service issued that
	// user (yours to hand in; the platform never mints or refreshes one) and the environment's auth
	// binding of the service. The service checks the token before the sandbox is made: it must be the
	// user's own (a token issued to an application acting for the user is refused), end at least a
	// minute from now and within the hour, and end no later than the sandbox does (give the sandbox a
	// ttl that reaches it). A token refused answers 422 act_as_refused with the reason; the service
	// not answering, 503 (retry). The sandbox's host serves the token at the address in
	// IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in IMPULSE_ACT_AS_AUTHORIZATION, until
	// it ends: a GET answers access_token, expires_at and user_id. The token is never in the sandbox's
	// variables, files or view. Replace it before it ends with replaceSandboxActAs; stop serving it
	// with dropSandboxActAs. The token is the user's whole credential: anything running in the sandbox
	// can read it and use it with the Auth service as the user, which includes changing the user's
	// password unless the project requires reauthentication for a password change, so require it in
	// projects that use act_as. The sandbox's firewall policy does not open the Auth service: allow it
	// if the sandbox calls the service. Dropping the token or the sandbox's end stops it being served;
	// a copy a process made stays valid until the token's own end.
	ActAs *SandboxCreateActAs `json:"act_as,omitempty"`
	// FirewallPolicy: A firewall policy of the environment, or a built-in: open, none or allowlist. A
	// sandbox keeps the policy it is made with for its life, and follows each replace of it. It
	// defaults to allowlist, the empty allowlist, which is never replaced: a sandbox made without a
	// policy resolves and reaches nothing, ever. To reach the network, make the sandbox with a policy
	// that allows what it needs. Default: `allowlist`
	FirewallPolicy *string           `json:"firewall_policy,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
}

// SandboxBindingRef: A scoped sandbox's grant of one of the environment's per-workload storage
// bindings, by its name.
type SandboxBindingRef struct {
	Binding string `json:"binding"`
	// Prefix: The prefix of the binding's bucket the sandbox's keys reach: path segments of letters,
	// digits, '.', '_' and '-', each followed by '/', no segment '.' or '..'. The sandbox gets it as
	// S3_PREFIX.
	Prefix string `json:"prefix"`
	// Access: read_only: its keys read and list the objects under the prefix, and write nothing;
	// read_write: they also write and delete there. Default: `read_only`
	Access *string `json:"access,omitempty"`
	// Schemas: Not available (refused).
	Schemas []string `json:"schemas,omitempty"`
	// Prefixes: Not available (refused): name one prefix with prefix.
	Prefixes []string `json:"prefixes,omitempty"`
}

// SandboxCreateActAs: Act as one of an Impulse Auth service's users: the access token the service
// issued that user (yours to hand in; the platform never mints or refreshes one) and the
// environment's auth binding of the service. The service checks the token before the sandbox is
// made: it must be the user's own (a token issued to an application acting for the user is
// refused), end at least a minute from now and within the hour, and end no later than the sandbox
// does (give the sandbox a ttl that reaches it). A token refused answers 422 act_as_refused with
// the reason; the service not answering, 503 (retry). The sandbox's host serves the token at the
// address in IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in
// IMPULSE_ACT_AS_AUTHORIZATION, until it ends: a GET answers access_token, expires_at and user_id.
// The token is never in the sandbox's variables, files or view. Replace it before it ends with
// replaceSandboxActAs; stop serving it with dropSandboxActAs. The token is the user's whole
// credential: anything running in the sandbox can read it and use it with the Auth service as the
// user, which includes changing the user's password unless the project requires reauthentication
// for a password change, so require it in projects that use act_as. The sandbox's firewall policy
// does not open the Auth service: allow it if the sandbox calls the service. Dropping the token or
// the sandbox's end stops it being served; a copy a process made stays valid until the token's own
// end.
type SandboxCreateActAs struct {
	// AuthBinding: The name of an Impulse Auth binding of the environment.
	AuthBinding     string `json:"auth_binding"`
	UserAccessToken string `json:"user_access_token"`
}

type SandboxExtend struct {
	TTL Duration `json:"ttl"`
}

type SandboxFork struct {
	Name *Name `json:"name,omitempty"`
	// Checkpoint: Existing checkpoint ID (chk_...) or name on the source sandbox; omitted captures a
	// live snapshot automatically.
	Checkpoint *string `json:"checkpoint,omitempty"`
	// TTL: Duration such as 1h, or "persistent".
	TTL            *string           `json:"ttl,omitempty"`
	Persistent     *bool             `json:"persistent,omitempty"`
	IdleSuspend    *string           `json:"idle_suspend,omitempty"`
	VCPU           *float64          `json:"vcpu,omitempty"`
	MemoryMb       *int64            `json:"memory_mb,omitempty"`
	FirewallPolicy *string           `json:"firewall_policy,omitempty"`
	Labels         map[string]string `json:"labels,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Secrets        []string          `json:"secrets,omitempty"`
}

type ListSandboxCheckpointsResponse struct {
	Items []SandboxCheckpoint `json:"items"`
}

type SandboxCheckpoint struct {
	ID                TypedID `json:"id"`
	SandboxID         TypedID `json:"sandbox_id"`
	Name              string  `json:"name"`
	Description       *string `json:"description,omitempty"`
	HostID            TypedID `json:"host_id"`
	Vmm               string  `json:"vmm"`
	MemBytes          *int64  `json:"mem_bytes,omitempty"`
	MemAllocatedBytes *int64  `json:"mem_allocated_bytes,omitempty"`
	DiskBytes         *int64  `json:"disk_bytes,omitempty"`
	SizeBytes         int64   `json:"size_bytes"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
}

type SandboxCheckpointCreate struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type SandboxActAsReplace struct {
	// AuthBinding: The auth binding the sandbox acts through.
	AuthBinding string `json:"auth_binding"`
	// UserAccessToken: A fresh access token for the same user.
	UserAccessToken string `json:"user_access_token"`
}

type ExecCreate struct {
	// Command: The program and its arguments (looked up on PATH), at most 128 KiB together.
	Command []string `json:"command"`
	// Cwd: The working directory: absolute, or relative to the user's home (the default).
	Cwd *string           `json:"cwd,omitempty"`
	Env map[string]string `json:"env,omitempty"`
	// User: A user of the sandbox's image, by name or ID; the sandbox's default user if absent.
	User *string `json:"user,omitempty"`
	// Stdin: Keep stdin open for writeExecInput and attachExec. Default: `false`
	Stdin *bool `json:"stdin,omitempty"`
	// TTY: Run on a terminal: one output stream, tty, and input typed at it. Default: `false`
	TTY     *bool         `json:"tty,omitempty"`
	TTYSize *TerminalSize `json:"tty_size,omitempty"`
	// Wait: Return once the command ends, with its output (a timeout_seconds of at most 3600).
	// Default: `false`
	Wait *bool `json:"wait,omitempty"`
	// TimeoutSeconds: Default: `300`
	TimeoutSeconds *int64 `json:"timeout_seconds,omitempty"`
}

type TerminalSize struct {
	// Rows: Default: `24`
	Rows int64 `json:"rows"`
	// Cols: Default: `80`
	Cols int64 `json:"cols"`
}

type ExecSession struct {
	ID ExecID `json:"id"`
	// State: `failed`: the sandbox refused the command, or never received it. `lost`: the sandbox no
	// longer holds a command whose end was not seen.
	State    string `json:"state"`
	ExitCode *int64 `json:"exit_code,omitempty"`
	// Signal: The signal that ended it (KILL for a timeout).
	Signal *string `json:"signal,omitempty"`
	User   *string `json:"user,omitempty"`
	TTY    *bool   `json:"tty,omitempty"`
	Stdin  *bool   `json:"stdin,omitempty"`
	// Stdout: Output, for a start that waited only: up to 1 MiB, as UTF-8 (invalid bytes replaced),
	// each secret value the sandbox was given shown as `[redacted]`, as `startExec` says. Read binary
	// output from the stream.
	Stdout *string `json:"stdout,omitempty"`
	Stderr *string `json:"stderr,omitempty"`
	// Truncated: More output than was returned, or some missed.
	Truncated *bool `json:"truncated,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// StartedAt: An RFC 3339 time.
	StartedAt *string `json:"started_at,omitempty"`
	// FinishedAt: An RFC 3339 time.
	FinishedAt *string `json:"finished_at,omitempty"`
}

type ExecID = string

type ExecInput struct {
	// Data: 1 byte to 512 KiB, base64-encoded.
	Data *string `json:"data,omitempty"`
	// Close standard input once data is written. Default: `false`
	Close *bool `json:"close,omitempty"`
}

type ExecInputResult struct {
	// Accepted: How much of data the command took (for a retry, its first attempt's).
	Accepted int64 `json:"accepted"`
	// Written: How much of standard input the command has taken in all.
	Written int64 `json:"written"`
	Closed  bool  `json:"closed"`
}

type ExecSignal struct {
	Signal string `json:"signal"`
}

type ListFilesResponse struct {
	// Path: The directory's absolute path.
	Path     string      `json:"path"`
	Entries  []FileEntry `json:"entries"`
	Unlisted int64       `json:"unlisted"`
	Partial  bool        `json:"partial"`
}

type FileEntry struct {
	Name string `json:"name"`
	// Path: Its absolute path.
	Path      string `json:"path"`
	Type      string `json:"type"`
	SizeBytes int64  `json:"size_bytes"`
	// Mode: Permission bits, with setuid, setgid and sticky (0644 is 420).
	Mode int64 `json:"mode"`
	UID  int64 `json:"uid"`
	GID  int64 `json:"gid"`
	// Owner: The owner's name, or its numeric ID when it has none.
	Owner string `json:"owner"`
	Group string `json:"group"`
	// ModifiedAt: An RFC 3339 time.
	ModifiedAt    string  `json:"modified_at"`
	SymlinkTarget *string `json:"symlink_target"`
}

type MakeDirectoryRequest struct {
	// Path: Absolute, or relative to the user's home.
	Path string `json:"path"`
	// User: The user it acts as (the sandbox's default user when absent).
	User *string `json:"user,omitempty"`
	// Parents: Default: `true`
	Parents *bool `json:"parents,omitempty"`
}

type MakeDirectoryResult struct {
	Created bool `json:"created"`
}

type RenameFileRequest struct {
	From string  `json:"from"`
	To   string  `json:"to"`
	User *string `json:"user,omitempty"`
	// Overwrite: Default: `true`
	Overwrite *bool `json:"overwrite,omitempty"`
}

type ListPortsResponse struct {
	Items []ExposedPort `json:"items"`
}

type ExposedPort struct {
	Port   int64  `json:"port"`
	URL    string `json:"url"`
	Public bool   `json:"public"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// TokenExpiresAt: When a private port's token expires, if it was given an expiry; the gateways
	// refuse it from then on and cut what it let in. Gateways go by their own clocks, kept in step to
	// within a second or so. An RFC 3339 time.
	TokenExpiresAt *string `json:"token_expires_at,omitempty"`
	// AccessToken: A private port's access token, in the answer that minted it and never again. Send
	// it in the Impulse-Preview-Token request header.
	AccessToken *string `json:"access_token,omitempty"`
}

type ExposePortRequest struct {
	Port int64 `json:"port"`
	// Public: Default: `false`
	Public *bool `json:"public,omitempty"`
	// TokenTTL: When the token this request mints expires, from now: 10s up to the sandbox's remaining
	// life. Not for a public port, nor for a port already private, whose token is kept (rotate it
	// instead).
	TokenTTL *Duration `json:"token_ttl,omitempty"`
}

type RotatePortTokenRequest struct {
	// TokenTTL: When the new token expires, from now. 10s up to the sandbox's remaining life.
	TokenTTL *Duration `json:"token_ttl,omitempty"`
}

type ListTemplatesResponse struct {
	Items      []Template `json:"items"`
	NextCursor *string    `json:"next_cursor"`
}

type Template struct {
	// ID: A custom template's ID: the resource_id of its build operations.
	ID   *TypedID `json:"id,omitempty"`
	Name string   `json:"name"`
	Kind string   `json:"kind"`
	// State: `ready` once a build gave it an image (a rebuild on its way keeps it ready); `building`
	// while it has none and a build is on its way; `failed` when it has none and its last build
	// failed.
	State       string  `json:"state"`
	Description *string `json:"description,omitempty"`
	// User: The user a sandbox's commands and files act as by default.
	User string `json:"user"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt *string `json:"created_at,omitempty"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt *string `json:"updated_at,omitempty"`
	// Build: A custom template's latest build.
	Build *TemplateBuild `json:"build,omitempty"`
}

// TemplateBuild: A custom template's latest build.
type TemplateBuild struct {
	ID         TypedID `json:"id"`
	State      string  `json:"state"`
	ReasonCode *string `json:"reason_code,omitempty"`
	Message    *string `json:"message,omitempty"`
	// FinishedAt: An RFC 3339 time.
	FinishedAt *string `json:"finished_at,omitempty"`
}

type CreateTemplateRequest struct {
	Name Name `json:"name"`
	// Source: An upload built with its Dockerfile (builder `dockerfile`, the default here), or an
	// image, whose `registry_secret` names one of the environment's secrets. A git source is refused.
	Source Source `json:"source"`
	// User: The user a sandbox's commands and files act as by default, by name or ID (an image's USER
	// is not read). Default: `root`
	User        *string `json:"user,omitempty"`
	Description *string `json:"description,omitempty"`
}

type ListEnvVarsResponse struct {
	Items []EnvVar `json:"items"`
}

type EnvVar struct {
	Name   string `json:"name"`
	Scope  string `json:"scope"`
	Secret bool   `json:"secret"`
	// Value: Null for secrets — values are write-only.
	Value *string `json:"value,omitempty"`
	// Cloak: A cloaked secret's hosts and headers, and the placeholder its workloads hold.
	Cloak *EnvVarCloak `json:"cloak,omitempty"`
	// Previews: Whether pull requests' previews get it: a plain variable always, a secret only when
	// marked for previews, and the @previews scope's always (over their service's and the
	// environment's of the same name).
	Previews *bool `json:"previews,omitempty"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt *string `json:"updated_at,omitempty"`
}

// EnvVarCloak: A cloaked secret's hosts and headers, and the placeholder its workloads hold.
type EnvVarCloak struct {
	Hosts       []string `json:"hosts"`
	Headers     []string `json:"headers"`
	Placeholder string   `json:"placeholder"`
}

type SetEnvVarRequest struct {
	// Value: At most 32 KiB as UTF-8, without NUL.
	Value string `json:"value"`
	// Secret: Default: `false`
	Secret *bool `json:"secret,omitempty"`
	// Cloak: Cloaked secret (requires secret=true). The workload sees only a placeholder; the host
	// egress proxy puts the real value into the request headers named here, and only on TLS requests
	// to these hosts, verified for their names. The workload then trusts an Impulse certificate
	// authority for these hosts alone. A response is read for the value (its headers, trailers and
	// body; as sent, as JSON writes it, percent-encoded, and in base64), which is put back to the
	// placeholder; its body comes uncompressed, whole (a range request is answered whole) and without
	// the digests a host makes of it, and one the proxy cannot read is refused (502). A host that
	// echoes the value in another form would show it to the workload, so name only hosts that do not,
	// and cloak a random key, never a password a person chose. The value is 8 to 8192 bytes of header
	// text, with no space or tab at either end, and does not end within an escape (%, % and a hex
	// digit, a backslash, or a \u escape cut short). An environment's cloaked secrets are at most 32,
	// naming at most 32 hosts (4 KiB of names), and 48 KiB together, each counted with its hosts and
	// headers. Omitted, a secret keeps the cloak it has (its new value held to the same rules); null
	// sets it without one.
	Cloak *SetEnvVarRequestCloak `json:"cloak,omitempty"`
	// Apply: Default: `next_deploy`
	Apply *string `json:"apply,omitempty"`
	// Previews: A secret alone: pull requests' previews get it too (off until marked). Omitted, a
	// secret keeps its mark. A plain variable reaches previews always.
	Previews *bool `json:"previews,omitempty"`
}

// SetEnvVarRequestCloak: Cloaked secret (requires secret=true). The workload sees only a
// placeholder; the host egress proxy puts the real value into the request headers named here, and
// only on TLS requests to these hosts, verified for their names. The workload then trusts an
// Impulse certificate authority for these hosts alone. A response is read for the value (its
// headers, trailers and body; as sent, as JSON writes it, percent-encoded, and in base64), which is
// put back to the placeholder; its body comes uncompressed, whole (a range request is answered
// whole) and without the digests a host makes of it, and one the proxy cannot read is refused
// (502). A host that echoes the value in another form would show it to the workload, so name only
// hosts that do not, and cloak a random key, never a password a person chose. The value is 8 to
// 8192 bytes of header text, with no space or tab at either end, and does not end within an escape
// (%, % and a hex digit, a backslash, or a \u escape cut short). An environment's cloaked secrets
// are at most 32, naming at most 32 hosts (4 KiB of names), and 48 KiB together, each counted with
// its hosts and headers. Omitted, a secret keeps the cloak it has (its new value held to the same
// rules); null sets it without one.
type SetEnvVarRequestCloak struct {
	// Hosts: Exact host names, never an address, a wildcard or a public suffix.
	Hosts []string `json:"hosts"`
	// Headers: The request headers the value goes in. Default Authorization.
	Headers []string `json:"headers,omitempty"`
}

type ListBindingsResponse struct {
	Items []Binding `json:"items"`
}

type Binding struct {
	Name        string   `json:"name"`
	ServiceType string   `json:"service_type"`
	EnvNames    []string `json:"env_names"`
	// PlainNames: The variables that are not secrets; every other one is a secret, never shown.
	PlainNames []string `json:"plain_names"`
	// CredentialMode: static: the variables are the credential. proxied: a database the workload
	// reaches through its host's proxy at 169.254.42.42:5432, which signs in to the server for it; the
	// workload's variables (DATABASE_URL and the PG* ones) name the proxy and hold no password, which
	// never reaches the workload. Keep the URL as given: the leg to the proxy stays inside the host
	// (sslmode=disable). A client that asks for TLS without verifying it (sslmode=require) gets it;
	// one that verifies the proxy's certificate (verify-ca, verify-full) does not connect, and neither
	// does one that insists on making the sign-in itself (channel_binding=require). per_workload:
	// object storage the workload holds no standing key for. Its host serves it short-lived keys of
	// its own, limited to the bucket (or to the prefix its opt-in names), at the address the AWS SDKs
	// ask for container credentials (AWS_CONTAINER_CREDENTIALS_RELATIVE_URI, with
	// AWS_CONTAINER_AUTHORIZATION_TOKEN), and its AWS SDK fetches and refreshes them by itself: an S3
	// client built with no keys of its own works as it is. AWS_ENDPOINT_URL_S3 names the server. A
	// workload that sets AWS_ACCESS_KEY_ID itself uses that key instead. With a prefix, a listing must
	// name it, HeadBucket is refused, and a missing object may answer 403 rather than 404; a URL a key
	// presigns lasts no longer than the key.
	CredentialMode string `json:"credential_mode"`
	// Generation: The bound service's credential generation the binding has now.
	Generation string `json:"generation"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type DomainPage struct {
	Items      []Domain `json:"items"`
	NextCursor *string  `json:"next_cursor"`
}

type Domain struct {
	ID string `json:"id"`
	// Hostname: Lowercase, with no trailing dot; an international name as punycode.
	Hostname string `json:"hostname"`
	// Alerts: Its open alerts (a renewal blocked or failing, a certificate near its end, its name
	// claimed elsewhere). Read views alone.
	Alerts []Alert `json:"alerts,omitempty"`
	// Service: The service it serves (null for none).
	Service *DomainServiceVariant1 `json:"service"`
	// State: pending: waiting for its records. issuing: verified, its certificate on its way. active:
	// serving its certificate. failed: no certificate, and none ordered until it is checked.
	State string `json:"state"`
	// Reason: Why it waits or failed (null when there's nothing to say).
	Reason *DomainReasonVariant1 `json:"reason"`
	// Records: The records to add at the name's DNS, and whether its last check saw each.
	Records []DomainRecordsItem `json:"records"`
	// Proxied: Its addresses are a recognized proxy's (Cloudflare).
	Proxied bool `json:"proxied"`
	// Certificate: Its certificate (null until one is issued).
	Certificate *DomainCertificate `json:"certificate"`
	// Renewal: An active domain's renewal (null otherwise).
	Renewal *DomainRenewal `json:"renewal"`
	// Revision: Send it as If-Match to change the domain only as you read it.
	Revision string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
	// CheckedAt: An RFC 3339 time.
	CheckedAt *string `json:"checked_at"`
	// VerifiedAt: An RFC 3339 time.
	VerifiedAt *string `json:"verified_at"`
}

type Alert struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Subject: A limit's name; a service's ID; a refusal's site and limit (wake:concurrent_vcpu); a
	// domain's ID.
	Subject string `json:"subject"`
	// Period: The reading's period: a UTC month (2026-11), a UTC day (2026-11-18), or none (empty).
	Period string `json:"period"`
	Level  string `json:"level"`
	// Threshold: 80 or 100 (a share of the limit), a cause (renewal_blocked, certificate_expired,
	// ...), or the most severe advisory's severity (malicious, critical, high, ...).
	Threshold string `json:"threshold"`
	// Revision: Each change and the resolution take the next.
	Revision int64 `json:"revision"`
	// Fields: The kind's fields: a limit's name, value and use; a service's name and whether it runs;
	// a refusal's site and limit; a domain's hostname and cause; a service's name, its advisories (by
	// ID) and how many there are, by severity.
	Fields map[string]any `json:"fields"`
	State  string         `json:"state"`
	// OpenedAt: An RFC 3339 time.
	OpenedAt string `json:"opened_at"`
	// ChangedAt: An RFC 3339 time.
	ChangedAt string `json:"changed_at"`
	// ResolvedAt: An RFC 3339 time.
	ResolvedAt *string `json:"resolved_at"`
	Resolution *string `json:"resolution"`
}

type DomainServiceVariant1 struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DomainReasonVariant1 struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type DomainRecordsItem struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Value string `json:"value"`
	// Seen: seen: there as given (the CNAME naming its value, the TXT holding this domain's value;
	// another value is missing). hidden: a CNAME behind a proxy, which hides it. unknown: its DNS
	// servers didn't answer, or it isn't checked yet.
	Seen string `json:"seen"`
}

// DomainCertificate: Its certificate (null until one is issued).
type DomainCertificate struct {
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt string `json:"expires_at"`
	// Issuer: The certificate authority that issued it.
	Issuer string `json:"issuer"`
	// RenewsAfter: When it renews (a time in the authority's renewal window, or two thirds of its
	// life). An RFC 3339 time.
	RenewsAfter string `json:"renews_after"`
}

// DomainRenewal: An active domain's renewal (null otherwise).
type DomainRenewal struct {
	// State: blocked: its records stopped passing, so it isn't renewed until they pass again. failing:
	// its last attempt didn't succeed (the certificate authority refused it, or its proxy didn't pass
	// the challenge through), and it is tried again, within a day.
	State  string                       `json:"state"`
	Reason *DomainRenewalReasonVariant1 `json:"reason"`
	// ServesUntil: When its certificate ends. An RFC 3339 time.
	ServesUntil string `json:"serves_until"`
}

type DomainRenewalReasonVariant1 struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type DomainCreate struct {
	Hostname string `json:"hostname"`
	// Service: The service it serves: its ID or name (none if absent).
	Service *string `json:"service,omitempty"`
}

type DomainUpdate struct {
	// Service: The service it serves: its ID or name, or null for none.
	Service *string `json:"service"`
}

type ListFirewallPoliciesResponse struct {
	Items []FirewallPolicy `json:"items"`
}

// FirewallPolicy: A firewall policy as FirewallPolicyWrite describes it, with its revision, whether
// it is built in, what every policy blocks, and its warnings.
type FirewallPolicy struct {
	Name  Name     `json:"name"`
	Mode  string   `json:"mode"`
	Allow []string `json:"allow"`
	// Revision: Moves on with each replace that changes the policy; PUT takes it in If-Match. A
	// built-in is at 0.
	Revision string `json:"revision"`
	// Builtin: open, none and allowlist (the empty allowlist: every name refused at once, nothing out)
	// are built in: never replaced or deleted.
	Builtin       bool     `json:"builtin"`
	AlwaysBlocked []string `json:"always_blocked"`
	// Warnings: What an entry may allow beyond what it reads as (a wildcard under a wildcard-DNS
	// service).
	Warnings []string `json:"warnings,omitempty"`
}

// FirewallPolicyWrite: An egress firewall policy: open (the internet), none (nothing out, not even
// DNS) or an allowlist, which lets a workload resolve and reach only the names it lists, at 80 and
// 443, and the IPv4 addresses and ports it lists. Whatever the policy, private, shared, loopback,
// link-local and metadata addresses, multicast, outbound port 25 and IPv6 are blocked
// (always_blocked). Allowing a name trusts that name's DNS: a workload that controls an allowed
// name's DNS can point it at any public address and reach that address at the name's ports. A
// headless browser reaches an allowlisted name over HTTPS only with encrypted client hello turned
// off (Chrome: --disable-features=EncryptedClientHello).
type FirewallPolicyWrite struct {
	// Name: Not open, none or allowlist: the built-in policies have those names.
	Name Name   `json:"name"`
	Mode string `json:"mode"`
	// Allow: An allowlist's entries (open and none have none): a host name, allowed at 443
	// (api.openai.com); a host name at 80 or 443 (example.org:80); *. and a name of two labels or
	// more, for every name under it, never the name itself (*.example.com); or a public IPv4 address
	// and TCP port (203.0.113.10:5432), for traffic that is not HTTP or HTTPS. A name at any other
	// port is refused. Names are taken in lowercase, and an entry given twice is kept once. A wildcard
	// under a wildcard-DNS service (nip.io, sslip.io and the like) is accepted with a warning: it lets
	// the workload reach any public address.
	Allow []string `json:"allow,omitempty"`
}

type ListSshkeysResponse struct {
	Items []Sshkey `json:"items"`
}

type Sshkey struct {
	ID          TypedID `json:"id"`
	Name        string  `json:"name"`
	KeyType     string  `json:"key_type"`
	Fingerprint string  `json:"fingerprint"`
	PublicKey   string  `json:"public_key"`
	// LastUsedAt: An RFC 3339 time.
	LastUsedAt *string `json:"last_used_at,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
}

type SshkeyCreate struct {
	Name      string `json:"name"`
	PublicKey string `json:"public_key"`
}

type ListServiceGrantsResponse struct {
	Items []ServiceGrant `json:"items"`
}

type ServiceGrant struct {
	ID          TypedID              `json:"id"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Enabled     bool                 `json:"enabled"`
	Status      string               `json:"status"`
	Effect      string               `json:"effect"`
	Who         ServiceGrantWho      `json:"who"`
	Can         []ServiceGrantAction `json:"can"`
	On          ServiceGrantOn       `json:"on"`
	Where       ServiceGrantWhere    `json:"where"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type ServiceGrantWho struct {
	Type     string `json:"type"`
	Selector string `json:"selector"`
}

type ServiceGrantAction string

const (
	ServiceGrantActionRead        ServiceGrantAction = "read"
	ServiceGrantActionExec        ServiceGrantAction = "exec"
	ServiceGrantActionFiles       ServiceGrantAction = "files"
	ServiceGrantActionCheckpoint  ServiceGrantAction = "checkpoint"
	ServiceGrantActionFork        ServiceGrantAction = "fork"
	ServiceGrantActionSsh         ServiceGrantAction = "ssh"
	ServiceGrantActionDeploy      ServiceGrantAction = "deploy"
	ServiceGrantActionInvoke      ServiceGrantAction = "invoke"
	ServiceGrantActionSecretsRead ServiceGrantAction = "secrets:read"
	ServiceGrantActionX           ServiceGrantAction = "*"
)

type ServiceGrantOn struct {
	Type     string `json:"type"`
	Selector string `json:"selector"`
}

type ServiceGrantWhere struct {
	Slot   *string `json:"slot,omitempty"`
	Region *string `json:"region,omitempty"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

type ServiceGrantCreate struct {
	Name        string               `json:"name"`
	Description *string              `json:"description,omitempty"`
	Enabled     *bool                `json:"enabled,omitempty"`
	Effect      string               `json:"effect"`
	Who         ServiceGrantWho      `json:"who"`
	Can         []ServiceGrantAction `json:"can"`
	On          ServiceGrantOn       `json:"on"`
	Where       *ServiceGrantWhere   `json:"where,omitempty"`
}

type ServiceGrantEvaluateRequest struct {
	PrincipalType   string            `json:"principal_type"`
	Principal       string            `json:"principal"`
	PrincipalLabels map[string]string `json:"principal_labels,omitempty"`
	Action          string            `json:"action"`
	ResourceType    string            `json:"resource_type"`
	Resource        string            `json:"resource"`
	ResourceLabels  map[string]string `json:"resource_labels,omitempty"`
	Slot            *string           `json:"slot,omitempty"`
	Region          *string           `json:"region,omitempty"`
}

type ServiceGrantEvaluateResponse struct {
	Allowed         bool                `json:"allowed"`
	Decision        string              `json:"decision"`
	Reason          string              `json:"reason"`
	Explanation     string              `json:"explanation"`
	EvaluatedCount  int64               `json:"evaluated_count"`
	SkippedInactive int64               `json:"skipped_inactive"`
	DecidingGrant   *ServiceGrantMatch  `json:"deciding_grant"`
	MatchedGrants   []ServiceGrantMatch `json:"matched_grants"`
}

type ServiceGrantMatch struct {
	ID     TypedID                `json:"id"`
	Name   string                 `json:"name"`
	Effect string                 `json:"effect"`
	Who    ServiceGrantWho        `json:"who"`
	Can    []ServiceGrantAction   `json:"can"`
	On     ServiceGrantOn         `json:"on"`
	Where  ServiceGrantMatchWhere `json:"where"`
}

type ServiceGrantMatchWhere struct {
	Slot   *string `json:"slot,omitempty"`
	Region *string `json:"region,omitempty"`
}

type ServiceGrantUpdate struct {
	Name        *string                  `json:"name,omitempty"`
	Description *string                  `json:"description,omitempty"`
	Enabled     *bool                    `json:"enabled,omitempty"`
	Effect      *string                  `json:"effect,omitempty"`
	Who         *ServiceGrantUpdateWho   `json:"who,omitempty"`
	Can         *[]ServiceGrantAction    `json:"can,omitempty"`
	On          *ServiceGrantUpdateOn    `json:"on,omitempty"`
	Where       *ServiceGrantUpdateWhere `json:"where,omitempty"`
}

type ServiceGrantUpdateWho struct {
	Type     *string `json:"type,omitempty"`
	Selector *string `json:"selector,omitempty"`
}

type ServiceGrantUpdateOn struct {
	Type     *string `json:"type,omitempty"`
	Selector *string `json:"selector,omitempty"`
}

type ServiceGrantUpdateWhere struct {
	Slot   *string `json:"slot,omitempty"`
	Region *string `json:"region,omitempty"`
	// ExpiresAt: RFC 3339 timestamp, or empty string to clear expiration.
	ExpiresAt *string `json:"expires_at,omitempty"`
}

type ListRegionsResponse struct {
	DefaultRegion string   `json:"default_region"`
	Items         []Region `json:"items"`
}

type Region struct {
	Code           string   `json:"code"`
	Name           string   `json:"name"`
	Country        string   `json:"country"`
	Status         string   `json:"status"`
	Default        bool     `json:"default"`
	OnlineHosts    int64    `json:"online_hosts"`
	TotalVcpus     *int64   `json:"total_vcpus,omitempty"`
	FreeVcpus      *float64 `json:"free_vcpus,omitempty"`
	TotalMemoryMb  *int64   `json:"total_memory_mb,omitempty"`
	FreeMemoryMb   *int64   `json:"free_memory_mb,omitempty"`
	LocalNvmePool  bool     `json:"local_nvme_pool"`
	SshGatewayHost string   `json:"ssh_gateway_host"`
}

type ListVolumesResponse struct {
	Items []Volume `json:"items"`
}

type Volume struct {
	ID                     TypedID                   `json:"id"`
	Name                   string                    `json:"name"`
	Region                 string                    `json:"region"`
	HostID                 *string                   `json:"host_id,omitempty"`
	StorageTier            string                    `json:"storage_tier"`
	Filesystem             string                    `json:"filesystem"`
	SizeGb                 int64                     `json:"size_gb"`
	MountPath              string                    `json:"mount_path"`
	State                  string                    `json:"state"`
	AttachedTo             *VolumeAttachedToVariant1 `json:"attached_to,omitempty"`
	SnapshotSchedule       string                    `json:"snapshot_schedule"`
	SnapshotRetention      int64                     `json:"snapshot_retention"`
	RestoredFromSnapshotID *string                   `json:"restored_from_snapshot_id,omitempty"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type VolumeAttachedToVariant1 struct {
	Type      string `json:"type"`
	ID        string `json:"id"`
	MountPath string `json:"mount_path"`
}

type VolumeCreate struct {
	Name              string   `json:"name"`
	Region            *string  `json:"region,omitempty"`
	SizeGb            *int64   `json:"size_gb,omitempty"`
	MountPath         *string  `json:"mount_path,omitempty"`
	SnapshotSchedule  *string  `json:"snapshot_schedule,omitempty"`
	SnapshotRetention *int64   `json:"snapshot_retention,omitempty"`
	SnapshotID        *TypedID `json:"snapshot_id,omitempty"`
}

type VolumeUpdate struct {
	SizeGb            *int64  `json:"size_gb,omitempty"`
	MountPath         *string `json:"mount_path,omitempty"`
	SnapshotSchedule  *string `json:"snapshot_schedule,omitempty"`
	SnapshotRetention *int64  `json:"snapshot_retention,omitempty"`
}

type VolumeAttach struct {
	WorkloadType string  `json:"workload_type"`
	Workload     string  `json:"workload"`
	MountPath    *string `json:"mount_path,omitempty"`
}

type ListVolumeSnapshotsResponse struct {
	Items []VolumeSnapshot `json:"items"`
}

type VolumeSnapshot struct {
	ID             TypedID `json:"id"`
	VolumeID       TypedID `json:"volume_id"`
	VolumeName     string  `json:"volume_name"`
	Name           string  `json:"name"`
	Region         string  `json:"region"`
	SizeGb         int64   `json:"size_gb"`
	SizeBytes      int64   `json:"size_bytes"`
	SHA256         *string `json:"sha256,omitempty"`
	ObjectKey      string  `json:"object_key"`
	StorageBackend string  `json:"storage_backend"`
	Trigger        string  `json:"trigger"`
	State          string  `json:"state"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
}

type VolumeSnapshotCreate struct {
	Name *string `json:"name,omitempty"`
}

type ListRunnerPoolsResponse struct {
	Items []CirunnerPool `json:"items"`
}

type CirunnerPool struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Provider             string   `json:"provider"`
	Scope                string   `json:"scope"`
	Target               string   `json:"target"`
	Region               string   `json:"region"`
	Labels               []string `json:"labels"`
	DefaultSize          string   `json:"default_size"`
	MaxConcurrent        int64    `json:"max_concurrent"`
	TimeoutMinutes       int64    `json:"timeout_minutes"`
	ScratchGb            int64    `json:"scratch_gb"`
	CacheVolumeID        *string  `json:"cache_volume_id,omitempty"`
	FirewallPolicy       *string  `json:"firewall_policy,omitempty"`
	AllowPublicForks     bool     `json:"allow_public_forks"`
	AlertOnFailure       bool     `json:"alert_on_failure"`
	Enabled              bool     `json:"enabled"`
	HasGithubToken       bool     `json:"has_github_token"`
	GithubInstallationID *int64   `json:"github_installation_id,omitempty"`
	WebhookURL           string   `json:"webhook_url"`
	// WebhookSecret: Returned once on creation or rotation.
	WebhookSecret *string `json:"webhook_secret,omitempty"`
	YamlSnippet   string  `json:"yaml_snippet"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
	// UpdatedAt: An RFC 3339 time.
	UpdatedAt string `json:"updated_at"`
}

type CirunnerPoolCreate struct {
	Name string `json:"name"`
	// Provider: Default: `github`
	Provider *string `json:"provider,omitempty"`
	// Scope: Default: `repo`
	Scope  *string `json:"scope,omitempty"`
	Target string  `json:"target"`
	// Region: Default: `dfw`
	Region *string  `json:"region,omitempty"`
	Labels []string `json:"labels,omitempty"`
	// DefaultSize: Default: `4cpu`
	DefaultSize *string `json:"default_size,omitempty"`
	// MaxConcurrent: Default: `2`
	MaxConcurrent *int64 `json:"max_concurrent,omitempty"`
	// TimeoutMinutes: Default: `60`
	TimeoutMinutes *int64 `json:"timeout_minutes,omitempty"`
	// ScratchGb: Default: `20`
	ScratchGb      *int64  `json:"scratch_gb,omitempty"`
	CacheVolumeID  *string `json:"cache_volume_id,omitempty"`
	FirewallPolicy *string `json:"firewall_policy,omitempty"`
	// AllowPublicForks: Default: `false`
	AllowPublicForks *bool `json:"allow_public_forks,omitempty"`
	// AlertOnFailure: Default: `true`
	AlertOnFailure *bool `json:"alert_on_failure,omitempty"`
	// Enabled: Default: `true`
	Enabled *bool `json:"enabled,omitempty"`
	// GithubToken: Fine-grained PAT with repository Administration (read/write) or org Self-hosted
	// runners (read/write) to mint single-use JIT runner configs.
	GithubToken          *string `json:"github_token,omitempty"`
	GithubInstallationID *int64  `json:"github_installation_id,omitempty"`
}

type CirunnerPoolUpdate struct {
	Region               *string   `json:"region,omitempty"`
	Labels               *[]string `json:"labels,omitempty"`
	DefaultSize          *string   `json:"default_size,omitempty"`
	MaxConcurrent        *int64    `json:"max_concurrent,omitempty"`
	TimeoutMinutes       *int64    `json:"timeout_minutes,omitempty"`
	ScratchGb            *int64    `json:"scratch_gb,omitempty"`
	CacheVolumeID        *string   `json:"cache_volume_id,omitempty"`
	FirewallPolicy       *string   `json:"firewall_policy,omitempty"`
	AllowPublicForks     *bool     `json:"allow_public_forks,omitempty"`
	AlertOnFailure       *bool     `json:"alert_on_failure,omitempty"`
	Enabled              *bool     `json:"enabled,omitempty"`
	GithubToken          *string   `json:"github_token,omitempty"`
	GithubInstallationID *int64    `json:"github_installation_id,omitempty"`
}

type ListRunnerJobsResponse struct {
	Items []CirunnerJob `json:"items"`
}

type CirunnerJob struct {
	ID                string  `json:"id"`
	PoolID            string  `json:"pool_id"`
	Provider          string  `json:"provider"`
	ExternalJobID     string  `json:"external_job_id"`
	ExternalRunID     *string `json:"external_run_id,omitempty"`
	Repository        string  `json:"repository"`
	WorkflowName      *string `json:"workflow_name,omitempty"`
	JobName           string  `json:"job_name"`
	Branch            *string `json:"branch,omitempty"`
	CommitSha         *string `json:"commit_sha,omitempty"`
	HtmlURL           *string `json:"html_url,omitempty"`
	RequestedLabel    *string `json:"requested_label,omitempty"`
	SizeProfile       string  `json:"size_profile"`
	Vcpus             int64   `json:"vcpus"`
	MemoryMb          int64   `json:"memory_mb"`
	Region            string  `json:"region"`
	SandboxID         *string `json:"sandbox_id,omitempty"`
	State             string  `json:"state"`
	Conclusion        *string `json:"conclusion,omitempty"`
	ErrorMessage      *string `json:"error_message,omitempty"`
	DurationSeconds   int64   `json:"duration_seconds"`
	Billed4cpuMinutes float64 `json:"billed_4cpu_minutes"`
	GithubEquivUsd    float64 `json:"github_equiv_usd"`
	// QueuedAt: An RFC 3339 time.
	QueuedAt string `json:"queued_at"`
	// StartedAt: An RFC 3339 time.
	StartedAt *string `json:"started_at,omitempty"`
	// CompletedAt: An RFC 3339 time.
	CompletedAt *string `json:"completed_at,omitempty"`
}

type CirunnerSavings struct {
	Month                string                        `json:"month"`
	PoolsCount           int64                         `json:"pools_count"`
	TotalJobs            int64                         `json:"total_jobs"`
	SucceededJobs        int64                         `json:"succeeded_jobs"`
	FailedJobs           int64                         `json:"failed_jobs"`
	ActiveJobs           int64                         `json:"active_jobs"`
	QueuedJobs           int64                         `json:"queued_jobs"`
	TotalSeconds         int64                         `json:"total_seconds"`
	Billed4cpuMinutes    float64                       `json:"billed_4cpu_minutes"`
	Included4cpuMinutes  int64                         `json:"included_4cpu_minutes"`
	MaxConcurrentRunners int64                         `json:"max_concurrent_runners"`
	MaxRunnerVcpus       int64                         `json:"max_runner_vcpus"`
	GithubEquivUsd       float64                       `json:"github_equiv_usd"`
	EstimatedImpulseUsd  float64                       `json:"estimated_impulse_usd"`
	EstimatedSavingsUsd  float64                       `json:"estimated_savings_usd"`
	EstimatedSavingsPct  int64                         `json:"estimated_savings_pct"`
	RunnerTemplateReady  bool                          `json:"runner_template_ready"`
	Profiles             []CirunnerSavingsProfilesItem `json:"profiles"`
}

type CirunnerSavingsProfilesItem struct {
	Code               string  `json:"code"`
	Label              string  `json:"label"`
	Vcpus              int64   `json:"vcpus"`
	MemoryMb           int64   `json:"memory_mb"`
	Norm4cpuMultiplier float64 `json:"norm_4cpu_multiplier"`
	GithubUsdPerMin    float64 `json:"github_usd_per_min"`
}

type Usage struct {
	// PeriodStart: An RFC 3339 time.
	PeriodStart string `json:"period_start"`
	// PeriodEnd: An RFC 3339 time.
	PeriodEnd string    `json:"period_end"`
	Used      UsageUsed `json:"used"`
	Limits    Limits    `json:"limits"`
	// Disk: The disk kept now against limits.disk_gb. Full, the environment's new services,
	// deployments, jobs, job versions, templates and sandboxes are refused (429 quota_exceeded naming
	// disk_gb) until it deletes what it no longer needs or the limit is raised; what runs keeps
	// running.
	Disk   *UsageDisk `json:"disk,omitempty"`
	Traces *TraceDay  `json:"traces,omitempty"`
	// Budgets: The month's budgets the plan sets (build minutes, sandbox hours, egress in GB): an
	// alert opens at 80% and 100%. At 100% of egress_gb_month the workloads' outbound traffic is
	// slowed (egress).
	Budgets []UsageBudgetsItem `json:"budgets"`
	// Alerts: The open alerts about these numbers (usage, disk, tracing_paused).
	Alerts []Alert `json:"alerts"`
	// Egress: The month's egress against the allowance. Once the workloads have sent egress_gb_month,
	// their outbound traffic is slowed, not stopped, until a pack raises the allowance or the month
	// ends; slowing starts and ends within a minute of either.
	Egress *UsageEgress `json:"egress,omitempty"`
}

type UsageUsed struct {
	// VCPUSeconds: Awake vCPU-seconds: each instance's awake time times its vCPUs (builders excluded).
	VCPUSeconds *float64 `json:"vcpu_seconds,omitempty"`
	// MemoryGbSeconds: Awake memory in GiB times seconds.
	MemoryGbSeconds *float64 `json:"memory_gb_seconds,omitempty"`
	// SandboxSeconds: Sandboxes' awake seconds.
	SandboxSeconds *float64 `json:"sandbox_seconds,omitempty"`
	// JobSeconds: Job runs' awake seconds, each attempt's.
	JobSeconds *float64 `json:"job_seconds,omitempty"`
	// BuildSeconds: Build time, each build from its start to its end.
	BuildSeconds *float64 `json:"build_seconds,omitempty"`
	// EgressBytes: Bytes the environment's workloads and builds sent, less what the platform dropped
	// of them (its rate limits, a firewall policy's refusals, a slowed rate).
	EgressBytes *int64 `json:"egress_bytes,omitempty"`
	// ConcurrentVCPUPeak: The largest awake vCPU count this period, as concurrent_vcpu counts it.
	ConcurrentVCPUPeak *float64 `json:"concurrent_vcpu_peak,omitempty"`
	// DiskGb: Disk kept now, in GiB: the memory snapshots its instances keep on their hosts and the
	// images of each service's active and previous deployments and of each job's current version.
	DiskGb *float64 `json:"disk_gb,omitempty"`
}

// UsageDisk: The disk kept now against limits.disk_gb. Full, the environment's new services,
// deployments, jobs, job versions, templates and sandboxes are refused (429 quota_exceeded naming
// disk_gb) until it deletes what it no longer needs or the limit is raised; what runs keeps
// running.
type UsageDisk struct {
	// Full: Whether the environment keeps its disk_gb or more now, so new work that keeps disk is
	// refused.
	Full bool `json:"full"`
}

// TraceDay: The environment's traces today (a UTC day).
type TraceDay struct {
	// Day: The day (UTC).
	Day       string `json:"day"`
	UnitsKept int64  `json:"units_kept"`
	SpansKept int64  `json:"spans_kept"`
	// UnitsLimit: The plan's trace units a day (null: no limit).
	UnitsLimit *int64 `json:"units_limit"`
	// Paused: The day's units are spent: spans are not kept until the day ends.
	Paused bool `json:"paused"`
	// Dropped: Spans not kept today, and the units they would have taken, by reason: quota (past the
	// day's units), pace (past a minute's share of what is left of the day), reserve (the gateway's
	// spans of failed requests past their tenth of the units), trace_cap (past the 2,000 spans a trace
	// keeps), off (tracing was off), untraced (a workload Impulse does not trace), redaction (a secret
	// that could not be read to redact it), lost (spans that could not be stored).
	Dropped map[string]TraceDayDroppedValue `json:"dropped"`
}

type TraceDayDroppedValue struct {
	Spans int64 `json:"spans"`
	Units int64 `json:"units"`
}

type UsageBudgetsItem struct {
	Name  string  `json:"name"`
	Limit float64 `json:"limit"`
	Use   float64 `json:"use"`
	// Share: The percentage of the limit used.
	Share float64 `json:"share"`
}

// UsageEgress: The month's egress against the allowance. Once the workloads have sent
// egress_gb_month, their outbound traffic is slowed, not stopped, until a pack raises the allowance
// or the month ends; slowing starts and ends within a minute of either.
type UsageEgress struct {
	// Slowed: Whether the workloads are slowed now.
	Slowed bool `json:"slowed"`
	// SlowedMbps: The rate the workloads are slowed to, shared between them (each keeps at least 0.1),
	// in megabits a second; null where the plan sets no egress allowance.
	SlowedMbps *float64 `json:"slowed_mbps"`
}

type AlertPage struct {
	Items      []Alert `json:"items"`
	NextCursor *string `json:"next_cursor"`
	// FeedCursor: The feed's head as the list's first page was read (each page answers it): follow GET
	// /alert-events from it.
	FeedCursor string `json:"feed_cursor"`
}

type AlertEventPage struct {
	Items []AlertEvent `json:"items"`
	// NextCursor: Where the next read starts. Always present.
	NextCursor string `json:"next_cursor"`
}

// AlertEvent: An event as the feed and webhooks carry it. Fields are added in later versions, never
// renamed or dropped.
type AlertEvent struct {
	Version int64  `json:"version"`
	ID      string `json:"id"`
	// Type: webhook.test: a webhook's test, sent to it alone.
	Type string `json:"type"`
	// At: An RFC 3339 time.
	At string `json:"at"`
	// Backfill: The environment's first judging recorded what it found: webhooks and email skip it.
	Backfill    bool                  `json:"backfill"`
	Environment AlertEventEnvironment `json:"environment"`
	// Alert: The alert at this event's revision (absent for feed.gap).
	Alert map[string]any `json:"alert,omitempty"`
	// Gap: A feed.gap's scope, its UTC day and resumes_at: the feed records nothing more until then.
	Gap     map[string]any `json:"gap,omitempty"`
	Summary string         `json:"summary"`
}

type AlertEventEnvironment struct {
	ID     string `json:"id"`
	Handle string `json:"handle"`
}

type AlertWebhookList struct {
	Items []AlertWebhook `json:"items"`
}

// AlertWebhook: A webhook receiving the environment's alert events (alert.opened, alert.changed,
// alert.resolved, feed.gap), each delivered at least once within a day, in no order (each carries
// its alert's revision); and webhook.challenge and webhook.test when asked.
type AlertWebhook struct {
	ID string `json:"id"`
	// URL: Its whole URL (to a key with compute:manage alone).
	URL *string `json:"url,omitempty"`
	// URLHost: Its URL's scheme and host.
	URLHost string `json:"url_host"`
	// URLNext: A changed URL waiting for its challenge (to a key with compute:manage alone).
	URLNext *string `json:"url_next,omitempty"`
	// URLChangingTo: A changed URL's scheme and host, served once its challenge is echoed.
	URLChangingTo *string `json:"url_changing_to"`
	State         string  `json:"state"`
	// PausedReason: Paused by its owner; by its host name resolving to no public address; by its
	// receiver answering 410; or after 20 deliveries in a row its receiver refused. PATCH paused false
	// resumes it (one whose receiver answered 410 waits for its challenge's echo, as a new one does).
	PausedReason *string `json:"paused_reason"`
	// Kinds: The alert kinds it receives (empty: every kind).
	Kinds []string `json:"kinds"`
	// MinLevel: The lowest level it is sent an alert at; once sent one, it is sent every later
	// revision of that alert, whatever its level.
	MinLevel string `json:"min_level"`
	// VerifiedAt: An RFC 3339 time.
	VerifiedAt *string `json:"verified_at"`
	// LastSuccessAt: An RFC 3339 time.
	LastSuccessAt *string `json:"last_success_at"`
	// LastFailureAt: An RFC 3339 time.
	LastFailureAt *string `json:"last_failure_at"`
	// LastFailure: How the last failed delivery ended (answered 503, no answer within 5s...).
	LastFailure       *string                    `json:"last_failure"`
	DeliveriesWaiting int64                      `json:"deliveries_waiting"`
	SecretRotation    AlertWebhookSecretRotation `json:"secret_rotation"`
	// Secret: Its signing secret, shown once: when it is made, and (the new one) by a rotation.
	Secret *string `json:"secret,omitempty"`
	// Revision: Send it as If-Match to change the webhook only as you read it.
	Revision string `json:"revision"`
	// CreatedAt: An RFC 3339 time.
	CreatedAt string `json:"created_at"`
}

type AlertWebhookSecretRotation struct {
	// Staged: A new secret is staged: both sign until it is activated.
	Staged bool `json:"staged"`
	// RotatedAt: An RFC 3339 time.
	RotatedAt *string `json:"rotated_at"`
}

type AlertWebhookCreate struct {
	// URL: An https URL on port 443 at a public host name, with no user and no fragment.
	URL string `json:"url"`
	// Kinds: Omitted or empty: every kind.
	Kinds []string `json:"kinds,omitempty"`
	// MinLevel: Default: `warning`
	MinLevel *string `json:"min_level,omitempty"`
}

type AlertWebhookUpdate struct {
	URL      *string   `json:"url,omitempty"`
	Kinds    *[]string `json:"kinds,omitempty"`
	MinLevel *string   `json:"min_level,omitempty"`
	Paused   *bool     `json:"paused,omitempty"`
}

type AlertWebhookTest struct {
	Outcome string `json:"outcome"`
	// Status: The receiver's HTTP status (null: none).
	Status *int64  `json:"status"`
	Detail *string `json:"detail"`
}

type SourceConfig struct {
	Type   string `json:"type"`
	Branch string `json:"branch"`
	// StagingBranch: Optional GitHub branch whose pushes auto-deploy to the built-in staging slot.
	StagingBranch *string `json:"staging_branch,omitempty"`
	Root          string  `json:"root"`
	Builder       *string `json:"builder,omitempty"`
	Repository    *string `json:"repository,omitempty"`
	AutoDeploy    *bool   `json:"auto_deploy,omitempty"`
	// RemoteURL: For git_push, the Impulse remote (the CLI writes it into the repo).
	RemoteURL          *string `json:"remote_url,omitempty"`
	LastDeployedCommit *string `json:"last_deployed_commit,omitempty"`
	// Previews: A github source's: its open pull requests get previews.
	Previews *bool `json:"previews,omitempty"`
	// PreviewBots: A github source's: bots' pull requests get previews too.
	PreviewBots *bool  `json:"preview_bots,omitempty"`
	Revision    string `json:"revision"`
}

type SourceConfigWrite struct {
	// One of its variants: set the fields of one.

	Type json.RawMessage `json:"type,omitempty"`
	// Branch: Default: `main`
	Branch *string `json:"branch,omitempty"`
	// Root: Default: `.`
	Root *string `json:"root,omitempty"`
	// Builder: Default: `auto`
	Builder *string `json:"builder,omitempty"`
	// Repository: owner/name, one this environment's bindings grant.
	Repository *string `json:"repository,omitempty"`
	// StagingBranch: Optional branch whose pushes auto-deploy straight to the built-in staging slot.
	StagingBranch *string `json:"staging_branch,omitempty"`
	// AutoDeploy: Default: `true`
	AutoDeploy *bool `json:"auto_deploy,omitempty"`
	// Previews: A preview for each open pull request into the branch, from the repository's own
	// branches and by people who can write to it, at its own URL, made again at each push and removed
	// when it closes (or after seven days without one). Omitted: as it is (off until turned on).
	Previews *bool `json:"previews,omitempty"`
	// PreviewBots: Bots' pull requests (Dependabot, Renovate) previewed too, with previews on.
	// Omitted: as it is (off).
	PreviewBots *bool `json:"preview_bots,omitempty"`
}

type SourceConfigWriteGitPush struct {
	Type string `json:"type"`
	// Branch: Default: `main`
	Branch *string `json:"branch,omitempty"`
	// Root: Default: `.`
	Root *string `json:"root,omitempty"`
	// Builder: Default: `auto`
	Builder *string `json:"builder,omitempty"`
}

type SourceConfigWriteGithub struct {
	Type string `json:"type"`
	// Repository: owner/name, one this environment's bindings grant.
	Repository string `json:"repository"`
	// Branch: The branch whose pushes deploy: the repository's default branch when not given.
	Branch *string `json:"branch,omitempty"`
	// StagingBranch: Optional branch whose pushes auto-deploy straight to the built-in staging slot.
	StagingBranch *string `json:"staging_branch,omitempty"`
	// Root: Default: `.`
	Root *string `json:"root,omitempty"`
	// AutoDeploy: Default: `true`
	AutoDeploy *bool `json:"auto_deploy,omitempty"`
	// Builder: Default: `auto`
	Builder *string `json:"builder,omitempty"`
	// Previews: A preview for each open pull request into the branch, from the repository's own
	// branches and by people who can write to it, at its own URL, made again at each push and removed
	// when it closes (or after seven days without one). Omitted: as it is (off until turned on).
	Previews *bool `json:"previews,omitempty"`
	// PreviewBots: Bots' pull requests (Dependabot, Renovate) previewed too, with previews on.
	// Omitted: as it is (off).
	PreviewBots *bool `json:"preview_bots,omitempty"`
}

type CreateGithubInstallLinkResponse struct {
	URL string `json:"url"`
	// ExpiresAt: An RFC 3339 time.
	ExpiresAt string `json:"expires_at"`
}

type ListGithubInstallationsResponse struct {
	Items []ListGithubInstallationsResponseItemsItem `json:"items"`
}

type ListGithubInstallationsResponseItemsItem struct {
	InstallationID      int64  `json:"installation_id"`
	Account             string `json:"account"`
	RepositorySelection string `json:"repository_selection"`
	Suspended           *bool  `json:"suspended,omitempty"`
}

type ListGithubRepositoriesResponse struct {
	Items      []ListGithubRepositoriesResponseItemsItem `json:"items"`
	NextCursor *string                                   `json:"next_cursor"`
}

type ListGithubRepositoriesResponseItemsItem struct {
	FullName      string `json:"full_name"`
	DefaultBranch string `json:"default_branch"`
	Private       *bool  `json:"private,omitempty"`
}

type PreviewPage struct {
	Items      []Preview `json:"items"`
	NextCursor *string   `json:"next_cursor"`
}

// Preview: A service's preview of one of its repository's open pull requests: made for one into its
// branch, from the repository's own branch, by a person who can write to the repository (a bot's
// when the source previews bots'), that changes something under its root, within the plan's
// previews. A fork's pull request gets none.
type Preview struct {
	PullRequest int64 `json:"pull_request"`
	// Author: The pull request's author's GitHub login.
	Author string `json:"author"`
	// Branch: Its head's branch.
	Branch string `json:"branch"`
	// CommitSha: Its head commit.
	CommitSha string `json:"commit_sha"`
	// State: waiting: not made yet (its turn for the plan's previews, its build minutes or fetches, or
	// being judged); building (its deployment may wait for the plan's capacity: reason says so);
	// active, at url; failed (its deployment did: its service's deployments say why); destroying;
	// refused (reason says why); skipped: nothing under the service's root changes; removed until its
	// next push (through the API, or after seven days without a push).
	State string `json:"state"`
	// Reason: Why it has no preview made; once one is, why its deployment waits for the plan's
	// capacity while it waits (previews yield to production). Null otherwise.
	Reason *string `json:"reason,omitempty"`
	// Service: Its preview's own service, read with GET /services/{service} (absent while none is
	// made).
	Service *string `json:"service,omitempty"`
	// URL: Absent until it is active.
	URL *string `json:"url,omitempty"`
	// DeployedAt: When its running deployment went live (active alone). An RFC 3339 time.
	DeployedAt *string `json:"deployed_at,omitempty"`
	// ExpiresAt: Removed then unless the pull request is pushed to; the push makes it again. An RFC
	// 3339 time.
	ExpiresAt string `json:"expires_at"`
	// CreatedAt: When its preview was made (absent while none is). An RFC 3339 time.
	CreatedAt *string `json:"created_at,omitempty"`
}

type VulnerabilityPage struct {
	Service string `json:"service"`
	// Deployment: The deployment read (null when the service runs none).
	Deployment *string     `json:"deployment"`
	Sbom       PackageList `json:"sbom"`
	// AdvisoriesUpdatedAt: When the advisories were last brought up to date (null before they first
	// were). Newer advisories are matched once they are. An RFC 3339 time.
	AdvisoriesUpdatedAt *string         `json:"advisories_updated_at"`
	Items               []Vulnerability `json:"items"`
	NextCursor          *string         `json:"next_cursor"`
}

// PackageList: The list of packages the deployment's build found in its image.
type PackageList struct {
	// State: partial: something was not read (its notes say what); unavailable: no list was made (its
	// reason says why).
	State string `json:"state"`
	// Reason: Why no list was made: not_built, the deployment has no image yet (it is building, or its
	// build failed); not_scanned, it was built before packages were listed; not_reported, its build
	// listed none; not_read, its build's list could not be read. Deploying again makes one.
	Reason   *string `json:"reason"`
	Packages int64   `json:"packages"`
	// Os: The image's operating system, as it names itself.
	Os    *string  `json:"os"`
	Notes []string `json:"notes"`
	// ScannedAt: An RFC 3339 time.
	ScannedAt *string `json:"scanned_at"`
}

// Vulnerability: A package of the deployment's image that a published advisory affects.
type Vulnerability struct {
	ID       string                `json:"id"`
	Advisory VulnerabilityAdvisory `json:"advisory"`
	Package  VulnerabilityPackage  `json:"package"`
	// FixedIn: The lowest version that fixes it (null when none is known).
	FixedIn *string `json:"fixed_in"`
	// PlatformManaged: An operating system package of the runtime image the build's template (node,
	// deno, functions, binary) builds on: Impulse moves that image on, and a deployment after it picks
	// up the fix.
	PlatformManaged bool `json:"platform_managed"`
	// Alerts: Whether it raises the service's vulnerability alert: a malicious package; an application
	// package with a known fix, or rated critical or high; an operating system package of an image you
	// chose (a Dockerfile's or an image source's) with a known fix that its distribution ships.
	Alerts bool `json:"alerts"`
	// FoundAt: An RFC 3339 time.
	FoundAt string `json:"found_at"`
}

type VulnerabilityAdvisory struct {
	ID string `json:"id"`
	// Aliases: Its other IDs (a CVE's, for one).
	Aliases []string `json:"aliases"`
	Summary string   `json:"summary"`
	// Severity: As the advisory rates it, or by its CVSS v3 base score; unknown when it has neither.
	Severity string `json:"severity"`
	// Score: The CVSS v3 base score its severity came from.
	Score *float64 `json:"score"`
	// Malicious: The package is reported as malicious: remove it.
	Malicious bool `json:"malicious"`
	// PublishedAt: An RFC 3339 time.
	PublishedAt *string `json:"published_at"`
	// ModifiedAt: An RFC 3339 time.
	ModifiedAt string `json:"modified_at"`
	// URL: Where to read it.
	URL string `json:"url"`
}

type VulnerabilityPackage struct {
	// Ecosystem: npm, Go, or an operating system's release (Debian:13, Alpine:v3.20).
	Ecosystem string `json:"ecosystem"`
	// Name: Its name (an operating system's package by its source package's).
	Name    string `json:"name"`
	Version string `json:"version"`
	// Paths: Where the image holds it (a lockfile, a package.json, a package database, an executable).
	Paths []string `json:"paths"`
}

type SearchTracesResponse struct {
	Items      []TraceSummary `json:"items"`
	NextCursor *string        `json:"next_cursor"`
}

type TraceSummary struct {
	TraceID string `json:"trace_id"`
	// RootName: The root span's name: the earliest span with no parent, or whose parent is in another
	// process. Until one has come (complete is false), the earliest span's.
	RootName string `json:"root_name"`
	// Workload: What made the root span: a service's name, or a job run's ID.
	Workload string `json:"workload"`
	// StartTime: An RFC 3339 time.
	StartTime string `json:"start_time"`
	// DurationMs: From the first span's start to the last span's end.
	DurationMs float64 `json:"duration_ms"`
	SpanCount  int64   `json:"span_count"`
	// Units: The trace units its spans took of their days' (a span of up to 2 KiB as kept is one).
	Units int64 `json:"units"`
	// Status: error: a span's status is an error.
	Status string `json:"status"`
	// Complete: Whether its root span has come.
	Complete bool `json:"complete"`
	// Truncated: Whether spans were left out or cut: to a span's bounds, past the 2,000 spans a trace
	// keeps, or past the day's trace units.
	Truncated bool `json:"truncated"`
	// FirstSeenAt: When Impulse first took one of its spans: the order traces are listed in, and what
	// since filters. An RFC 3339 time.
	FirstSeenAt string `json:"first_seen_at"`
}

// Trace: A trace's summary, and its spans by start.
type Trace struct {
	TraceID string `json:"trace_id"`
	// RootName: The root span's name: the earliest span with no parent, or whose parent is in another
	// process. Until one has come (complete is false), the earliest span's.
	RootName string `json:"root_name"`
	// Workload: What made the root span: a service's name, or a job run's ID.
	Workload string `json:"workload"`
	// StartTime: An RFC 3339 time.
	StartTime string `json:"start_time"`
	// DurationMs: From the first span's start to the last span's end.
	DurationMs float64 `json:"duration_ms"`
	SpanCount  int64   `json:"span_count"`
	// Units: The trace units its spans took of their days' (a span of up to 2 KiB as kept is one).
	Units int64 `json:"units"`
	// Status: error: a span's status is an error.
	Status string `json:"status"`
	// Complete: Whether its root span has come.
	Complete bool `json:"complete"`
	// Truncated: Whether spans were left out or cut: to a span's bounds, past the 2,000 spans a trace
	// keeps, or past the day's trace units.
	Truncated bool `json:"truncated"`
	// FirstSeenAt: When Impulse first took one of its spans: the order traces are listed in, and what
	// since filters. An RFC 3339 time.
	FirstSeenAt string `json:"first_seen_at"`
	Spans       []Span `json:"spans"`
}

// Span: A span, as the workload that made it sent it (every string in it is the workload's), or the
// gateway's own span of a request to a service (origin gateway): named by its method, with the
// request's method, scheme, path (never its query), host, protocol and status, and a wake span
// beneath it when the request waited for its service to start.
type Span struct {
	SpanID string `json:"span_id"`
	// ParentSpanID: Null for a span with no parent.
	ParentSpanID *string `json:"parent_span_id"`
	Name         string  `json:"name"`
	Kind         string  `json:"kind"`
	// StartTime: An RFC 3339 time.
	StartTime     string  `json:"start_time"`
	DurationMs    float64 `json:"duration_ms"`
	Status        string  `json:"status"`
	StatusMessage string  `json:"status_message"`
	// Workload: What made it: a service's name, or a job run's ID.
	Workload string `json:"workload"`
	// DeploymentID: The service's deployment that made it ("" for a job run's).
	DeploymentID string `json:"deployment_id"`
	// Origin: Who made it: the workload, or the gateway in front of the service (its workload is then
	// the service the request was for).
	Origin     string           `json:"origin"`
	Attributes SpanAttributes   `json:"attributes"`
	Events     []SpanEventsItem `json:"events"`
	Links      []SpanLinksItem  `json:"links"`
}

// SpanAttributes: Attributes by key: a string, boolean, integer or number; an array of values; an
// object of attributes; bytes in base64. A number JSON cannot write (NaN, an infinity) is the
// string NaN, Infinity or -Infinity.
type SpanAttributes = map[string]any

type SpanEventsItem struct {
	// Time: An RFC 3339 time.
	Time       string         `json:"time"`
	Name       string         `json:"name"`
	Attributes SpanAttributes `json:"attributes"`
}

type SpanLinksItem struct {
	TraceID    string         `json:"trace_id"`
	SpanID     string         `json:"span_id"`
	Attributes SpanAttributes `json:"attributes"`
}

// OtlpTracesData: OpenTelemetry's JSON encoding of a TracesData (OTLP), IDs in hex.
type OtlpTracesData struct {
	ResourceSpans []map[string]any `json:"resourceSpans"`
}

type Tracing struct {
	// Enabled: Whether the environment keeps its workloads' spans, and the gateway's spans of requests
	// to its services (seven days).
	Enabled bool `json:"enabled"`
	// Previews: Whether pull requests' previews are traced too (off until turned on).
	Previews bool `json:"previews"`
	// SampleRatio: The share of traces kept: of requests to its services, and of those workloads start
	// themselves, as each is told at its start.
	SampleRatio float64 `json:"sample_ratio"`
	// Export: The collector the environment's kept spans are also sent to (null: none).
	Export *TraceExport `json:"export"`
	State  TracingState `json:"state"`
}

type TraceExport struct {
	// Endpoint: The collector's traces URL the spans are sent to.
	Endpoint string              `json:"endpoint"`
	Headers  []TraceExportHeader `json:"headers"`
	State    TraceExportState    `json:"state"`
}

type TraceExportHeader struct {
	// Name: The header, as Authorization.
	Name string `json:"name"`
	// Secret: The environment secret (scope environment: a workload's own of the same name does not
	// count) whose value the header is sent with: cloaked to the endpoint's host, with this header
	// among its headers. It is checked again at every delivery; one no longer cloaked so stops the
	// export.
	Secret string `json:"secret"`
}

type TraceExportState struct {
	// Status: retrying: the last request failed in a way that may pass (no answer, 408, 429 or 5xx):
	// it is sent again from retry_at, waiting from 5 seconds to 5 minutes (longer if the collector's
	// Retry-After asks), spans kept more than an hour ago left out. stopped: the collector answered
	// another status (or a header's secret is no longer cloaked to it, or no longer opens): nothing is
	// sent until the export is set again.
	Status string `json:"status"`
	// LastDeliveredAt: When the collector last took a batch. An RFC 3339 time.
	LastDeliveredAt *string                      `json:"last_delivered_at"`
	LastFailure     *TraceExportStateLastFailure `json:"last_failure"`
	// RetryAt: While retrying: when it is sent again. An RFC 3339 time.
	RetryAt *string `json:"retry_at"`
	// DeliveredToday: The spans the collector took today (UTC), and their trace units.
	DeliveredToday TraceExportStateDeliveredToday `json:"delivered_today"`
	// DroppedToday: The spans not sent today (UTC), and their units: kept more than an hour before
	// they could be sent, or too large for the collector to take in a request of their own.
	DroppedToday TraceExportStateDroppedToday `json:"dropped_today"`
}

type TraceExportStateLastFailure struct {
	// At: An RFC 3339 time.
	At string `json:"at"`
	// Reason: http: the collector answered `status` (null: no valid HTTP status), as a 413 for spans
	// too large even alone (passed, the export delivering still); timeout, unreachable, tls: no answer
	// came (none in time, no connection to a public address, no certificate trusted for its name);
	// secret: a header's secret is no longer one the export may send.
	Reason string `json:"reason"`
	// Status: The collector's HTTP status, for reason http.
	Status *int64 `json:"status"`
}

// TraceExportStateDeliveredToday: The spans the collector took today (UTC), and their trace units.
type TraceExportStateDeliveredToday struct {
	Spans int64 `json:"spans"`
	Units int64 `json:"units"`
}

// TraceExportStateDroppedToday: The spans not sent today (UTC), and their units: kept more than an
// hour before they could be sent, or too large for the collector to take in a request of their own.
type TraceExportStateDroppedToday struct {
	Spans int64 `json:"spans"`
	Units int64 `json:"units"`
}

type TracingState struct {
	// Status: paused: the day's trace units are spent, and spans are not kept until resets_at.
	Status string `json:"status"`
	// EffectiveSampleRatio: The share of requests to its services traced now: sample_ratio, lowered
	// while the recent rate would spend the rest of the day's units before resets_at; 0 while tracing
	// is off or paused (while paused, a failed request is still traced, from the last tenth of the
	// units).
	EffectiveSampleRatio float64 `json:"effective_sample_ratio"`
	// UnitsKept: Trace units kept today (UTC).
	UnitsKept int64 `json:"units_kept"`
	// UnitsLimit: The plan's trace units a day (null: no limit). Sampled spans may take nine tenths of
	// them, no more in a minute than an hour's worth of what is left of the day; the last tenth is
	// kept for the gateway's spans of failed requests it did not sample.
	UnitsLimit *int64 `json:"units_limit"`
	// ResetsAt: When the day's units start again. An RFC 3339 time.
	ResetsAt string `json:"resets_at"`
	// AwaitingRestart: Running instances that started while tracing was off: their spans are kept from
	// their next start.
	AwaitingRestart int64 `json:"awaiting_restart"`
}

type TracingChange struct {
	// Enabled: Omitted: as it is.
	Enabled *bool `json:"enabled,omitempty"`
	// SampleRatio: Omitted: the ratio as it is.
	SampleRatio *float64 `json:"sample_ratio,omitempty"`
	// Previews: Pull requests' previews traced too. Omitted: as it is.
	Previews *bool `json:"previews,omitempty"`
	// Export: Omitted: the export as it is; null: none.
	Export *TraceExportChange `json:"export,omitempty"`
}

type TraceExportChange struct {
	// Endpoint: The collector's OTLP/HTTP endpoint, https on port 443: its base
	// (`https://api.example.com`, sent to `/v1/traces`) or its traces URL (ending in `/v1/traces`); a
	// host name under a public top-level domain, never an address; no user, query or fragment. Spans
	// go as OTLP protobuf, gzip, up to 1,000 in a request (more when one trace's spans were kept
	// together).
	Endpoint string `json:"endpoint"`
	// Headers: The request headers the collector needs (its API key), each named once, none the export
	// sets itself (Content-Type, Content-Encoding) or one that frames or routes a request; their
	// values 16 KiB in all.
	Headers []TraceExportHeader `json:"headers,omitempty"`
}

type ListAuditEventsResponse struct {
	Items      []AuditEvent `json:"items"`
	NextCursor *string      `json:"next_cursor"`
}

// AuditEvent: One change in the environment, or a known key's or sandbox access token's refusal (an
// E2B-compatible call's too). A request taken whose work goes on (outcome allowed) names its
// operation, and that operation's end is a second event: the same action, request ID and operation,
// by system, succeeded or failed with its reason. A command's end is sandbox.exec.end. A key's or
// token's refusals of one action are one event a minute. Events are kept 90 days, and go with the
// environment's purge.
//
// Actions. By a key or a sandbox's access token: upload.create; service.create, service.update,
// service.delete, service.restart, service.source.set, service.preview_destroy; deployment.create
// (a git push's too), deployment.activate; env.set, env.unset; github.install_link.create,
// github.installation.bind (confirmed in the installer's browser, through the key's link; refused,
// installation_not_yours), github.installation.unbind; sandbox.create, sandbox.destroy,
// sandbox.suspend, sandbox.resume, sandbox.extend, sandbox.act_as.replace, sandbox.act_as.drop,
// sandbox.exec, sandbox.exec.signal, sandbox.files.write, sandbox.files.delete,
// sandbox.files.mkdir, sandbox.files.rename, sandbox.port.expose, sandbox.port.unexpose,
// sandbox.port.rotate_token, sandbox.envd_token; template.build, template.delete; job.create,
// job.update, job.delete, job.version.create, job.run, job.run.cancel; schedule.create,
// schedule.update, schedule.delete; firewall_policy.create, firewall_policy.replace,
// firewall_policy.delete; domain.add, domain.update, domain.remove, domain.check; tracing.update;
// alert.webhook_add, alert.webhook_change, alert.webhook_remove, alert.webhook_verify (a challenge
// not echoed, failed), alert.webhook_rotate, alert.webhook_activate_secret, alert.webhook_test.
// Refused, also sandbox.exec.input and sandbox.exec.resize. By the platform: environment.provision,
// environment.change_policy, environment.suspend, environment.unsuspend, environment.terminate,
// environment.restore, environment.reconcile, key.create, key.revoke, binding.put, binding.delete.
// By support: env.set, env.unset, upload.create, service.create, service.delete,
// environment.create, deployment.create, deployment.activate, instance.create, instance.start,
// instance.stop, instance.suspend, instance.resume, instance.destroy, restriction.apply and
// restriction.lift (the restriction's ID; GET /environment shows those in force, with their
// notice). By the system: each operation's end, sandbox.exec.end, deployment.activated,
// deployment.rolled_back (a platform update's too, its reason the copy's), sandbox.expire,
// deployment.create (a GitHub push's, on its delivery; a platform update's, reason_code
// platform_update), deployment.activate (a platform update's return to the deployment it copied,
// reason_code platform_update), sandbox.restart (a security update that cannot wait: the sandbox
// booted again from its files, reason_code platform_update), github.installation.unbind (its
// installation deleted on GitHub), service.preview_made and service.preview_removed (a pull
// request's preview), restriction.lift (a restriction past its expiry).
type AuditEvent struct {
	// ID: The event (aud_…).
	ID string `json:"id"`
	// OccurredAt: When the event was recorded. An RFC 3339 time.
	OccurredAt string `json:"occurred_at"`
	Action     string `json:"action"`
	// ResourceID: The resource; a variable as scope/NAME; null for the environment itself.
	ResourceID *string `json:"resource_id"`
	// Actor: Who: a key's ID and name; a sandbox's ID (access token); platform, and the kind and ID
	// the provider gave; support; system.
	Actor     string `json:"actor"`
	ActorType string `json:"actor_type"`
	Outcome   string `json:"outcome"`
	RequestID string `json:"request_id"`
	// OperationID: The operation an allowed event began and its end closes.
	OperationID *string `json:"operation_id"`
	// ReasonCode: Why it failed, was refused or happened: permission, key_revoked, key_expired,
	// signature_expired (an upload URL used past its expiry), nonzero_exit, ttl, …
	ReasonCode *string `json:"reason_code"`
}

type Problem struct {
	Type          string                     `json:"type"`
	Title         string                     `json:"title"`
	Status        int64                      `json:"status"`
	Detail        *string                    `json:"detail,omitempty"`
	Instance      *string                    `json:"instance,omitempty"`
	Code          string                     `json:"code"`
	RequestID     *string                    `json:"request_id,omitempty"`
	Retryable     *bool                      `json:"retryable,omitempty"`
	RetryAfter    *int64                     `json:"retry_after,omitempty"`
	ResourceID    *string                    `json:"resource_id,omitempty"`
	OperationID   *string                    `json:"operation_id,omitempty"`
	Limit         *ProblemLimit              `json:"limit,omitempty"`
	InvalidParams []ProblemInvalidParamsItem `json:"invalid_params,omitempty"`
}

type ProblemLimit struct {
	Name  *string  `json:"name,omitempty"`
	Value *float64 `json:"value,omitempty"`
}

type ProblemInvalidParamsItem struct {
	Name     string  `json:"name"`
	Code     string  `json:"code"`
	Guidance *string `json:"guidance,omitempty"`
}

// GetEnvironment calls getEnvironment: The calling key's environment, plan limits and current
// usage.
//
// Needs `compute:read`.
func (c *Client) GetEnvironment(ctx context.Context, opts ...CallOption) (*Environment, error) {
	out := new(Environment)
	if err := c.call(ctx, callSpec{operation: "getEnvironment", method: "GET", path: "/environment", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateUpload calls createUpload: Reserve a source upload and receive a single-use presigned PUT
// URL.
//
// Needs `compute:deploy`.
func (c *Client) CreateUpload(ctx context.Context, body CreateUploadRequest, opts ...CallOption) (*Upload, error) {
	out := new(Upload)
	if err := c.call(ctx, callSpec{operation: "createUpload", method: "POST", path: "/uploads", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListServicesParams are ListServices's parameters: each left nil is not sent.
type ListServicesParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListServicesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListServices calls listServices: List services.
//
// Needs `compute:read`.
func (c *Client) ListServices(ctx context.Context, params *ListServicesParams, opts ...CallOption) (*ServicePage, error) {
	q, h := params.encode()
	out := new(ServicePage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listServices", method: "GET", path: "/services", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateService calls createService: Create a service (an HTTP workload or a function service).
// Deploy separately.
//
// Needs `compute:manage`.
func (c *Client) CreateService(ctx context.Context, body ServiceCreate, opts ...CallOption) (*Service, error) {
	out := new(Service)
	if err := c.call(ctx, callSpec{operation: "createService", method: "POST", path: "/services", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetService calls getService: Get service.
//
// Needs `compute:read`.
func (c *Client) GetService(ctx context.Context, service string, opts ...CallOption) (*Service, error) {
	out := new(Service)
	if err := c.call(ctx, callSpec{operation: "getService", method: "GET", path: "/services/" + url.PathEscape(service), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateServiceParams are UpdateService's parameters: each left nil is not sent.
type UpdateServiceParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateServiceParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateService calls updateService: Update scaling, idle behaviour, health check, bindings or
// firewall policy. Name and kind are immutable.
//
// Needs `compute:manage`.
func (c *Client) UpdateService(ctx context.Context, service string, params *UpdateServiceParams, body ServiceUpdate, opts ...CallOption) (*Operation, error) {
	q, h := params.encode()
	out := new(Operation)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateService", method: "PATCH", path: "/services/" + url.PathEscape(service), body: body, mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteService calls deleteService: Delete service.
//
// Needs `compute:manage`.
func (c *Client) DeleteService(ctx context.Context, service string, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "deleteService", method: "DELETE", path: "/services/" + url.PathEscape(service), mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// RestartService calls restartService: Restart service.
//
// Needs `compute:deploy`.
func (c *Client) RestartService(ctx context.Context, service string, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "restartService", method: "POST", path: "/services/" + url.PathEscape(service) + "/actions/restart", mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListDeploymentsParams are ListDeployments's parameters: each left nil is not sent.
type ListDeploymentsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListDeploymentsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListDeployments calls listDeployments: List deployments.
//
// Needs `compute:read`.
func (c *Client) ListDeployments(ctx context.Context, service string, params *ListDeploymentsParams, opts ...CallOption) (*DeploymentPage, error) {
	q, h := params.encode()
	out := new(DeploymentPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listDeployments", method: "GET", path: "/services/" + url.PathEscape(service) + "/deployments", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateDeployment calls createDeployment: Build (if needed) and roll out a new deployment, with
// health-gated automatic rollback.
//
// Needs `compute:deploy`.
func (c *Client) CreateDeployment(ctx context.Context, service string, body DeploymentCreate, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "createDeployment", method: "POST", path: "/services/" + url.PathEscape(service) + "/deployments", body: body, mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDeployment calls getDeployment: Get deployment.
//
// Needs `compute:read`.
func (c *Client) GetDeployment(ctx context.Context, service string, deployment DeploymentID, opts ...CallOption) (*Deployment, error) {
	out := new(Deployment)
	if err := c.call(ctx, callSpec{operation: "getDeployment", method: "GET", path: "/services/" + url.PathEscape(service) + "/deployments/" + url.PathEscape(string(deployment)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ActivateDeployment calls activateDeployment: Roll back (or forward) to an existing deployment.
//
// Its instances take the service's firewall policy as it is now. Refused with 409 quota_exceeded
// when that policy is an allowlist without room for the deployment's bindings' egress grants, each
// binding counted at its most.
//
// Needs `compute:deploy`.
func (c *Client) ActivateDeployment(ctx context.Context, service string, deployment DeploymentID, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "activateDeployment", method: "POST", path: "/services/" + url.PathEscape(service) + "/deployments/" + url.PathEscape(string(deployment)) + "/actions/activate", mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StreamBuildLogsParams are StreamBuildLogs's parameters: each left nil is not sent.
type StreamBuildLogsParams struct {
	Follow *bool
	// Cursor: Where the previous page ended (its next_cursor): the page holds what was logged after
	// it. A stream resumes the same way from Last-Event-ID. It takes precedence over since.
	Cursor *string
	// Limit: Lines a page holds at most (a record's lines stay together).
	Limit       *int64
	LastEventID *string
}

func (p *StreamBuildLogsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Follow != nil {
		q.Add("follow", strconv.FormatBool(*p.Follow))
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.LastEventID != nil {
		h["Last-Event-ID"] = *p.LastEventID
	}
	return q, h
}

// StreamBuildLogs calls streamBuildLogs: Stream build logs.
//
// Needs `compute:read`.
func (c *Client) StreamBuildLogs(ctx context.Context, build BuildID, params *StreamBuildLogsParams, opts ...CallOption) (*http.Response, error) {
	q, h := params.encode()
	return c.callRaw(ctx, callSpec{query: q, headers: h, operation: "streamBuildLogs", method: "GET", path: "/builds/" + url.PathEscape(string(build)) + "/logs", mutation: false, result: resultRaw}, opts)
}

// ListJobsParams are ListJobs's parameters: each left nil is not sent.
type ListJobsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListJobsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListJobs calls listJobs: List jobs.
//
// Needs `compute:read`.
func (c *Client) ListJobs(ctx context.Context, params *ListJobsParams, opts ...CallOption) (*JobPage, error) {
	q, h := params.encode()
	out := new(JobPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listJobs", method: "GET", path: "/jobs", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateJob calls createJob: Create a job, and build its first version from its source.
//
// Needs `compute:manage`.
func (c *Client) CreateJob(ctx context.Context, body JobCreate, opts ...CallOption) (*Job, error) {
	out := new(Job)
	if err := c.call(ctx, callSpec{operation: "createJob", method: "POST", path: "/jobs", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetJob calls getJob: Get job.
//
// Needs `compute:read`.
func (c *Client) GetJob(ctx context.Context, job string, opts ...CallOption) (*Job, error) {
	out := new(Job)
	if err := c.call(ctx, callSpec{operation: "getJob", method: "GET", path: "/jobs/" + url.PathEscape(job), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateJobParams are UpdateJob's parameters: each left nil is not sent.
type UpdateJobParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateJobParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateJob calls updateJob: Change a job's runtime, limits or firewall policy; its next run takes
// them. Name and versions are changed elsewhere.
//
// Needs `compute:manage`.
func (c *Client) UpdateJob(ctx context.Context, job string, params *UpdateJobParams, body JobUpdate, opts ...CallOption) (*Job, error) {
	q, h := params.encode()
	out := new(Job)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateJob", method: "PATCH", path: "/jobs/" + url.PathEscape(job), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteJob calls deleteJob: Delete job.
//
// Needs `compute:manage`.
func (c *Client) DeleteJob(ctx context.Context, job string, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "deleteJob", method: "DELETE", path: "/jobs/" + url.PathEscape(job), mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListJobVersionsParams are ListJobVersions's parameters: each left nil is not sent.
type ListJobVersionsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListJobVersionsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListJobVersions calls listJobVersions: List a job's versions, newest first.
//
// Needs `compute:read`.
func (c *Client) ListJobVersions(ctx context.Context, job string, params *ListJobVersionsParams, opts ...CallOption) (*JobVersionPage, error) {
	q, h := params.encode()
	out := new(JobVersionPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listJobVersions", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/versions", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateJobVersion calls createJobVersion: Build a new version of the job from a source; once
// built, its runs start from it.
//
// Needs `compute:deploy`.
func (c *Client) CreateJobVersion(ctx context.Context, job string, body JobVersionCreate, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "createJobVersion", method: "POST", path: "/jobs/" + url.PathEscape(job) + "/versions", body: body, mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetJobVersion calls getJobVersion: Get a version of the job.
//
// Needs `compute:read`.
func (c *Client) GetJobVersion(ctx context.Context, job string, version JobVersionID, opts ...CallOption) (*JobVersion, error) {
	out := new(JobVersion)
	if err := c.call(ctx, callSpec{operation: "getJobVersion", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/versions/" + url.PathEscape(string(version)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListJobRunsParams are ListJobRuns's parameters: each left nil is not sent.
type ListJobRunsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListJobRunsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListJobRuns calls listJobRuns: List a job's runs, newest first (each kept 30 days after it ends).
//
// Needs `compute:read`.
func (c *Client) ListJobRuns(ctx context.Context, job string, params *ListJobRunsParams, opts ...CallOption) (*JobRunPage, error) {
	q, h := params.encode()
	out := new(JobRunPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listJobRuns", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/runs", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StartJobRun calls startJobRun: Start a run of the job's current version.
//
// The run's first attempt is admitted against the environment's awake capacity as it starts: over
// it, the start is refused (`429 quota_exceeded`) and nothing waits for room. The operation's
// resource is the run; it settles when the run ends. A job should be safe to run again: a run whose
// attempt the platform loses is made again.
//
// Needs `compute:deploy`.
func (c *Client) StartJobRun(ctx context.Context, job string, body *JobRunStart, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "startJobRun", method: "POST", path: "/jobs/" + url.PathEscape(job) + "/runs", body: optional(body), mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetJobRun calls getJobRun: Get a run of the job.
//
// Needs `compute:read`.
func (c *Client) GetJobRun(ctx context.Context, job string, run JobRunID, opts ...CallOption) (*JobRun, error) {
	out := new(JobRun)
	if err := c.call(ctx, callSpec{operation: "getJobRun", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/runs/" + url.PathEscape(string(run)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CancelJobRun calls cancelJobRun: Cancel a run. Its attempt's workload is stopped and the run ends
// cancelled; a run that has ended is left as it is.
//
// Needs `compute:deploy`.
func (c *Client) CancelJobRun(ctx context.Context, job string, run JobRunID, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "cancelJobRun", method: "POST", path: "/jobs/" + url.PathEscape(job) + "/runs/" + url.PathEscape(string(run)) + "/actions/cancel", mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListSchedulesParams are ListSchedules's parameters: each left nil is not sent.
type ListSchedulesParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListSchedulesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListSchedules calls listSchedules: List the job's schedules, newest first.
//
// Needs `compute:read`.
func (c *Client) ListSchedules(ctx context.Context, job string, params *ListSchedulesParams, opts ...CallOption) (*SchedulePage, error) {
	q, h := params.encode()
	out := new(SchedulePage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listSchedules", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/schedules", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSchedule calls createSchedule: Create a schedule that starts a run of the job at each tick
// of its cron.
//
// A tick starts a run of the job's current version, as a run's start does (its arguments and
// variables its job's and its environment's), or is skipped, with the reason kept on the schedule:
// while a run the schedule started has not ended and its overlap is `forbid`; while the environment
// is suspended; before the job has a version; over the plan's awake capacity (nothing waits for
// room). A tick fires within a few seconds of its minute. Ticks missed while the service was
// unavailable are fired as one when it is back, if the last of them is less than an hour late. The
// environment's plan bounds its schedules across its jobs (`schedules`).
//
// Needs `compute:manage`.
func (c *Client) CreateSchedule(ctx context.Context, job string, body ScheduleCreate, opts ...CallOption) (*Schedule, error) {
	out := new(Schedule)
	if err := c.call(ctx, callSpec{operation: "createSchedule", method: "POST", path: "/jobs/" + url.PathEscape(job) + "/schedules", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSchedule calls getSchedule: Get a schedule of the job.
//
// Needs `compute:read`.
func (c *Client) GetSchedule(ctx context.Context, job string, schedule ScheduleID, opts ...CallOption) (*Schedule, error) {
	out := new(Schedule)
	if err := c.call(ctx, callSpec{operation: "getSchedule", method: "GET", path: "/jobs/" + url.PathEscape(job) + "/schedules/" + url.PathEscape(string(schedule)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateScheduleParams are UpdateSchedule's parameters: each left nil is not sent.
type UpdateScheduleParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateScheduleParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateSchedule calls updateSchedule: Change a schedule's cron, overlap or whether it ticks.
//
// A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. Its runs
// under way are left as they are. Send its `revision` as `If-Match` to change it only as you read
// it.
//
// Needs `compute:manage`.
func (c *Client) UpdateSchedule(ctx context.Context, job string, schedule ScheduleID, params *UpdateScheduleParams, body ScheduleUpdate, opts ...CallOption) (*Schedule, error) {
	q, h := params.encode()
	out := new(Schedule)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateSchedule", method: "PATCH", path: "/jobs/" + url.PathEscape(job) + "/schedules/" + url.PathEscape(string(schedule)), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSchedule calls deleteSchedule: Delete a schedule. It ticks no more; the runs it started go
// on to their end.
//
// `204`, and again for one deleted already.
//
// Needs `compute:manage`.
func (c *Client) DeleteSchedule(ctx context.Context, job string, schedule ScheduleID, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteSchedule", method: "DELETE", path: "/jobs/" + url.PathEscape(job) + "/schedules/" + url.PathEscape(string(schedule)), mutation: true, result: resultEmpty}, nil, opts)
}

// ListFunctionSchedulesParams are ListFunctionSchedules's parameters: each left nil is not sent.
type ListFunctionSchedulesParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListFunctionSchedulesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListFunctionSchedules calls listFunctionSchedules: List the function service's schedules, newest
// first.
//
// Needs `compute:read`.
func (c *Client) ListFunctionSchedules(ctx context.Context, service string, params *ListFunctionSchedulesParams, opts ...CallOption) (*FunctionSchedulePage, error) {
	q, h := params.encode()
	out := new(FunctionSchedulePage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listFunctionSchedules", method: "GET", path: "/services/" + url.PathEscape(service) + "/schedules", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateFunctionSchedule calls createFunctionSchedule: Create a schedule that calls one of the
// function service's functions at each tick of its cron.
//
// A tick makes a run of the function: a call of `POST /{function}` with the schedule's body (`{}`
// when it has none) and `Content-Type: application/json`, made by the platform, at most once. The
// call carries `X-Impulse-Schedule` (the schedule's ID), which only the platform sets, and no
// credential: no `Authorization` and no `apikey`, whether or not the function verifies its callers.
// A function that reads its caller's `Authorization` finds none; use the service-role key its auth
// binding gives. A tick is skipped, with the reason kept on the schedule: while a run it made has
// not ended and its overlap is `forbid` (with `allow`, while ten have not); while the environment
// is suspended; while the service's active deployment serves no function of that name. A tick fires
// within a few seconds of its minute; ticks missed while the platform was unavailable are fired as
// one when it is back, if the last of them is less than an hour late. An environment has a few
// calls open at once at most: a run waits its turn, and one not called within an hour of its tick
// is lost. Only a function service takes schedules (`409` `capability_unavailable` otherwise), and
// only a function its active deployment serves (any valid name before its first deployment). The
// environment's plan bounds its schedules across its jobs and its functions (`schedules`). A retry
// with the same `Idempotency-Key` whose body differs only in whitespace is the same request.
//
// Needs `compute:manage`.
func (c *Client) CreateFunctionSchedule(ctx context.Context, service string, body FunctionScheduleCreate, opts ...CallOption) (*FunctionSchedule, error) {
	out := new(FunctionSchedule)
	if err := c.call(ctx, callSpec{operation: "createFunctionSchedule", method: "POST", path: "/services/" + url.PathEscape(service) + "/schedules", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetFunctionSchedule calls getFunctionSchedule: Get a schedule of the function service.
//
// Needs `compute:read`.
func (c *Client) GetFunctionSchedule(ctx context.Context, service string, schedule ScheduleID, opts ...CallOption) (*FunctionSchedule, error) {
	out := new(FunctionSchedule)
	if err := c.call(ctx, callSpec{operation: "getFunctionSchedule", method: "GET", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateFunctionScheduleParams are UpdateFunctionSchedule's parameters: each left nil is not sent.
type UpdateFunctionScheduleParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateFunctionScheduleParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateFunctionSchedule calls updateFunctionSchedule: Change a function's schedule's function,
// cron, overlap, body or whether it ticks.
//
// A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. A new
// function must be one the service's active deployment serves. A new body is what its next calls
// send (`null`: none). Its runs under way are left as they are. Send its `revision` as `If-Match`
// to change it only as you read it.
//
// Needs `compute:manage`.
func (c *Client) UpdateFunctionSchedule(ctx context.Context, service string, schedule ScheduleID, params *UpdateFunctionScheduleParams, body FunctionScheduleUpdate, opts ...CallOption) (*FunctionSchedule, error) {
	q, h := params.encode()
	out := new(FunctionSchedule)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateFunctionSchedule", method: "PATCH", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteFunctionSchedule calls deleteFunctionSchedule: Delete a function's schedule. It ticks no
// more; the runs it made go on to their end.
//
// `204`, and again for one deleted already. Deleting the service deletes its schedules.
//
// Needs `compute:manage`.
func (c *Client) DeleteFunctionSchedule(ctx context.Context, service string, schedule ScheduleID, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteFunctionSchedule", method: "DELETE", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)), mutation: true, result: resultEmpty}, nil, opts)
}

// ListFunctionRunsParams are ListFunctionRuns's parameters: each left nil is not sent.
type ListFunctionRunsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListFunctionRunsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListFunctionRuns calls listFunctionRuns: List the schedule's function runs, newest first.
//
// A run is kept for 30 days after it ends, and stays readable here when its schedule is deleted.
//
// Needs `compute:read`.
func (c *Client) ListFunctionRuns(ctx context.Context, service string, schedule ScheduleID, params *ListFunctionRunsParams, opts ...CallOption) (*FunctionRunPage, error) {
	q, h := params.encode()
	out := new(FunctionRunPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listFunctionRuns", method: "GET", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)) + "/runs", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetFunctionRun calls getFunctionRun: Get a run of the schedule.
//
// Needs `compute:read`.
func (c *Client) GetFunctionRun(ctx context.Context, service string, schedule ScheduleID, run FunctionRunID, opts ...CallOption) (*FunctionRun, error) {
	out := new(FunctionRun)
	if err := c.call(ctx, callSpec{operation: "getFunctionRun", method: "GET", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)) + "/runs/" + url.PathEscape(string(run)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// TriggerFunctionSchedule calls triggerFunctionSchedule: Trigger a function schedule immediately.
//
// Needs `compute:deploy`.
func (c *Client) TriggerFunctionSchedule(ctx context.Context, service string, schedule ScheduleID, opts ...CallOption) (*FunctionRun, error) {
	out := new(FunctionRun)
	if err := c.call(ctx, callSpec{operation: "triggerFunctionSchedule", method: "POST", path: "/services/" + url.PathEscape(service) + "/schedules/" + url.PathEscape(string(schedule)) + "/trigger", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetServiceSlots calls getServiceSlots: Inspect production and staging deployment slots for a
// service.
//
// Needs `compute:read`.
func (c *Client) GetServiceSlots(ctx context.Context, service string, opts ...CallOption) (*map[string]any, error) {
	out := new(map[string]any)
	if err := c.call(ctx, callSpec{operation: "getServiceSlots", method: "GET", path: "/services/" + url.PathEscape(service) + "/slots", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateStagingSlot calls updateStagingSlot: Update ImpulseID protection settings for staging and
// preview URLs.
//
// Needs `compute:manage`.
func (c *Client) UpdateStagingSlot(ctx context.Context, service string, opts ...CallOption) (*map[string]any, error) {
	out := new(map[string]any)
	if err := c.call(ctx, callSpec{operation: "updateStagingSlot", method: "PATCH", path: "/services/" + url.PathEscape(service) + "/slots/staging", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ClearStagingSlot calls clearStagingSlot: Clear the service's staging slot and retire its staging
// instances.
//
// Needs `compute:deploy`.
func (c *Client) ClearStagingSlot(ctx context.Context, service string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "clearStagingSlot", method: "DELETE", path: "/services/" + url.PathEscape(service) + "/slots/staging", mutation: true, result: resultEmpty}, nil, opts)
}

// PromoteStagingSlot calls promoteStagingSlot: Promote the staging slot's built image to production
// (all-at-once, canary split, or swap).
//
// Needs `compute:deploy`.
func (c *Client) PromoteStagingSlot(ctx context.Context, service string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "promoteStagingSlot", method: "POST", path: "/services/" + url.PathEscape(service) + "/slots/staging/promote", mutation: true, result: resultEmpty}, nil, opts)
}

// SetServiceCanary calls setServiceCanary: Start, adjust, promote (100), or abort (0) a manual
// canary traffic split.
//
// Needs `compute:deploy`.
func (c *Client) SetServiceCanary(ctx context.Context, service string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "setServiceCanary", method: "POST", path: "/services/" + url.PathEscape(service) + "/canary", mutation: true, result: resultEmpty}, nil, opts)
}

// GetServiceMetricsParams are GetServiceMetrics's parameters: each left nil is not sent.
type GetServiceMetricsParams struct {
	Range *string
	Slot  *string
}

func (p *GetServiceMetricsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Range != nil {
		q.Add("range", *p.Range)
	}
	if p.Slot != nil {
		q.Add("slot", *p.Slot)
	}
	return q, h
}

// GetServiceMetrics calls getServiceMetrics: Get per-service request volume, error rates, latency
// percentiles, cold starts, and deploy markers.
//
// Needs `compute:read`.
func (c *Client) GetServiceMetrics(ctx context.Context, service string, params *GetServiceMetricsParams, opts ...CallOption) (*map[string]any, error) {
	q, h := params.encode()
	out := new(map[string]any)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "getServiceMetrics", method: "GET", path: "/services/" + url.PathEscape(service) + "/metrics", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListServiceIssuesParams are ListServiceIssues's parameters: each left nil is not sent.
type ListServiceIssuesParams struct {
	State *string
	Limit *int64
}

func (p *ListServiceIssuesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.State != nil {
		q.Add("state", *p.State)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListServiceIssues calls listServiceIssues: List grouped 5xx, upstream, and crash issues for a
// service.
//
// Needs `compute:read`.
func (c *Client) ListServiceIssues(ctx context.Context, service string, params *ListServiceIssuesParams, opts ...CallOption) (*map[string]any, error) {
	q, h := params.encode()
	out := new(map[string]any)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listServiceIssues", method: "GET", path: "/services/" + url.PathEscape(service) + "/issues", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateServiceIssue calls updateServiceIssue: Resolve, reopen, or ignore a grouped service issue.
//
// Needs `compute:manage`.
func (c *Client) UpdateServiceIssue(ctx context.Context, service string, issue string, opts ...CallOption) (*map[string]any, error) {
	out := new(map[string]any)
	if err := c.call(ctx, callSpec{operation: "updateServiceIssue", method: "PATCH", path: "/services/" + url.PathEscape(service) + "/issues/" + url.PathEscape(issue), mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListSandboxesParams are ListSandboxes's parameters: each left nil is not sent.
type ListSandboxesParams struct {
	Cursor *string
	Limit  *int64
	// Label: Filter by a `key=value` label.
	Label *string
}

func (p *ListSandboxesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.Label != nil {
		q.Add("label", *p.Label)
	}
	return q, h
}

// ListSandboxes calls listSandboxes: List sandboxes.
//
// Needs `compute:read`.
func (c *Client) ListSandboxes(ctx context.Context, params *ListSandboxesParams, opts ...CallOption) (*SandboxPage, error) {
	q, h := params.encode()
	out := new(SandboxPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listSandboxes", method: "GET", path: "/sandboxes", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSandbox calls createSandbox: Create a sandbox from a template (a snapshot restore, not a
// cold boot). Returns when ready.
//
// Needs `compute:sandbox`.
func (c *Client) CreateSandbox(ctx context.Context, body SandboxCreate, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "createSandbox", method: "POST", path: "/sandboxes", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSandbox calls getSandbox: Get sandbox.
//
// Needs `compute:read`.
func (c *Client) GetSandbox(ctx context.Context, sandbox string, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "getSandbox", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DestroySandbox calls destroySandbox: Destroy sandbox.
//
// Needs `compute:sandbox`.
func (c *Client) DestroySandbox(ctx context.Context, sandbox string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "destroySandbox", method: "DELETE", path: "/sandboxes/" + url.PathEscape(sandbox), mutation: true, result: resultEmpty}, nil, opts)
}

// SuspendSandbox calls suspendSandbox: Snapshot memory + disk and release the sandbox's RAM. State
// is retained on its host until TTL.
//
// Needs `compute:sandbox`.
func (c *Client) SuspendSandbox(ctx context.Context, sandbox string, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "suspendSandbox", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/actions/suspend", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ResumeSandbox calls resumeSandbox: Resume sandbox.
//
// Needs `compute:sandbox`.
func (c *Client) ResumeSandbox(ctx context.Context, sandbox string, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "resumeSandbox", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/actions/resume", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ExtendSandbox calls extendSandbox: Make the sandbox expire its TTL from now, within its plan's
// maximum lifetime from its creation.
//
// Needs `compute:sandbox`.
func (c *Client) ExtendSandbox(ctx context.Context, sandbox string, body SandboxExtend, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "extendSandbox", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/actions/extend", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ForkSandbox calls forkSandbox: Create a copy-on-write fork of a sandbox (from an existing
// checkpoint or an automatic live snapshot).
//
// Needs `compute:sandbox`.
func (c *Client) ForkSandbox(ctx context.Context, sandbox string, body *SandboxFork, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "forkSandbox", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/actions/fork", body: optional(body), mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListSandboxCheckpoints calls listSandboxCheckpoints: List named checkpoints for a sandbox, newest
// first.
//
// Needs `compute:read`.
func (c *Client) ListSandboxCheckpoints(ctx context.Context, sandbox string, opts ...CallOption) (*ListSandboxCheckpointsResponse, error) {
	out := new(ListSandboxCheckpointsResponse)
	if err := c.call(ctx, callSpec{operation: "listSandboxCheckpoints", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/checkpoints", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSandboxCheckpoint calls createSandboxCheckpoint: Capture a named copy-on-write checkpoint
// of a running or suspended sandbox.
//
// Needs `compute:sandbox`.
func (c *Client) CreateSandboxCheckpoint(ctx context.Context, sandbox string, body *SandboxCheckpointCreate, opts ...CallOption) (*SandboxCheckpoint, error) {
	out := new(SandboxCheckpoint)
	if err := c.call(ctx, callSpec{operation: "createSandboxCheckpoint", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/checkpoints", body: optional(body), mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSandboxCheckpoint calls getSandboxCheckpoint: Get a sandbox checkpoint by ID or name.
//
// Needs `compute:read`.
func (c *Client) GetSandboxCheckpoint(ctx context.Context, sandbox string, checkpoint string, opts ...CallOption) (*SandboxCheckpoint, error) {
	out := new(SandboxCheckpoint)
	if err := c.call(ctx, callSpec{operation: "getSandboxCheckpoint", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/checkpoints/" + url.PathEscape(checkpoint), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSandboxCheckpoint calls deleteSandboxCheckpoint: Delete a sandbox checkpoint and reclaim
// disk space.
//
// Needs `compute:sandbox`.
func (c *Client) DeleteSandboxCheckpoint(ctx context.Context, sandbox string, checkpoint string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteSandboxCheckpoint", method: "DELETE", path: "/sandboxes/" + url.PathEscape(sandbox) + "/checkpoints/" + url.PathEscape(checkpoint), mutation: true, result: resultEmpty}, nil, opts)
}

// RestoreSandboxCheckpoint calls restoreSandboxCheckpoint: Instantly restore a sandbox in-place to
// a named checkpoint (disk + Firecracker memory snapshot).
//
// Needs `compute:sandbox`.
func (c *Client) RestoreSandboxCheckpoint(ctx context.Context, sandbox string, checkpoint string, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "restoreSandboxCheckpoint", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/checkpoints/" + url.PathEscape(checkpoint) + "/actions/restore", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ReplaceSandboxActAs calls replaceSandboxActAs: Give a sandbox made with act_as another access
// token for its user.
//
// The token is checked as a create's is (422 act_as_refused when it is refused, 503 when the Auth
// service does not answer), and must be for the auth binding and the user the sandbox was made
// with. The sandbox's host then serves it in place of the one before, within seconds; a copy of
// that one a process made stays valid until its own end. The token it is served already, handed in
// again, changes nothing. A sandbox holds at most 16 tokens that have not ended: another is refused
// (429 rate_limited) until one ends. A sandbox made without act_as takes none (409
// lifecycle_conflict): what a sandbox acts as is fixed when it is made. When replacements cross,
// the last to be accepted is served.
//
// Needs `compute:sandbox`.
func (c *Client) ReplaceSandboxActAs(ctx context.Context, sandbox string, body SandboxActAsReplace, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "replaceSandboxActAs", method: "PUT", path: "/sandboxes/" + url.PathEscape(sandbox) + "/act_as", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DropSandboxActAs calls dropSandboxActAs: Stop serving a sandbox's act_as token.
//
// Within seconds the sandbox's host serves no token. The sandbox keeps its auth binding and user,
// so replaceSandboxActAs can give it a token again. A copy a process made stays valid until the
// token's own end.
//
// Needs `compute:sandbox`.
func (c *Client) DropSandboxActAs(ctx context.Context, sandbox string, opts ...CallOption) (*Sandbox, error) {
	out := new(Sandbox)
	if err := c.call(ctx, callSpec{operation: "dropSandboxActAs", method: "DELETE", path: "/sandboxes/" + url.PathEscape(sandbox) + "/act_as", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StartExec calls startExec: Start a command in the sandbox (it runs in the sandbox's guest, never
// on its host).
//
// Runs as the sandbox's default user unless `user` names another, in the user's home unless `cwd`
// names a directory. A suspended sandbox is resumed first, admitted as a resume (`429` at the
// plan's caps). With `wait: true`, the call returns once the command ends (its `timeout_seconds`
// bounds it), with up to 1 MiB of each stream; that output is then read, so a retry of the start
// returns the exec without it. Wherever a command's output is returned (here, `streamExecOutput`
// and `attachExec`, each to a key with `compute:sandbox` only), each secret value the sandbox was
// given (but one of fewer than 4 bytes, not counting its trailing line ends) shows as `[redacted]`,
// wherever records cut it; a value whose start was returned before its end was written shows only
// its end as `[redacted]` (a start that waits holds its output until the command ends), and one
// that ends more than half of the read that returned its start past the start of the record it
// begins in (by records or by bytes: a read holds at most 2,048 records or 512 KiB, and one cut
// short by bytes more than 448 KiB), or cut by missed output (a `gap`, output the sandbox no longer
// holds before where a stream resumes, or the timeout of a start that waits), may show in part.
// While one of the sandbox's secrets cannot be read, its commands' output is not returned: a start
// that waits answers `503`, before anything runs, as an output stream and an attach do; so it does,
// to retry, while what the environment's open output holds to redact it is at its bound. A start
// that waits takes a `timeout_seconds` of at most 3600, and counts while it waits against the
// output streams and attaches an environment may have open (`429` past them). Otherwise it returns
// the exec; read it with `streamExecOutput` (SSE) or `attachExec` (WebSocket). A retry with the
// same `Idempotency-Key` returns the exec the first request started, or the problem it got.
//
// Needs `compute:sandbox`.
func (c *Client) StartExec(ctx context.Context, sandbox string, body ExecCreate, opts ...CallOption) (*ExecSession, error) {
	out := new(ExecSession)
	if err := c.call(ctx, callSpec{operation: "startExec", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetExec calls getExec: Get exec. A suspended sandbox's exec is answered as it was when the
// sandbox slept.
//
// Needs `compute:read`.
func (c *Client) GetExec(ctx context.Context, sandbox string, exec ExecID, opts ...CallOption) (*ExecSession, error) {
	out := new(ExecSession)
	if err := c.call(ctx, callSpec{operation: "getExec", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec/" + url.PathEscape(string(exec)), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StreamExecOutputParams are StreamExecOutput's parameters: each left nil is not sent.
type StreamExecOutputParams struct {
	LastEventID *string
}

func (p *StreamExecOutputParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.LastEventID != nil {
		h["Last-Event-ID"] = *p.LastEventID
	}
	return q, h
}

// StreamExecOutput calls streamExecOutput: Output-only SSE stream; resumable with Last-Event-ID.
//
// Events: `stdout`, `stderr` or `tty` with the record's sequence number as its ID and its bytes
// base64-encoded, each secret value the sandbox was given shown as `[redacted]`, as `startExec`
// says; `gap` (`{"after_seq":n,"next_seq":m}`) when records were missed; and a last `exit` with the
// ExecSession. A stream cut short (the sandbox suspended or destroyed under it, or its guest not
// reached) ends with an `error` event, `{"code":…,"message":…}`. A stream lasts while its key
// does: once the key is revoked or expires it ends with an `error` event, `unauthenticated`. Each
// record is read once: resume after the last ID seen. A suspended sandbox is resumed first. Output
// streams and attaches open at once in an environment are bounded (`429`).
//
// Needs `compute:sandbox`.
func (c *Client) StreamExecOutput(ctx context.Context, sandbox string, exec ExecID, params *StreamExecOutputParams, opts ...CallOption) (*http.Response, error) {
	q, h := params.encode()
	return c.callRaw(ctx, callSpec{query: q, headers: h, operation: "streamExecOutput", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec/" + url.PathEscape(string(exec)) + "/output", mutation: false, result: resultRaw}, opts)
}

// WriteExecInput calls writeExecInput: Write to an exec's standard input (or its terminal), and
// optionally close it.
//
// Applied once and in order, whoever writes: one write at a time, so a write may wait (up to 30 s)
// for another, and then answers `503` to send it again. `accepted` is how much of `data` the
// command took (less when it stopped reading its input for a while); write the rest again. A retry
// answers what its first attempt came to.
//
// Needs `compute:sandbox`.
func (c *Client) WriteExecInput(ctx context.Context, sandbox string, exec ExecID, body ExecInput, opts ...CallOption) (*ExecInputResult, error) {
	out := new(ExecInputResult)
	if err := c.call(ctx, callSpec{operation: "writeExecInput", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec/" + url.PathEscape(string(exec)) + "/input", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// SignalExec calls signalExec: Send a signal to an exec's process group.
//
// Sent once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it
// while it is on its way.
//
// Needs `compute:sandbox`.
func (c *Client) SignalExec(ctx context.Context, sandbox string, exec ExecID, body ExecSignal, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "signalExec", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec/" + url.PathEscape(string(exec)) + "/signal", body: body, mutation: true, result: resultEmpty}, nil, opts)
}

// ResizeExec calls resizeExec: Resize an exec's terminal.
//
// Applied once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for
// it while it is on its way.
//
// Needs `compute:sandbox`.
func (c *Client) ResizeExec(ctx context.Context, sandbox string, exec ExecID, body TerminalSize, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "resizeExec", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/exec/" + url.PathEscape(string(exec)) + "/resize", body: body, mutation: true, result: resultEmpty}, nil, opts)
}

// ReadFileParams are ReadFile's parameters: each left nil is not sent.
type ReadFileParams struct {
	// Path: A path in the sandbox, absolute or relative to the user's home. `.` elements and repeated
	// or trailing slashes are dropped; a `..` element is refused. Required.
	Path *string
	// User: The user of the sandbox the call acts as, by name or numeric ID, with that user's
	// permissions (the sandbox's default user when absent).
	User *string
}

func (p *ReadFileParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Path != nil {
		q.Add("path", *p.Path)
	}
	if p.User != nil {
		q.Add("user", *p.User)
	}
	return q, h
}

// ReadFile calls readFile: Read a file.
//
// The file's bytes, with its length when the guest knows it (a file that says it is empty yet has
// bytes, as `/proc` files do, is streamed to its end). A file over the plan's
// `max_file_transfer_mb` is refused (`429 quota_exceeded`) before a byte is sent. The bytes are
// what one open of the file reads: once they are on their way, a file replaced meanwhile (an
// editor's save, a move, an upload), a read that fails, or a file that shrinks cuts the response
// off, so a client sees a broken transfer rather than a short file or a mix of two; retry it. A
// file appended to meanwhile downloads whole, up to its size when the download began. A suspended
// sandbox is resumed first. Downloads, uploads, listings and deletes open at once in an environment
// are bounded (`429`), and on the service (`503`). A refusal by the sandbox answers `422
// invalid_params` naming `path` with the sandbox's reason: `not_found`, `permission_denied`,
// `not_a_directory` or `is_a_directory`.
//
// Needs `compute:sandbox`.
func (c *Client) ReadFile(ctx context.Context, sandbox string, params *ReadFileParams, opts ...CallOption) (*http.Response, error) {
	q, h := params.encode()
	return c.callRaw(ctx, callSpec{query: q, headers: h, operation: "readFile", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/files", mutation: false, result: resultRaw}, opts)
}

// WriteFileParams are WriteFile's parameters: each left nil is not sent.
type WriteFileParams struct {
	// Path: A path in the sandbox, absolute or relative to the user's home. `.` elements and repeated
	// or trailing slashes are dropped; a `..` element is refused. Required.
	Path *string
	// User: The user of the sandbox the call acts as, by name or numeric ID, with that user's
	// permissions (the sandbox's default user when absent).
	User *string
	// ContentDigest: RFC 9530: `sha-256=:<base64>:`. Checked before the file is replaced, and part of
	// the request's fingerprint.
	ContentDigest *string
}

func (p *WriteFileParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Path != nil {
		q.Add("path", *p.Path)
	}
	if p.User != nil {
		q.Add("user", *p.User)
	}
	if p.ContentDigest != nil {
		h["Content-Digest"] = *p.ContentDigest
	}
	return q, h
}

// WriteFile calls writeFile: Write a file.
//
// The body is written under a temporary name beside the file, then renamed over it, so a reader
// never sees half a file. Missing directories are made. A replaced file keeps its permission bits
// exactly: read, write and execute for its owner, group and others, not setuid, setgid or sticky
// (the new file belongs to the user who wrote it). A symlink at the path is replaced, as `mv`
// would, not followed. A directory, anything other than a regular file, or a path too long for a
// temporary name beside it, is refused. A body over the plan's `max_file_transfer_mb` is refused
// (`413`), before any of it is read when its length is given; one that stops arriving for 30 s is
// given up. With a `Content-Digest` (`sha-256`), a body that does not match it changes nothing
// (`422`). The temporary file is written as the file the upload made and no other: if something in
// the sandbox moves or replaces it while it is written, the upload is refused (`409`). A sandbox
// whose guest software predates these guards refuses uploads (`409`). Applied once per
// `Idempotency-Key`: a retry is answered as its first attempt came to, or, when that attempt
// changed nothing, uploads anew. A client that sends its body without waiting for `100 Continue`
// has it read before a retry is answered from the record.
//
// Needs `compute:sandbox`.
func (c *Client) WriteFile(ctx context.Context, sandbox string, params *WriteFileParams, body io.Reader, opts ...CallOption) error {
	q, h := params.encode()
	return c.call(ctx, callSpec{query: q, headers: h, operation: "writeFile", method: "PUT", path: "/sandboxes/" + url.PathEscape(sandbox) + "/files", binary: body, mutation: true, result: resultEmpty}, nil, opts)
}

// DeleteFileParams are DeleteFile's parameters: each left nil is not sent.
type DeleteFileParams struct {
	// Path: A path in the sandbox, absolute or relative to the user's home. `.` elements and repeated
	// or trailing slashes are dropped; a `..` element is refused. Required.
	Path *string
	// User: The user of the sandbox the call acts as, by name or numeric ID, with that user's
	// permissions (the sandbox's default user when absent).
	User *string
	// Recursive: Delete a directory and everything in it.
	Recursive *bool
}

func (p *DeleteFileParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Path != nil {
		q.Add("path", *p.Path)
	}
	if p.User != nil {
		q.Add("user", *p.User)
	}
	if p.Recursive != nil {
		q.Add("recursive", strconv.FormatBool(*p.Recursive))
	}
	return q, h
}

// DeleteFile calls deleteFile: Delete a file or directory.
//
// A symlink is removed itself, not what it names; a directory only with `recursive`, and never `/`.
// A recursive delete runs in the sandbox to its end; one not finished within two minutes answers
// `503`, and until it ends, another recursive delete of the tree, however named (its retry
// included), answers `503` with `Retry-After`. Applied once per `Idempotency-Key`.
//
// Needs `compute:sandbox`.
func (c *Client) DeleteFile(ctx context.Context, sandbox string, params *DeleteFileParams, opts ...CallOption) error {
	q, h := params.encode()
	return c.call(ctx, callSpec{query: q, headers: h, operation: "deleteFile", method: "DELETE", path: "/sandboxes/" + url.PathEscape(sandbox) + "/files", mutation: true, result: resultEmpty}, nil, opts)
}

// ListFilesParams are ListFiles's parameters: each left nil is not sent.
type ListFilesParams struct {
	// Path: A path in the sandbox, absolute or relative to the user's home. `.` elements and repeated
	// or trailing slashes are dropped; a `..` element is refused. Required.
	Path *string
	// User: The user of the sandbox the call acts as, by name or numeric ID, with that user's
	// permissions (the sandbox's default user when absent).
	User *string
}

func (p *ListFilesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Path != nil {
		q.Add("path", *p.Path)
	}
	if p.User != nil {
		q.Add("user", *p.User)
	}
	return q, h
}

// ListFiles calls listFiles: List a directory.
//
// Every entry of the directory (following the path if it is a symlink), sorted by name. Names that
// are not UTF-8 are counted in `unlisted`, not listed; a directory of more than 100,000 names is
// listed in part (`partial`). A page that fails once the listing is on its way cuts the response
// off.
//
// Needs `compute:sandbox`.
func (c *Client) ListFiles(ctx context.Context, sandbox string, params *ListFilesParams, opts ...CallOption) (*ListFilesResponse, error) {
	q, h := params.encode()
	out := new(ListFilesResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listFiles", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/ls", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StatFileParams are StatFile's parameters: each left nil is not sent.
type StatFileParams struct {
	// Path: A path in the sandbox, absolute or relative to the user's home. `.` elements and repeated
	// or trailing slashes are dropped; a `..` element is refused. Required.
	Path *string
	// User: The user of the sandbox the call acts as, by name or numeric ID, with that user's
	// permissions (the sandbox's default user when absent).
	User *string
}

func (p *StatFileParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Path != nil {
		q.Add("path", *p.Path)
	}
	if p.User != nil {
		q.Add("user", *p.User)
	}
	return q, h
}

// StatFile calls statFile: Describe a file (a symlink itself, with its target).
//
// Needs `compute:sandbox`.
func (c *Client) StatFile(ctx context.Context, sandbox string, params *StatFileParams, opts ...CallOption) (*FileEntry, error) {
	q, h := params.encode()
	out := new(FileEntry)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "statFile", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/stat", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// MakeDirectory calls makeDirectory: Make a directory.
//
// With its missing parents unless `parents` is false. Applied once per `Idempotency-Key`.
//
// Needs `compute:sandbox`.
func (c *Client) MakeDirectory(ctx context.Context, sandbox string, body MakeDirectoryRequest, opts ...CallOption) (*MakeDirectoryResult, error) {
	out := new(MakeDirectoryResult)
	if err := c.call(ctx, callSpec{operation: "makeDirectory", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/mkdir", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// RenameFile calls renameFile: Rename or move a file or directory.
//
// The destination is replaced unless `overwrite` is false (then `409 name_conflict` if it exists).
// A path not found is named in `invalid_params` (`to` when the source is there, else `from`).
// Applied once per `Idempotency-Key`.
//
// Needs `compute:sandbox`.
func (c *Client) RenameFile(ctx context.Context, sandbox string, body RenameFileRequest, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "renameFile", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/rename", body: body, mutation: true, result: resultEmpty}, nil, opts)
}

// ListPorts calls listPorts: List a sandbox's exposed ports.
//
// Needs `compute:read`.
func (c *Client) ListPorts(ctx context.Context, sandbox string, opts ...CallOption) (*ListPortsResponse, error) {
	out := new(ListPortsResponse)
	if err := c.call(ctx, callSpec{operation: "listPorts", method: "GET", path: "/sandboxes/" + url.PathEscape(sandbox) + "/ports", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ExposePort calls exposePort: Expose a guest port at
// https://{port}-{sandbox}.{region}.sbx.impulse.run, token-gated unless public.
//
// Exposes one of the sandbox's guest ports through the region's gateways, or changes whether an
// exposed one is public. A private port answers only requests that carry its access token in the
// Impulse-Preview-Token header (APIs, your backend); the token never goes in a URL, and the preview
// domain never sets a cookie. A browser or an iframe needs a public port: its URL is unguessable,
// anyone who has it may open it, and it dies with the sandbox. Making a port public drops its
// token; making it private again mints a new one; an exposed port asked for as it is stays as it
// is. A token lives as long as its port stays exposed (so at most as long as the sandbox), unless
// token_ttl gives it an expiry: at most the sandbox's remaining life, named only when this request
// mints the token. A request let in stays held to what let it in: once the port is made private,
// its token is replaced or its token expires, a request already on its way (a WebSocket, a stream)
// is cut. The access token is in this answer only, when this request minted it: a retry with the
// same Idempotency-Key answers 409 secret_already_issued, and rotating the token mints a new one in
// its place. A cookie a sandbox's answer sets is its own preview hostname's alone (any Domain
// attribute is dropped), and a Clear-Site-Data header is dropped. A sandbox exposes at most 8
// ports. A suspended sandbox wakes for a request that may reach it.
//
// Needs `compute:sandbox`.
func (c *Client) ExposePort(ctx context.Context, sandbox string, body ExposePortRequest, opts ...CallOption) (*ExposedPort, error) {
	out := new(ExposedPort)
	if err := c.call(ctx, callSpec{operation: "exposePort", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/ports", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UnexposePort calls unexposePort: Unexpose a port.
//
// Its URL stops taking requests at once, and a connection already open through it (a WebSocket, a
// request in flight) is cut moments later.
//
// Needs `compute:sandbox`.
func (c *Client) UnexposePort(ctx context.Context, sandbox string, port int64, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "unexposePort", method: "DELETE", path: "/sandboxes/" + url.PathEscape(sandbox) + "/ports/" + strconv.FormatInt(port, 10), mutation: true, result: resultEmpty}, nil, opts)
}

// RotatePortToken calls rotatePortToken: Give a private port a new access token in place of its old
// one.
//
// The port stays exposed and private throughout: no request without a token gets through. Each
// gateway switches tokens as it gets the change, normally well under a second after this answer:
// from then on it takes the new token, refuses the old one, and cuts a request let in with the old
// one that is still on its way (a WebSocket, a stream). Until then a gateway still takes the old
// token and answers the new one 401, so a client that uses the new token at once should retry a 401
// for a moment before rotating again. The new token is in this answer only: a retry with the same
// Idempotency-Key answers 409 secret_already_issued, and another rotation mints another. token_ttl
// gives the new token an expiry, at most the sandbox's remaining life; without it the token lives
// as long as the port stays exposed. A public port has no token to rotate (409), and a suspended
// environment's tokens are not rotated (unexposing the port revokes its token there).
//
// Needs `compute:sandbox`.
func (c *Client) RotatePortToken(ctx context.Context, sandbox string, port int64, body *RotatePortTokenRequest, opts ...CallOption) (*ExposedPort, error) {
	out := new(ExposedPort)
	if err := c.call(ctx, callSpec{operation: "rotatePortToken", method: "POST", path: "/sandboxes/" + url.PathEscape(sandbox) + "/ports/" + strconv.FormatInt(port, 10) + "/actions/rotate-token", body: optional(body), mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListTemplates calls listTemplates: List templates.
//
// Needs `compute:read`.
func (c *Client) ListTemplates(ctx context.Context, opts ...CallOption) (*ListTemplatesResponse, error) {
	out := new(ListTemplatesResponse)
	if err := c.call(ctx, callSpec{operation: "listTemplates", method: "GET", path: "/templates", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateTemplate calls createTemplate: Build a custom sandbox template from a Dockerfile source
// upload or an image.
//
// Builds the environment's template `name` with the builder, as a deployment is built: its build
// minutes, its builds at once and its limits are the environment's. A name the environment has
// rebuilds that template: the image it has, with its user and description, keeps serving creates
// until the new one is built (when the rebuild's take its place), and stays if the build fails; one
// build at a time (`409`). A built-in template's name is refused, unless the environment has its
// own template of the name, made before the built-in was: that one is rebuilt. The operation (kind
// `template.build`) ends with the build.
//
// Needs `compute:manage`.
func (c *Client) CreateTemplate(ctx context.Context, body CreateTemplateRequest, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "createTemplate", method: "POST", path: "/templates", body: body, mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTemplate calls getTemplate: Get a template, built-in or custom.
//
// Needs `compute:read`.
func (c *Client) GetTemplate(ctx context.Context, template string, opts ...CallOption) (*Template, error) {
	out := new(Template)
	if err := c.call(ctx, callSpec{operation: "getTemplate", method: "GET", path: "/templates/" + url.PathEscape(template), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteTemplate calls deleteTemplate: Delete a custom template.
//
// New sandboxes can no longer be made from it; sandboxes made from it keep running from the image
// they were made from. A build of it on its way fails. `204`, and again for one already gone; a
// built-in template is `409`.
//
// Needs `compute:manage`.
func (c *Client) DeleteTemplate(ctx context.Context, template string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteTemplate", method: "DELETE", path: "/templates/" + url.PathEscape(template), mutation: true, result: resultEmpty}, nil, opts)
}

// ListEnvVarsParams are ListEnvVars's parameters: each left nil is not sent.
type ListEnvVarsParams struct {
	// Scope: `environment` (default), `@previews` (pull requests' previews' own, over their
	// service's), or a workload name.
	Scope *string
}

func (p *ListEnvVarsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Scope != nil {
		q.Add("scope", *p.Scope)
	}
	return q, h
}

// ListEnvVars calls listEnvVars: Env vars and secrets (secret values are never returned).
//
// Needs `compute:read`.
func (c *Client) ListEnvVars(ctx context.Context, params *ListEnvVarsParams, opts ...CallOption) (*ListEnvVarsResponse, error) {
	q, h := params.encode()
	out := new(ListEnvVarsResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listEnvVars", method: "GET", path: "/env", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// SetEnvVarParams are SetEnvVar's parameters: each left nil is not sent.
type SetEnvVarParams struct {
	// Scope: `environment` (default), `@previews` (pull requests' previews' own, over their
	// service's), or a workload name. A pull request's preview's name is refused (409
	// preview_managed).
	Scope *string
}

func (p *SetEnvVarParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Scope != nil {
		q.Add("scope", *p.Scope)
	}
	return q, h
}

// SetEnvVar calls setEnvVar: Set an env var or secret. Running workloads pick it up on next deploy
// or restart (or immediately with `apply`).
//
// Needs `compute:manage`.
func (c *Client) SetEnvVar(ctx context.Context, name string, params *SetEnvVarParams, body SetEnvVarRequest, opts ...CallOption) (*EnvVar, error) {
	q, h := params.encode()
	out := new(EnvVar)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "setEnvVar", method: "PUT", path: "/env/" + url.PathEscape(name), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UnsetEnvVarParams are UnsetEnvVar's parameters: each left nil is not sent.
type UnsetEnvVarParams struct {
	// Scope: `environment` (default), `@previews` (pull requests' previews' own, over their
	// service's), or a workload name. A pull request's preview's name is refused (409
	// preview_managed).
	Scope *string
}

func (p *UnsetEnvVarParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Scope != nil {
		q.Add("scope", *p.Scope)
	}
	return q, h
}

// UnsetEnvVar calls unsetEnvVar: Unset env var.
//
// Needs `compute:manage`.
func (c *Client) UnsetEnvVar(ctx context.Context, name string, params *UnsetEnvVarParams, opts ...CallOption) error {
	q, h := params.encode()
	return c.call(ctx, callSpec{query: q, headers: h, operation: "unsetEnvVar", method: "DELETE", path: "/env/" + url.PathEscape(name), mutation: true, result: resultEmpty}, nil, opts)
}

// ListBindings calls listBindings: Project services pushed in by the control plane (names, variable
// names and which are plain; values never returned).
//
// Needs `compute:read`.
func (c *Client) ListBindings(ctx context.Context, opts ...CallOption) (*ListBindingsResponse, error) {
	out := new(ListBindingsResponse)
	if err := c.call(ctx, callSpec{operation: "listBindings", method: "GET", path: "/bindings", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListDomainsParams are ListDomains's parameters: each left nil is not sent.
type ListDomainsParams struct {
	Cursor *string
	Limit  *int64
	// Service: Only the domains naming this service (its ID or name).
	Service *string
}

func (p *ListDomainsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.Service != nil {
		q.Add("service", *p.Service)
	}
	return q, h
}

// ListDomains calls listDomains: List the environment's custom domains.
//
// Needs `compute:read`.
func (c *Client) ListDomains(ctx context.Context, params *ListDomainsParams, opts ...CallOption) (*DomainPage, error) {
	q, h := params.encode()
	out := new(DomainPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listDomains", method: "GET", path: "/domains", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// AddDomain calls addDomain: Add a custom domain.
//
// The domain is pending, with the two records to add at the name's DNS: a CNAME to the
// environment's target, and a TXT record proving the name is yours (keep it: renewals check it). It
// is checked at once, then on a back-off, and verified once both are seen and its CAA records allow
// the platform's authority. Anyone can add any name; the first environment whose own TXT value is
// seen holds it.
//
// Needs `compute:manage`.
func (c *Client) AddDomain(ctx context.Context, body DomainCreate, opts ...CallOption) (*Domain, error) {
	out := new(Domain)
	if err := c.call(ctx, callSpec{operation: "addDomain", method: "POST", path: "/domains", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetDomain calls getDomain: Get a custom domain, with its records as last seen.
//
// Needs `compute:read`.
func (c *Client) GetDomain(ctx context.Context, domain string, opts ...CallOption) (*Domain, error) {
	out := new(Domain)
	if err := c.call(ctx, callSpec{operation: "getDomain", method: "GET", path: "/domains/" + url.PathEscape(domain), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateDomainParams are UpdateDomain's parameters: each left nil is not sent.
type UpdateDomainParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateDomainParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateDomain calls updateDomain: Name another service for a domain (or none). Its records and
// certificate stay as they are.
//
// Send its `revision` as `If-Match` to change it only as you read it.
//
// Needs `compute:manage`.
func (c *Client) UpdateDomain(ctx context.Context, domain string, params *UpdateDomainParams, body DomainUpdate, opts ...CallOption) (*Domain, error) {
	q, h := params.encode()
	out := new(Domain)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateDomain", method: "PATCH", path: "/domains/" + url.PathEscape(domain), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveDomain calls removeDomain: Remove a custom domain. Its name is held no longer; adding it
// again needs no change to its records.
//
// Needs `compute:manage`.
func (c *Client) RemoveDomain(ctx context.Context, domain string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "removeDomain", method: "DELETE", path: "/domains/" + url.PathEscape(domain), mutation: true, result: resultEmpty}, nil, opts)
}

// CheckDomain calls checkDomain: Check a domain's records now, and start its automatic checks
// again.
//
// Answers with the domain as just checked; its lookups take a few seconds at most. A few checks a
// minute per domain.
//
// Needs `compute:manage`.
func (c *Client) CheckDomain(ctx context.Context, domain string, opts ...CallOption) (*Domain, error) {
	out := new(Domain)
	if err := c.call(ctx, callSpec{operation: "checkDomain", method: "POST", path: "/domains/" + url.PathEscape(domain) + "/check", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListFirewallPolicies calls listFirewallPolicies: List firewall policies.
//
// Needs `compute:read`.
func (c *Client) ListFirewallPolicies(ctx context.Context, opts ...CallOption) (*ListFirewallPoliciesResponse, error) {
	out := new(ListFirewallPoliciesResponse)
	if err := c.call(ctx, callSpec{operation: "listFirewallPolicies", method: "GET", path: "/firewall-policies", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateFirewallPolicy calls createFirewallPolicy: Create firewall policy.
//
// Needs `compute:manage`.
func (c *Client) CreateFirewallPolicy(ctx context.Context, body FirewallPolicyWrite, opts ...CallOption) (*FirewallPolicy, error) {
	out := new(FirewallPolicy)
	if err := c.call(ctx, callSpec{operation: "createFirewallPolicy", method: "POST", path: "/firewall-policies", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListSshkeys calls listSSHKeys: List registered SSH public keys authorized for regional sandbox
// SSH & SFTP access.
//
// Needs `compute:read`.
func (c *Client) ListSshkeys(ctx context.Context, opts ...CallOption) (*ListSshkeysResponse, error) {
	out := new(ListSshkeysResponse)
	if err := c.call(ctx, callSpec{operation: "listSSHKeys", method: "GET", path: "/ssh-keys", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateSshkey calls createSSHKey: Register an OpenSSH public key (Ed25519, ECDSA, or RSA >=
// 2048-bit) for sandbox SSH & SFTP access.
//
// Needs `compute:manage`.
func (c *Client) CreateSshkey(ctx context.Context, body SshkeyCreate, opts ...CallOption) (*Sshkey, error) {
	out := new(Sshkey)
	if err := c.call(ctx, callSpec{operation: "createSSHKey", method: "POST", path: "/ssh-keys", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteSshkey calls deleteSSHKey: Revoke a registered SSH public key by ID or name.
//
// Needs `compute:manage`.
func (c *Client) DeleteSshkey(ctx context.Context, key string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteSSHKey", method: "DELETE", path: "/ssh-keys/" + url.PathEscape(key), mutation: true, result: resultEmpty}, nil, opts)
}

// ListServiceGrants calls listServiceGrants: List Multi-Agent Service Grants (Who -> Can -> On ->
// Where RBAC rules) in this environment.
//
// Needs `compute:read`.
func (c *Client) ListServiceGrants(ctx context.Context, opts ...CallOption) (*ListServiceGrantsResponse, error) {
	out := new(ListServiceGrantsResponse)
	if err := c.call(ctx, callSpec{operation: "listServiceGrants", method: "GET", path: "/grants", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateServiceGrant calls createServiceGrant: Create a Multi-Agent Service Grant (Allow or Deny
// rule with explicit-deny precedence).
//
// Needs `compute:manage`.
func (c *Client) CreateServiceGrant(ctx context.Context, body ServiceGrantCreate, opts ...CallOption) (*ServiceGrant, error) {
	out := new(ServiceGrant)
	if err := c.call(ctx, callSpec{operation: "createServiceGrant", method: "POST", path: "/grants", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// EvaluateServiceGrants calls evaluateServiceGrants: Simulate a request against active Service
// Grants to see whether it is allowed or denied and which grant decided it.
//
// Needs `compute:read`.
func (c *Client) EvaluateServiceGrants(ctx context.Context, body ServiceGrantEvaluateRequest, opts ...CallOption) (*ServiceGrantEvaluateResponse, error) {
	out := new(ServiceGrantEvaluateResponse)
	if err := c.call(ctx, callSpec{operation: "evaluateServiceGrants", method: "POST", path: "/grants/evaluate", body: body, mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetServiceGrant calls getServiceGrant: Fetch one Service Grant by grt_ ID or name.
//
// Needs `compute:read`.
func (c *Client) GetServiceGrant(ctx context.Context, grant string, opts ...CallOption) (*ServiceGrant, error) {
	out := new(ServiceGrant)
	if err := c.call(ctx, callSpec{operation: "getServiceGrant", method: "GET", path: "/grants/" + url.PathEscape(grant), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateServiceGrant calls updateServiceGrant: Update, enable/disable, or change the scope/actions
// of an existing Service Grant.
//
// Needs `compute:manage`.
func (c *Client) UpdateServiceGrant(ctx context.Context, grant string, body ServiceGrantUpdate, opts ...CallOption) (*ServiceGrant, error) {
	out := new(ServiceGrant)
	if err := c.call(ctx, callSpec{operation: "updateServiceGrant", method: "PATCH", path: "/grants/" + url.PathEscape(grant), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteServiceGrant calls deleteServiceGrant: Revoke and delete a Service Grant by ID or name.
//
// Needs `compute:manage`.
func (c *Client) DeleteServiceGrant(ctx context.Context, grant string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteServiceGrant", method: "DELETE", path: "/grants/" + url.PathEscape(grant), mutation: true, result: resultEmpty}, nil, opts)
}

// ListRegions calls listRegions: List available ImpulseCompute bare-metal regions, live host
// capacity, local NVMe pool readiness, and regional SSH gateway hostnames.
//
// Needs `compute:read`.
func (c *Client) ListRegions(ctx context.Context, opts ...CallOption) (*ListRegionsResponse, error) {
	out := new(ListRegionsResponse)
	if err := c.call(ctx, callSpec{operation: "listRegions", method: "GET", path: "/regions", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListVolumes calls listVolumes: List persistent local bare-metal NVMe volumes in this environment.
//
// Needs `compute:read`.
func (c *Client) ListVolumes(ctx context.Context, opts ...CallOption) (*ListVolumesResponse, error) {
	out := new(ListVolumesResponse)
	if err := c.call(ctx, callSpec{operation: "listVolumes", method: "GET", path: "/volumes", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateVolume calls createVolume: Create a persistent local bare-metal NVMe ext4 volume
// (optionally restored from an object-storage snapshot in any region).
//
// Needs `compute:manage`.
func (c *Client) CreateVolume(ctx context.Context, body VolumeCreate, opts ...CallOption) (*Volume, error) {
	out := new(Volume)
	if err := c.call(ctx, callSpec{operation: "createVolume", method: "POST", path: "/volumes", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetVolume calls getVolume: Fetch one persistent NVMe volume by vol_ ID or name.
//
// Needs `compute:read`.
func (c *Client) GetVolume(ctx context.Context, volume string, opts ...CallOption) (*Volume, error) {
	out := new(Volume)
	if err := c.call(ctx, callSpec{operation: "getVolume", method: "GET", path: "/volumes/" + url.PathEscape(volume), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateVolume calls updateVolume: Extend volume capacity (GiB) or update mount_path and automated
// object-storage snapshot schedule.
//
// Needs `compute:manage`.
func (c *Client) UpdateVolume(ctx context.Context, volume string, body VolumeUpdate, opts ...CallOption) (*Volume, error) {
	out := new(Volume)
	if err := c.call(ctx, callSpec{operation: "updateVolume", method: "PATCH", path: "/volumes/" + url.PathEscape(volume), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteVolume calls deleteVolume: Delete a detached persistent NVMe volume.
//
// Needs `compute:manage`.
func (c *Client) DeleteVolume(ctx context.Context, volume string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteVolume", method: "DELETE", path: "/volumes/" + url.PathEscape(volume), mutation: true, result: resultEmpty}, nil, opts)
}

// AttachVolume calls attachVolume: Attach a local NVMe persistent volume exclusively to a worker or
// sandbox at mount_path (/dev/vdc -> /data).
//
// Needs `compute:manage`.
func (c *Client) AttachVolume(ctx context.Context, volume string, body VolumeAttach, opts ...CallOption) (*Volume, error) {
	out := new(Volume)
	if err := c.call(ctx, callSpec{operation: "attachVolume", method: "POST", path: "/volumes/" + url.PathEscape(volume) + "/actions/attach", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DetachVolume calls detachVolume: Detach a persistent NVMe volume from its currently attached
// workload.
//
// Needs `compute:manage`.
func (c *Client) DetachVolume(ctx context.Context, volume string, opts ...CallOption) (*Volume, error) {
	out := new(Volume)
	if err := c.call(ctx, callSpec{operation: "detachVolume", method: "POST", path: "/volumes/" + url.PathEscape(volume) + "/actions/detach", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListVolumeSnapshots calls listVolumeSnapshots: List point-in-time object-storage snapshots for a
// volume.
//
// Needs `compute:read`.
func (c *Client) ListVolumeSnapshots(ctx context.Context, volume string, opts ...CallOption) (*ListVolumeSnapshotsResponse, error) {
	out := new(ListVolumeSnapshotsResponse)
	if err := c.call(ctx, callSpec{operation: "listVolumeSnapshots", method: "GET", path: "/volumes/" + url.PathEscape(volume) + "/snapshots", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateVolumeSnapshot calls createVolumeSnapshot: Capture an on-demand object-storage snapshot of
// a local NVMe volume for backup or cross-region restore.
//
// Needs `compute:manage`.
func (c *Client) CreateVolumeSnapshot(ctx context.Context, volume string, body *VolumeSnapshotCreate, opts ...CallOption) (*VolumeSnapshot, error) {
	out := new(VolumeSnapshot)
	if err := c.call(ctx, callSpec{operation: "createVolumeSnapshot", method: "POST", path: "/volumes/" + url.PathEscape(volume) + "/snapshots", body: optional(body), mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteVolumeSnapshot calls deleteVolumeSnapshot: Delete a volume snapshot by vsn_ ID or name.
//
// Needs `compute:manage`.
func (c *Client) DeleteVolumeSnapshot(ctx context.Context, volume string, snapshot string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteVolumeSnapshot", method: "DELETE", path: "/volumes/" + url.PathEscape(volume) + "/snapshots/" + url.PathEscape(snapshot), mutation: true, result: resultEmpty}, nil, opts)
}

// ListRunnerPools calls listRunnerPools: List ephemeral Firecracker CI runner pools in the
// environment.
//
// Needs `compute:read`.
func (c *Client) ListRunnerPools(ctx context.Context, opts ...CallOption) (*ListRunnerPoolsResponse, error) {
	out := new(ListRunnerPoolsResponse)
	if err := c.call(ctx, callSpec{operation: "listRunnerPools", method: "GET", path: "/runners/pools", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateRunnerPool calls createRunnerPool: Create an ephemeral Firecracker CI runner pool and
// generate its HMAC webhook secret.
//
// Needs `compute:manage`.
func (c *Client) CreateRunnerPool(ctx context.Context, body CirunnerPoolCreate, opts ...CallOption) (*CirunnerPool, error) {
	out := new(CirunnerPool)
	if err := c.call(ctx, callSpec{operation: "createRunnerPool", method: "POST", path: "/runners/pools", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetRunnerPool calls getRunnerPool: Get one CI runner pool by ID (rnp_...) or name.
//
// Needs `compute:read`.
func (c *Client) GetRunnerPool(ctx context.Context, pool string, opts ...CallOption) (*CirunnerPool, error) {
	out := new(CirunnerPool)
	if err := c.call(ctx, callSpec{operation: "getRunnerPool", method: "GET", path: "/runners/pools/" + url.PathEscape(pool), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateRunnerPool calls updateRunnerPool: Update CI runner pool concurrency, labels, cache volume,
// or credentials.
//
// Needs `compute:manage`.
func (c *Client) UpdateRunnerPool(ctx context.Context, pool string, body CirunnerPoolUpdate, opts ...CallOption) (*CirunnerPool, error) {
	out := new(CirunnerPool)
	if err := c.call(ctx, callSpec{operation: "updateRunnerPool", method: "PATCH", path: "/runners/pools/" + url.PathEscape(pool), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteRunnerPool calls deleteRunnerPool: Delete a CI runner pool and stop accepting webhook
// dispatches for it.
//
// Needs `compute:manage`.
func (c *Client) DeleteRunnerPool(ctx context.Context, pool string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteRunnerPool", method: "DELETE", path: "/runners/pools/" + url.PathEscape(pool), mutation: true, result: resultEmpty}, nil, opts)
}

// RotateRunnerWebhookSecret calls rotateRunnerWebhookSecret: Rotate a CI runner pool's HMAC-SHA256
// webhook signing secret.
//
// Needs `compute:manage`.
func (c *Client) RotateRunnerWebhookSecret(ctx context.Context, pool string, opts ...CallOption) (*CirunnerPool, error) {
	out := new(CirunnerPool)
	if err := c.call(ctx, callSpec{operation: "rotateRunnerWebhookSecret", method: "POST", path: "/runners/pools/" + url.PathEscape(pool) + "/actions/rotate-webhook-secret", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListRunnerJobsParams are ListRunnerJobs's parameters: each left nil is not sent.
type ListRunnerJobsParams struct {
	Pool  *string
	State *string
	Limit *int64
}

func (p *ListRunnerJobsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Pool != nil {
		q.Add("pool", *p.Pool)
	}
	if p.State != nil {
		q.Add("state", *p.State)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListRunnerJobs calls listRunnerJobs: List recent ephemeral Firecracker CI runner jobs.
//
// Needs `compute:read`.
func (c *Client) ListRunnerJobs(ctx context.Context, params *ListRunnerJobsParams, opts ...CallOption) (*ListRunnerJobsResponse, error) {
	q, h := params.encode()
	out := new(ListRunnerJobsResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listRunnerJobs", method: "GET", path: "/runners/jobs", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CancelRunnerJob calls cancelRunnerJob: Cancel an active CI runner job and immediately destroy its
// ephemeral Firecracker microVM.
//
// Needs `compute:deploy`.
func (c *Client) CancelRunnerJob(ctx context.Context, job string, opts ...CallOption) (*CirunnerJob, error) {
	out := new(CirunnerJob)
	if err := c.call(ctx, callSpec{operation: "cancelRunnerJob", method: "POST", path: "/runners/jobs/" + url.PathEscape(job) + "/actions/cancel", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetRunnerSavings calls getRunnerSavings: Current UTC month CI runner usage, normalized 4-vCPU
// minutes, and estimated GitHub Actions cost saved.
//
// Needs `compute:read`.
func (c *Client) GetRunnerSavings(ctx context.Context, opts ...CallOption) (*CirunnerSavings, error) {
	out := new(CirunnerSavings)
	if err := c.call(ctx, callSpec{operation: "getRunnerSavings", method: "GET", path: "/runners/savings", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ReplaceFirewallPolicyParams are ReplaceFirewallPolicy's parameters: each left nil is not sent.
type ReplaceFirewallPolicyParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *ReplaceFirewallPolicyParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// ReplaceFirewallPolicy calls replaceFirewallPolicy: Replace firewall policy.
//
// Needs `compute:manage`.
func (c *Client) ReplaceFirewallPolicy(ctx context.Context, policy string, params *ReplaceFirewallPolicyParams, body FirewallPolicyWrite, opts ...CallOption) (*FirewallPolicy, error) {
	q, h := params.encode()
	out := new(FirewallPolicy)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "replaceFirewallPolicy", method: "PUT", path: "/firewall-policies/" + url.PathEscape(policy), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DeleteFirewallPolicy calls deleteFirewallPolicy: Delete firewall policy.
//
// Needs `compute:manage`.
func (c *Client) DeleteFirewallPolicy(ctx context.Context, policy string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "deleteFirewallPolicy", method: "DELETE", path: "/firewall-policies/" + url.PathEscape(policy), mutation: true, result: resultEmpty}, nil, opts)
}

// GetOperation calls getOperation: Get operation.
//
// Needs `compute:read`.
func (c *Client) GetOperation(ctx context.Context, operation OperationID, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "getOperation", method: "GET", path: "/operations/" + url.PathEscape(string(operation)), mutation: false, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// StreamLogsParams are StreamLogs's parameters: each left nil is not sent.
type StreamLogsParams struct {
	// Workload: A service's name or ID, or a job run's ID. A sandbox's output is read through its
	// commands. Required.
	Workload *string
	Since    *string
	// Q: Only lines containing this text, in any case.
	Q      *string
	Follow *bool
	// Cursor: Where the previous page ended (its next_cursor): the page holds what was logged after
	// it. A stream resumes the same way from Last-Event-ID. It takes precedence over since.
	Cursor *string
	// Limit: Lines a page holds at most (a record's lines stay together).
	Limit       *int64
	LastEventID *string
}

func (p *StreamLogsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Workload != nil {
		q.Add("workload", *p.Workload)
	}
	if p.Since != nil {
		q.Add("since", *p.Since)
	}
	if p.Q != nil {
		q.Add("q", *p.Q)
	}
	if p.Follow != nil {
		q.Add("follow", strconv.FormatBool(*p.Follow))
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	if p.LastEventID != nil {
		h["Last-Event-ID"] = *p.LastEventID
	}
	return q, h
}

// StreamLogs calls streamLogs: Workload logs (stdout/stderr). SSE when `follow=true`, otherwise a
// bounded page.
//
// Needs `compute:read`.
func (c *Client) StreamLogs(ctx context.Context, params *StreamLogsParams, opts ...CallOption) (*http.Response, error) {
	q, h := params.encode()
	return c.callRaw(ctx, callSpec{query: q, headers: h, operation: "streamLogs", method: "GET", path: "/logs", mutation: false, result: resultRaw}, opts)
}

// GetUsage calls getUsage: Get usage.
//
// Needs `compute:read`.
func (c *Client) GetUsage(ctx context.Context, opts ...CallOption) (*Usage, error) {
	out := new(Usage)
	if err := c.call(ctx, callSpec{operation: "getUsage", method: "GET", path: "/usage", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAlertsParams are ListAlerts's parameters: each left nil is not sent.
type ListAlertsParams struct {
	// State: Omitted: both.
	State  *string
	Cursor *string
	Limit  *int64
}

func (p *ListAlertsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.State != nil {
		q.Add("state", *p.State)
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListAlerts calls listAlerts: The environment's alerts, newest first, with its feed's head.
//
// An alert is opened when a budget passes 80% or 100% of the plan's, tracing pauses for the day,
// the disk passes 80% or 100% of the plan's, a service is held at the plan's capacity, a wake or a
// background run is refused at it, a custom domain needs attention, or a service runs packages with
// known vulnerabilities; it changes as its level or threshold moves (or a vulnerability alert's
// advisories do), and resolves with a reason. Take this snapshot, then follow GET /alert-events
// from its feed_cursor: nothing is missed.
//
// Needs `compute:read`.
func (c *Client) ListAlerts(ctx context.Context, params *ListAlertsParams, opts ...CallOption) (*AlertPage, error) {
	q, h := params.encode()
	out := new(AlertPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listAlerts", method: "GET", path: "/alerts", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetAlert calls getAlert: One alert, at its latest revision.
//
// Needs `compute:read`.
func (c *Client) GetAlert(ctx context.Context, alert string, opts ...CallOption) (*Alert, error) {
	out := new(Alert)
	if err := c.call(ctx, callSpec{operation: "getAlert", method: "GET", path: "/alerts/" + url.PathEscape(alert), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAlertEventsParams are ListAlertEvents's parameters: each left nil is not sent.
type ListAlertEventsParams struct {
	// After: A cursor this feed gave (next_cursor, or GET /alerts' feed_cursor).
	After *string
	Limit *int64
}

func (p *ListAlertEventsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.After != nil {
		q.Add("after", *p.After)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListAlertEvents calls listAlertEvents: The environment's alert events, oldest first, after a
// cursor.
//
// Each alert's every revision is an event (alert.opened, alert.changed, alert.resolved), in the
// order they were recorded; a feed.gap event says the day's events passed what the feed keeps: it
// records nothing more until its gap.resumes_at (the next UTC day), when a reader reads GET /alerts
// again. With no cursor, the feed starts at its head. Follow next_cursor: a cursor the feed no
// longer keeps answers 410 cursor_expired. Events are kept 30 days; each carries its alert's
// revision, for a reader to order by.
//
// Needs `compute:read`.
func (c *Client) ListAlertEvents(ctx context.Context, params *ListAlertEventsParams, opts ...CallOption) (*AlertEventPage, error) {
	q, h := params.encode()
	out := new(AlertEventPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listAlertEvents", method: "GET", path: "/alert-events", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAlertWebhooks calls listAlertWebhooks: The environment's alert webhooks, oldest first.
//
// A key with compute:read sees each URL's scheme and host; one with compute:manage, the whole URL.
//
// Needs `compute:read`.
func (c *Client) ListAlertWebhooks(ctx context.Context, opts ...CallOption) (*AlertWebhookList, error) {
	out := new(AlertWebhookList)
	if err := c.call(ctx, callSpec{operation: "listAlertWebhooks", method: "GET", path: "/alerts/webhooks", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// AddAlertWebhook calls addAlertWebhook: Add a webhook for the environment's alerts (up to 5, each
// URL once).
//
// It is made waiting for its verification and answered with its signing secret, shown this once (a
// retry of the request answers secret_already_issued). Verify it with POST
// /alerts/webhooks/{webhook}/verify: until its receiver echoes the challenge it receives nothing
// else. Events from its making are kept for it and delivered once it is active, within the day; one
// never verified is removed after a day. Every delivery is signed as Standard Webhooks sign
// (webhook-id, webhook-timestamp, webhook-signature), afresh at each attempt: verify the signature,
// and never allowlist the addresses deliveries come from, which every environment's share.
//
// Needs `compute:manage`.
func (c *Client) AddAlertWebhook(ctx context.Context, body AlertWebhookCreate, opts ...CallOption) (*AlertWebhook, error) {
	out := new(AlertWebhook)
	if err := c.call(ctx, callSpec{operation: "addAlertWebhook", method: "POST", path: "/alerts/webhooks", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateAlertWebhookParams are UpdateAlertWebhook's parameters: each left nil is not sent.
type UpdateAlertWebhookParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *UpdateAlertWebhookParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// UpdateAlertWebhook calls updateAlertWebhook: Change a webhook's URL or filter, or pause or resume
// it.
//
// A changed URL is verified again (POST .../verify) before it replaces the old one, which is served
// meanwhile; a webhook never verified takes it at once, and its own URL cancels a change waiting.
// Resuming sends what waits, from its oldest delivery still within the day. Send its revision as
// If-Match to change it only as you read it.
//
// Needs `compute:manage`.
func (c *Client) UpdateAlertWebhook(ctx context.Context, webhook string, params *UpdateAlertWebhookParams, body AlertWebhookUpdate, opts ...CallOption) (*AlertWebhook, error) {
	q, h := params.encode()
	out := new(AlertWebhook)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "updateAlertWebhook", method: "PATCH", path: "/alerts/webhooks/" + url.PathEscape(webhook), body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveAlertWebhook calls removeAlertWebhook: Remove a webhook, its secrets and what waits for it.
//
// Needs `compute:manage`.
func (c *Client) RemoveAlertWebhook(ctx context.Context, webhook string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "removeAlertWebhook", method: "DELETE", path: "/alerts/webhooks/" + url.PathEscape(webhook), mutation: true, result: resultEmpty}, nil, opts)
}

// VerifyAlertWebhook calls verifyAlertWebhook: Send the webhook a signed challenge; echoed, its URL
// (or its changed one) is verified and it is active.
//
// The receiver is sent {"type": "webhook.challenge", "challenge": "...", "webhook": "whk_..."},
// signed like every delivery, and answers 200, application/json, with {"challenge": "the same
// value"}. One not echoed answers 422 webhook_unverified, saying coarsely why, and records nothing.
// Challenges and tests take turns: one at a time and 6 a minute an environment (429 rate_limited
// past them). A webhook its owner paused stays paused once verified.
//
// Needs `compute:manage`.
func (c *Client) VerifyAlertWebhook(ctx context.Context, webhook string, opts ...CallOption) (*AlertWebhook, error) {
	out := new(AlertWebhook)
	if err := c.call(ctx, callSpec{operation: "verifyAlertWebhook", method: "POST", path: "/alerts/webhooks/" + url.PathEscape(webhook) + "/verify", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// RotateAlertWebhook calls rotateAlertWebhook: Stage a new signing secret, shown this once; both
// secrets sign each delivery until it is activated.
//
// Give the receiver the new secret, then activate it (POST .../activate-secret); seven days on it
// is activated on its own. A retry of the request answers secret_already_issued; rotating again
// replaces a secret staged.
//
// Needs `compute:manage`.
func (c *Client) RotateAlertWebhook(ctx context.Context, webhook string, opts ...CallOption) (*AlertWebhook, error) {
	out := new(AlertWebhook)
	if err := c.call(ctx, callSpec{operation: "rotateAlertWebhook", method: "POST", path: "/alerts/webhooks/" + url.PathEscape(webhook) + "/rotate", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ActivateAlertWebhookSecret calls activateAlertWebhookSecret: Make the staged secret the webhook's
// own; the old one signs nothing more.
//
// Needs `compute:manage`.
func (c *Client) ActivateAlertWebhookSecret(ctx context.Context, webhook string, opts ...CallOption) (*AlertWebhook, error) {
	out := new(AlertWebhook)
	if err := c.call(ctx, callSpec{operation: "activateAlertWebhookSecret", method: "POST", path: "/alerts/webhooks/" + url.PathEscape(webhook) + "/activate-secret", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// TestAlertWebhook calls testAlertWebhook: Send a verified webhook a signed test event
// (webhook.test), outside the feed.
//
// Sent to its verified URL, under the challenges' turns and budget. A retry of the request is
// answered the first's outcome, and sends nothing.
//
// Needs `compute:manage`.
func (c *Client) TestAlertWebhook(ctx context.Context, webhook string, opts ...CallOption) (*AlertWebhookTest, error) {
	out := new(AlertWebhookTest)
	if err := c.call(ctx, callSpec{operation: "testAlertWebhook", method: "POST", path: "/alerts/webhooks/" + url.PathEscape(webhook) + "/test", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetServiceSource calls getServiceSource: How this service is deployed from git (Impulse remote or
// connected GitHub repo), its deploy branch and root.
//
// Needs `compute:read`.
func (c *Client) GetServiceSource(ctx context.Context, service string, opts ...CallOption) (*SourceConfig, error) {
	out := new(SourceConfig)
	if err := c.call(ctx, callSpec{operation: "getServiceSource", method: "GET", path: "/services/" + url.PathEscape(service) + "/source", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// SetServiceSourceParams are SetServiceSource's parameters: each left nil is not sent.
type SetServiceSourceParams struct {
	// IfMatch: Resource revision; a mismatch returns 412.
	IfMatch *string
}

func (p *SetServiceSourceParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.IfMatch != nil {
		h["If-Match"] = *p.IfMatch
	}
	return q, h
}

// SetServiceSource calls setServiceSource: Choose the git source for this service (git_push remote
// or a connected GitHub repository).
//
// Needs `compute:manage`.
func (c *Client) SetServiceSource(ctx context.Context, service string, params *SetServiceSourceParams, body SourceConfigWrite, opts ...CallOption) (*SourceConfig, error) {
	q, h := params.encode()
	out := new(SourceConfig)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "setServiceSource", method: "PUT", path: "/services/" + url.PathEscape(service) + "/source", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// CreateGithubInstallLink calls createGithubInstallLink: Get a one-time link that installs the
// Impulse GitHub App and binds the installation to this environment.
//
// Needs `compute:manage`.
func (c *Client) CreateGithubInstallLink(ctx context.Context, opts ...CallOption) (*CreateGithubInstallLinkResponse, error) {
	out := new(CreateGithubInstallLinkResponse)
	if err := c.call(ctx, callSpec{operation: "createGithubInstallLink", method: "POST", path: "/github/install-link", mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListGithubInstallations calls listGithubInstallations: GitHub App installations bound to this
// environment.
//
// Needs `compute:read`.
func (c *Client) ListGithubInstallations(ctx context.Context, opts ...CallOption) (*ListGithubInstallationsResponse, error) {
	out := new(ListGithubInstallationsResponse)
	if err := c.call(ctx, callSpec{operation: "listGithubInstallations", method: "GET", path: "/github/installations", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// UnbindGithubInstallation calls unbindGithubInstallation: Unbind a GitHub App installation from
// this environment. Services connected through it deploy no more until a bound installation reads
// their repository again.
//
// `204`, and again for one not bound.
//
// Needs `compute:manage`.
func (c *Client) UnbindGithubInstallation(ctx context.Context, installation string, opts ...CallOption) error {
	return c.call(ctx, callSpec{operation: "unbindGithubInstallation", method: "DELETE", path: "/github/installations/" + url.PathEscape(installation), mutation: true, result: resultEmpty}, nil, opts)
}

// ListGithubRepositoriesParams are ListGithubRepositories's parameters: each left nil is not sent.
type ListGithubRepositoriesParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListGithubRepositoriesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListGithubRepositories calls listGithubRepositories: Repositories this environment's bindings
// grant (for the connect picker): those the installer who confirmed each binding reaches through
// it.
//
// Needs `compute:read`.
func (c *Client) ListGithubRepositories(ctx context.Context, params *ListGithubRepositoriesParams, opts ...CallOption) (*ListGithubRepositoriesResponse, error) {
	q, h := params.encode()
	out := new(ListGithubRepositoriesResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listGithubRepositories", method: "GET", path: "/github/repositories", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListPreviewDeploymentsParams are ListPreviewDeployments's parameters: each left nil is not sent.
type ListPreviewDeploymentsParams struct {
	Cursor *string
	Limit  *int64
}

func (p *ListPreviewDeploymentsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListPreviewDeployments calls listPreviewDeployments: Preview deployments for open pull requests
// on the connected GitHub repository.
//
// The service's previews of its repository's open pull requests, by number: each judged, or with a
// preview made. Turned on with the source's previews.
//
// Needs `compute:read`.
func (c *Client) ListPreviewDeployments(ctx context.Context, service string, params *ListPreviewDeploymentsParams, opts ...CallOption) (*PreviewPage, error) {
	q, h := params.encode()
	out := new(PreviewPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listPreviewDeployments", method: "GET", path: "/services/" + url.PathEscape(service) + "/previews", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// DestroyPreviewDeployment calls destroyPreviewDeployment: Destroy a preview before its pull
// request closes.
//
// Removes the preview until the pull request's next push, which makes it again. 404 when the pull
// request has no preview made.
//
// Needs `compute:deploy`.
func (c *Client) DestroyPreviewDeployment(ctx context.Context, service string, pullRequest int64, opts ...CallOption) (*Operation, error) {
	out := new(Operation)
	if err := c.call(ctx, callSpec{operation: "destroyPreviewDeployment", method: "DELETE", path: "/services/" + url.PathEscape(service) + "/previews/" + strconv.FormatInt(pullRequest, 10), mutation: true, result: resultOperation}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListServiceVulnerabilitiesParams are ListServiceVulnerabilities's parameters: each left nil is
// not sent.
type ListServiceVulnerabilitiesParams struct {
	// Deployment: One of the service's deployments (omitted: the one it runs).
	Deployment *string
	Cursor     *string
	Limit      *int64
}

func (p *ListServiceVulnerabilitiesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Deployment != nil {
		q.Add("deployment", *p.Deployment)
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListServiceVulnerabilities calls listServiceVulnerabilities: The known vulnerabilities in the
// packages a service's deployment runs, newest first.
//
// Each build lists the packages of the image it made (its SBOM): the operating system's (Debian,
// Alpine), the npm packages installed or locked (package-lock, pnpm, yarn and Deno lockfiles), and
// the Go modules of Go executables. Each package is matched against published advisories (OSV,
// which carries GitHub's, Go's, Debian's and Alpine's) when the build ends and again whenever a new
// or changed advisory names it; each match is one item. With no deployment named, the deployment
// the service runs is read. An empty list is as good as its sbom.state (a partial SBOM's notes say
// what was not read; unavailable: nothing was) and its advisories_updated_at. A cursor pages within
// the deployment its first page read. A service whose vulnerabilities alert raises the
// vulnerability alert (GET /alerts).
//
// Needs `compute:read`.
func (c *Client) ListServiceVulnerabilities(ctx context.Context, service string, params *ListServiceVulnerabilitiesParams, opts ...CallOption) (*VulnerabilityPage, error) {
	q, h := params.encode()
	out := new(VulnerabilityPage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listServiceVulnerabilities", method: "GET", path: "/services/" + url.PathEscape(service) + "/vulnerabilities", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchTracesParams are SearchTraces's parameters: each left nil is not sent.
type SearchTracesParams struct {
	// Workload: A service's name or ID, or a job run's ID: traces whose root span it made.
	Workload *string
	// Since: Traces first seen at or after it.
	Since *string
	// MinDurationMs: Traces lasting at least this long, from their first span's start to their last
	// span's end (two hours at most: no trace lasts longer).
	MinDurationMs *int64
	// Status: error: traces with a span whose status is an error; ok: the others.
	Status *string
	Cursor *string
	Limit  *int64
}

func (p *SearchTracesParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Workload != nil {
		q.Add("workload", *p.Workload)
	}
	if p.Since != nil {
		q.Add("since", *p.Since)
	}
	if p.MinDurationMs != nil {
		q.Add("min_duration_ms", strconv.FormatInt(*p.MinDurationMs, 10))
	}
	if p.Status != nil {
		q.Add("status", *p.Status)
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// SearchTraces calls searchTraces: Search the environment's traces of the last seven days, newest
// first.
//
// Traces' summaries, newest first by when Impulse first took one of their spans. Workloads send
// OpenTelemetry spans (OTLP over HTTP) to their host, as the variables Impulse sets at their start
// tell them; traces are kept seven days. A filter that matches few traces may answer a page shorter
// than `limit`, even an empty one, with a `next_cursor` to go on from where it stopped: the list
// ends at a page whose `next_cursor` is null.
//
// Needs `compute:read`.
func (c *Client) SearchTraces(ctx context.Context, params *SearchTracesParams, opts ...CallOption) (*SearchTracesResponse, error) {
	q, h := params.encode()
	out := new(SearchTracesResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "searchTraces", method: "GET", path: "/traces", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTraceParams are GetTrace's parameters: each left nil is not sent.
type GetTraceParams struct {
	// Format: otlp: the spans as OTLP JSON.
	Format *string
}

func (p *GetTraceParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Format != nil {
		q.Add("format", *p.Format)
	}
	return q, h
}

// GetTrace calls getTrace: One trace with its spans.
//
// The trace's summary and its spans, by start: at most 2,000 spans and 8 MiB of span data, past
// 131,072 attribute values (each element of an array or a list counted) the rest of the spans
// without their attributes, events and links; `truncated` when spans were left out or cut as they
// were kept or as they are read here. With `format=otlp`, the spans as OpenTelemetry's JSON (a
// `TracesData`, every resource and scope as it was kept), for tools that read it; the header
// `Impulse-Trace-Truncated` then says whether spans were left out. Only this environment's spans
// are read: another environment's spans of the same trace ID are never among them.
//
// Needs `compute:read`.
func (c *Client) GetTrace(ctx context.Context, traceID string, params *GetTraceParams, opts ...CallOption) (*json.RawMessage, error) {
	q, h := params.encode()
	out := new(json.RawMessage)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "getTrace", method: "GET", path: "/traces/" + url.PathEscape(traceID), mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// GetTracing calls getTracing: Whether the environment keeps its workloads' traces, at what sample
// ratio, where it exports them, and today's use.
//
// Needs `compute:read`.
func (c *Client) GetTracing(ctx context.Context, opts ...CallOption) (*Tracing, error) {
	out := new(Tracing)
	if err := c.call(ctx, callSpec{operation: "getTracing", method: "GET", path: "/observability/tracing", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// SetTracing calls setTracing: Turn tracing on or off, set its sample ratio, or export its traces
// to a collector of the customer's own.
//
// Each member left out is as it is. Off stops keeping running workloads' spans at once. On, or a
// new ratio, reaches each workload as it next starts (a restart or a deployment):
// `state.awaiting_restart` counts the running instances that started while tracing was off. An
// export sends every span kept from then on to the collector, as it is kept (redacted, within the
// day's units), within a minute or so, at least once (a batch may be sent again after the export is
// set again mid-request, or the server restarts). Set, it is sent a test export of no spans with
// its headers, and refused (`invalid_params` at `export.endpoint`: `unreachable`, or `refused` with
// the collector's status; `too_large` at `export.headers`) unless the collector takes it; an
// environment's exports are tested at most 6 times in a clock minute, and a test while another is
// under way may be refused (`rate_limited`). A 413 halves a batch, and later batches are no larger
// until the export is set again. Set again (after a stop, or to change it), it sends again from
// where it stopped, up to an hour back; null removes it. A suspended environment can turn tracing
// off and remove its export, neither turn tracing on nor set an export.
//
// Needs `compute:manage`.
func (c *Client) SetTracing(ctx context.Context, body TracingChange, opts ...CallOption) (*Tracing, error) {
	out := new(Tracing)
	if err := c.call(ctx, callSpec{operation: "setTracing", method: "PUT", path: "/observability/tracing", body: body, mutation: true, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAuditEventsParams are ListAuditEvents's parameters: each left nil is not sent.
type ListAuditEventsParams struct {
	Since *string
	// Actor: A key's ID, or one of platform, support, system and sandbox_token.
	Actor  *string
	Cursor *string
	Limit  *int64
}

func (p *ListAuditEventsParams) encode() (url.Values, map[string]string) {
	q, h := url.Values{}, map[string]string{}
	if p == nil {
		return q, h
	}
	if p.Since != nil {
		q.Add("since", *p.Since)
	}
	if p.Actor != nil {
		q.Add("actor", *p.Actor)
	}
	if p.Cursor != nil {
		q.Add("cursor", *p.Cursor)
	}
	if p.Limit != nil {
		q.Add("limit", strconv.FormatInt(*p.Limit, 10))
	}
	return q, h
}

// ListAuditEvents calls listAuditEvents: Every mutation in this environment, by key, actor, request
// ID and outcome (newest first).
//
// Needs `compute:read`.
func (c *Client) ListAuditEvents(ctx context.Context, params *ListAuditEventsParams, opts ...CallOption) (*ListAuditEventsResponse, error) {
	q, h := params.encode()
	out := new(ListAuditEventsResponse)
	if err := c.call(ctx, callSpec{query: q, headers: h, operation: "listAuditEvents", method: "GET", path: "/audit-events", mutation: false, result: resultJSON}, out, opts); err != nil {
		return nil, err
	}
	return out, nil
}
