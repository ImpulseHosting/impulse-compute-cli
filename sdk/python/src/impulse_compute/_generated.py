# Code generated from the Compute API's OpenAPI document. DO NOT EDIT.
"""The Compute API's types and operations, as the SDK's helpers use them."""

from __future__ import annotations

from typing import TYPE_CHECKING, Any, Dict, List, Literal, Mapping, Optional, Union, cast

from typing_extensions import NotRequired, TypedDict

if TYPE_CHECKING:
    import httpx

    from ._core import Body
    from ._transport_async import AsyncTransport
    from ._transport_sync import SyncTransport

__all__ = [
    "Environment",
    "TypedId",
    "Limits",
    "Duration",
    "EnvironmentRestrictionsItem",
    "EnvironmentKey",
    "CreateUploadRequest",
    "Sha256",
    "Upload",
    "ServicePage",
    "Service",
    "Runtime",
    "ServiceHealthCheck",
    "Scaling",
    "Rollout",
    "WorkloadBinding",
    "FunctionInfo",
    "ServiceCreate",
    "Name",
    "ServiceCreateHealthCheck",
    "BindingRef",
    "ServiceUpdate",
    "ServiceUpdateHealthCheck",
    "Operation",
    "OperationId",
    "DeploymentPage",
    "Deployment",
    "DeploymentId",
    "DeploymentGit",
    "DeploymentCreate",
    "Source",
    "SourceUpload",
    "SourceGit",
    "SourceGitGit",
    "SourceImage",
    "BuildId",
    "JobPage",
    "Job",
    "JobRuntime",
    "JobVersion",
    "JobVersionId",
    "JobCreate",
    "JobUpdate",
    "JobVersionPage",
    "JobVersionCreate",
    "JobRunPage",
    "JobRun",
    "JobRunId",
    "JobRunStart",
    "SchedulePage",
    "Schedule",
    "ScheduleId",
    "ScheduleOverlap",
    "ScheduleSkip",
    "ScheduleCreate",
    "Cron",
    "ScheduleUpdate",
    "FunctionSchedulePage",
    "FunctionSchedule",
    "FunctionName",
    "FunctionScheduleOverlap",
    "FunctionScheduleBody",
    "FunctionScheduleCreate",
    "FunctionScheduleUpdate",
    "FunctionRunPage",
    "FunctionRun",
    "FunctionRunId",
    "SandboxPage",
    "Sandbox",
    "SandboxDesktop",
    "SandboxSsh",
    "SandboxGrant",
    "SandboxActAs",
    "SandboxCreate",
    "SandboxBindingRef",
    "SandboxCreateActAs",
    "SandboxExtend",
    "SandboxFork",
    "ListSandboxCheckpointsResponse",
    "SandboxCheckpoint",
    "SandboxCheckpointCreate",
    "SandboxActAsReplace",
    "ExecCreate",
    "TerminalSize",
    "ExecSession",
    "ExecId",
    "ExecInput",
    "ExecInputResult",
    "ExecSignal",
    "ListFilesResponse",
    "FileEntry",
    "MakeDirectoryRequest",
    "MakeDirectoryResult",
    "RenameFileRequest",
    "ListPortsResponse",
    "ExposedPort",
    "ExposePortRequest",
    "RotatePortTokenRequest",
    "ListTemplatesResponse",
    "Template",
    "TemplateBuild",
    "CreateTemplateRequest",
    "ListEnvVarsResponse",
    "EnvVar",
    "EnvVarCloak",
    "SetEnvVarRequest",
    "SetEnvVarRequestCloak",
    "ListBindingsResponse",
    "Binding",
    "DomainPage",
    "Domain",
    "Alert",
    "DomainServiceVariant1",
    "DomainReasonVariant1",
    "DomainRecordsItem",
    "DomainCertificate",
    "DomainRenewal",
    "DomainRenewalReasonVariant1",
    "DomainCreate",
    "DomainUpdate",
    "ListFirewallPoliciesResponse",
    "FirewallPolicy",
    "FirewallPolicyWrite",
    "ListSSHKeysResponse",
    "SSHKey",
    "SSHKeyCreate",
    "ListServiceGrantsResponse",
    "ServiceGrant",
    "ServiceGrantWho",
    "ServiceGrantAction",
    "ServiceGrantOn",
    "ServiceGrantWhere",
    "ServiceGrantCreate",
    "ServiceGrantEvaluateRequest",
    "ServiceGrantEvaluateResponse",
    "ServiceGrantMatch",
    "ServiceGrantMatchWhere",
    "ServiceGrantUpdate",
    "ServiceGrantUpdateWho",
    "ServiceGrantUpdateOn",
    "ServiceGrantUpdateWhere",
    "ListRegionsResponse",
    "Region",
    "ListVolumesResponse",
    "Volume",
    "VolumeAttachedToVariant1",
    "VolumeCreate",
    "VolumeUpdate",
    "VolumeAttach",
    "ListVolumeSnapshotsResponse",
    "VolumeSnapshot",
    "VolumeSnapshotCreate",
    "ListRunnerPoolsResponse",
    "CIRunnerPool",
    "CIRunnerPoolCreate",
    "CIRunnerPoolUpdate",
    "ListRunnerJobsResponse",
    "CIRunnerJob",
    "CIRunnerSavings",
    "CIRunnerSavingsProfilesItem",
    "Usage",
    "UsageUsed",
    "UsageDisk",
    "TraceDay",
    "TraceDayDroppedValue",
    "UsageBudgetsItem",
    "UsageEgress",
    "AlertPage",
    "AlertEventPage",
    "AlertEvent",
    "AlertEventEnvironment",
    "AlertWebhookList",
    "AlertWebhook",
    "AlertWebhookSecretRotation",
    "AlertWebhookCreate",
    "AlertWebhookUpdate",
    "AlertWebhookTest",
    "SourceConfig",
    "SourceConfigWrite",
    "SourceConfigWriteGitPush",
    "SourceConfigWriteGithub",
    "CreateGithubInstallLinkResponse",
    "ListGithubInstallationsResponse",
    "ListGithubInstallationsResponseItemsItem",
    "ListGithubRepositoriesResponse",
    "ListGithubRepositoriesResponseItemsItem",
    "PreviewPage",
    "Preview",
    "VulnerabilityPage",
    "PackageList",
    "Vulnerability",
    "VulnerabilityAdvisory",
    "VulnerabilityPackage",
    "SearchTracesResponse",
    "TraceSummary",
    "Trace",
    "Span",
    "SpanAttributes",
    "SpanEventsItem",
    "SpanLinksItem",
    "OtlpTracesData",
    "Tracing",
    "TraceExport",
    "TraceExportHeader",
    "TraceExportState",
    "TraceExportStateLastFailure",
    "TraceExportStateDeliveredToday",
    "TraceExportStateDroppedToday",
    "TracingState",
    "TracingChange",
    "TraceExportChange",
    "ListAuditEventsResponse",
    "AuditEvent",
    "Problem",
    "ProblemLimit",
    "ProblemInvalidParamsItem",
    "Api",
    "AsyncApi",
]


class Environment(TypedDict):
    id: TypedId
    name: str
    region: str
    state: Literal["provisioning", "active", "suspended", "terminating"]
    plan: str
    limits: Limits
    #: Current egress addresses (for allowlisting at third parties).
    egress_ips: NotRequired[List[str]]
    #: Restrictions an operator has applied (for example after an abuse report), with the notice text and
    #: expiry. Shown honestly; empty when none.
    restrictions: NotRequired[List[EnvironmentRestrictionsItem]]
    #: The key this request came with, so its holder sees what it may do and until when. Null for a call that
    #: came with no key of its own.
    key: NotRequired[Optional[EnvironmentKey]]

TypedId = str

class Limits(TypedDict):
    concurrent_vcpu: NotRequired[float]
    concurrent_memory_mb: NotRequired[int]
    services: NotRequired[int]
    concurrent_sandboxes: NotRequired[int]
    sandbox_hours_month: NotRequired[float]
    build_minutes_month: NotRequired[float]
    max_sandbox_ttl: NotRequired[Duration]
    #: The disk the environment may keep, in GiB: its memory snapshots and its images, as used.disk_gb counts
    #: them. At or past it, new services, deployments, jobs, job versions, templates and sandboxes are refused
    #: (429 quota_exceeded naming disk_gb) until disk is freed or the limit is raised; what exists keeps
    #: working (services serve, sleep and wake, sandboxes pause and resume, rollbacks, restarts and runs go
    #: on, and anything may be deleted).
    disk_gb: NotRequired[float]
    idle_suspend_minimum: NotRequired[Duration]
    #: Sandboxes the environment may create in any minute.
    sandbox_creates_per_minute: NotRequired[int]
    #: The largest single file upload or download to or from a sandbox.
    max_file_transfer_mb: NotRequired[int]
    #: Sandboxes the environment may have at once, awake or asleep.
    sandboxes: NotRequired[int]
    #: Custom sandbox templates the environment may keep.
    templates: NotRequired[int]
    #: Custom domains the environment may keep.
    custom_domains: NotRequired[int]
    #: Schedules the environment's jobs may have, across them.
    schedules: NotRequired[int]
    #: A repository's stored size on the Impulse git remote.
    git_repo_mb: NotRequired[int]
    #: The largest single push to the Impulse git remote.
    git_push_mb: NotRequired[int]
    #: Pushes to the Impulse git remote the environment may make in any hour.
    git_pushes_per_hour: NotRequired[int]
    #: Trace units the environment may keep in a UTC day: a span of up to 2 KiB as stored is one.
    trace_units_day: NotRequired[int]
    #: Pull requests' previews the environment may keep open at once; they count toward no services.
    previews: NotRequired[int]
    #: The environment's egress allowance: what its workloads may send in a calendar month (UTC), in GB (a
    #: billion bytes), before their outbound traffic is slowed. An egress pack raises it.
    egress_gb_month: NotRequired[float]
    #: Past the egress allowance, the rate the workloads' outbound traffic is slowed to, in megabits a second,
    #: shared between them (each keeps at least 0.1), until the allowance is raised or the month ends.
    egress_slowed_mbps: NotRequired[float]
    #: Maximum concurrent ephemeral Firecracker CI runner microVMs active at once across all runner pools in
    #: the environment. Jobs arriving while all slots are busy remain queued up to 15 minutes and
    #: auto-dispatch as slots free up.
    ci_runner_concurrency: NotRequired[int]
    #: Monthly hard cap of normalized 4-vCPU CI runner minutes (UTC calendar month). An alert fires at 80%
    #: usage and new runner launches are blocked at 100% with $0 overage charges until a CI Runner Pack is
    #: added or the month resets.
    ci_runner_minutes_month: NotRequired[int]
    #: Largest single ephemeral CI runner VM vCPU profile allowed (2, 4, 8, or 16 vCPU). Base plans include
    #: 2/4/8 vCPU; CI Runner Packs unlock up to 16 vCPU.
    ci_runner_max_vcpu: NotRequired[int]
    #: Whether services may stay always on (idle_suspend null).
    always_on_allowed: NotRequired[bool]

Duration = str

class EnvironmentRestrictionsItem(TypedDict):
    type: Literal["egress_restrict", "route_takedown", "deploy_freeze", "sandbox_purge", "workload_suspend"]
    target: NotRequired[Optional[str]]
    notice: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    since: str
    #: An RFC 3339 time.
    expires_at: NotRequired[Optional[str]]

class EnvironmentKey(TypedDict):
    """The key this request came with, so its holder sees what it may do and until when. Null for a call that
    came with no key of its own.
    """
    #: The key's ID: the actor its audit events name.
    id: str
    name: str
    permissions: List[Literal["compute:read", "compute:deploy", "compute:manage", "compute:sandbox"]]
    #: An RFC 3339 time.
    expires_at: Optional[str]

class CreateUploadRequest(TypedDict):
    size_bytes: int
    sha256: Sha256
    #: A source archive, or an executable for the binary builder. Informational: the builder reads the bytes.
    content_type: NotRequired[Literal["application/gzip", "application/x-tar", "application/zip", "application/octet-stream"]]

Sha256 = str

class Upload(TypedDict):
    id: TypedId
    #: Presigned PUT for exactly size_bytes bytes (its length is signed). One deployment can take the upload;
    #: its bytes must hash as sha256.
    put_url: str
    #: Headers the PUT must send: Content-Length.
    put_headers: NotRequired[Dict[str, str]]
    size_bytes: NotRequired[int]
    sha256: NotRequired[Sha256]
    state: NotRequired[Literal["pending", "consumed"]]
    #: An RFC 3339 time.
    expires_at: str

class ServicePage(TypedDict):
    items: List[Service]
    next_cursor: Optional[str]

class Service(TypedDict):
    id: TypedId
    name: str
    kind: Literal["http", "worker", "function"]
    state: Literal["pending", "building", "starting", "running", "suspended", "stopping", "stopped", "failed"]
    #: Null for workers. At this URL, a cookie the service's answer sets is its own hostname's alone (any
    #: Domain attribute is dropped), and a Clear-Site-Data header is dropped.
    url: NotRequired[Optional[str]]
    current_deployment: NotRequired[Optional[str]]
    runtime: NotRequired[Runtime]
    #: HTTP services only.
    health_check: NotRequired[ServiceHealthCheck]
    scaling: NotRequired[Scaling]
    rollout: NotRequired[Rollout]
    running_instances: NotRequired[int]
    idle_suspend: NotRequired[Optional[str]]
    bindings: NotRequired[List[WorkloadBinding]]
    binding_rotation: NotRequired[Literal["roll", "notify"]]
    #: The hostnames of the active custom domains serving it (a domain's state is at /domains?service=).
    custom_domains: NotRequired[List[str]]
    firewall_policy: NotRequired[str]
    #: A function service's functions, as its active deployment serves them (empty before its first deployment
    #: is active); absent for other kinds.
    functions: NotRequired[List[FunctionInfo]]
    #: A function service's: what its functions do that its settings may not make plain (a function whose
    #: verify_jwt is on, with no Impulse Auth binding to verify its callers by, refuses every caller); absent
    #: for other kinds.
    warnings: NotRequired[List[str]]
    #: A pull request's preview alone: the name of the service it previews. A preview follows its service, and
    #: the platform alone changes it: a change, a deployment, an activation, a restart, a schedule, a custom
    #: domain or a variable scoped to its name is refused (409 preview_managed); DELETE
    #: /services/{service}/previews/{pull_request} removes it.
    preview_of: NotRequired[str]
    #: A pull request's preview alone: its pull request's number.
    pull_request: NotRequired[int]
    revision: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: NotRequired[str]

class Runtime(TypedDict):
    #: 0.25, 0.5, 0.75 or a whole number of vCPUs up to 32. A fraction runs as one vCPU limited to that share
    #: of a CPU's time.
    vcpu: NotRequired[float]
    memory_mb: NotRequired[int]
    command: NotRequired[List[str]]
    #: Defaults to $PORT (8080).
    port: NotRequired[int]

class ServiceHealthCheck(TypedDict):
    """HTTP services only."""
    #: Absent: a TCP connect to the port.
    path: NotRequired[str]
    timeout_seconds: NotRequired[int]

class Scaling(TypedDict):
    """Concurrency autoscaling. min_instances 0 = scale to zero. Workers scale manually (min = max)."""
    #: Default: `1`
    min_instances: NotRequired[int]
    #: Default: `1`
    max_instances: NotRequired[int]
    #: In-flight requests per instance before scaling out. Default: `50`
    target_concurrency: NotRequired[int]
    scale_in_cooldown: NotRequired[Duration]

class Rollout(TypedDict):
    #: Default: `all_at_once`
    strategy: NotRequired[Literal["all_at_once", "canary"]]
    #: Traffic percentages for a canary, e.g. [10, 50, 100].
    steps: NotRequired[List[int]]
    step_interval: NotRequired[Duration]
    #: Roll back if the canary's error rate (5xx responses and failed requests at the gateway) exceeds this,
    #: through its steps and its rollback window.
    max_error_rate: NotRequired[float]

class WorkloadBinding(TypedDict):
    """A binding the workload uses. A binding deleted since is not listed. Its generation names the credential
    the binding has now; generation_in_use, the oldest one an instance of the workload still running, or
    asleep to resume, booted with (a stopped one, or one asleep that its next wake boots cold, takes the
    binding as it is then). A generation pushed again with the same values (renumbered) brings nothing new: an
    instance booted with the earlier number is not stale.
    """
    binding: str
    access: Literal["read_write"]
    #: The bound service's credential generation the binding has now.
    generation: str
    #: The oldest generation the workload's instances booted with; null when none runs.
    generation_in_use: Optional[str]
    #: An instance of the workload booted with the binding's values older than they are now.
    stale: bool
    #: The prefix of its bucket the workload's keys reach (a per-workload storage binding's opt-in alone).
    prefix: NotRequired[str]
    #: Marked for its pull requests' previews too (a service's opt-in alone; absent: unmarked).
    previews: NotRequired[bool]
    #: The binding's variables the workload does not take from it: the workload's own variable of the name
    #: replaces them (a deployed service's as its current deployment has its variables, which its instances'
    #: next boots take; any other workload's as its variables are now), or an earlier binding that gives it
    #: does.
    shadowed: List[str]

class FunctionInfo(TypedDict):
    #: Served at /functions/v1/<name> and /<name>.
    name: str
    #: A caller must present a token the service verifies; false: anyone may call it (supabase/config.toml's
    #: verify_jwt).
    verify_jwt: bool

class ServiceCreate(TypedDict):
    name: Name
    #: `http` serves $PORT; `worker` has no inbound port (consumers, pipelines); neither has a wall-clock
    #: limit. `function` serves each function of a Supabase-shaped functions tree (supabase/functions/<name>/
    #: or functions/<name>/) at /functions/v1/<name> and /<name> on its hostname, built by the functions
    #: builder from an upload: it takes no command, port or health_check (the platform runs its runtime and
    #: checks that each function starts), at least 512 MB of memory, and the runtime's own limits (a request
    #: idle for 150 s, a worker running for 400 s). A function whose verify_jwt is on (the default;
    #: supabase/config.toml can turn it off) answers 401 to a caller whose token is not verified, before the
    #: service is woken. Default: `http`
    kind: NotRequired[Literal["http", "worker", "function"]]
    runtime: NotRequired[Runtime]
    scaling: NotRequired[Scaling]
    rollout: NotRequired[Rollout]
    #: Suspend after this idle duration (e.g. "5m") when min_instances is 0; null = always-on (plan
    #: permitting).
    idle_suspend: NotRequired[Optional[str]]
    health_check: NotRequired[ServiceCreateHealthCheck]
    #: The environment's bindings (GET /bindings) the service uses, in order. Each one's variables join the
    #: service's environment: a binding's variable replaces the environment-wide variable of the same name,
    #: and the service's own variable replaces the binding's. Two bindings that give the same variable are
    #: refused. Each binding counts against what one workload takes at a binding's most (32 variables, 32
    #: KiB). A binding's egress grants (the addresses and ports its service is reached at) join an allowlist
    #: firewall policy's pairs, so under an allowlist each binding also counts at a binding's most grants (16)
    #: against the names and address:port pairs one workload's policy takes (256); an open policy reaches them
    #: already, and none reaches nothing. A change of the service's policy also counts its deployments that
    #: still run, or are on their way, with the bindings each uses. A function service also gets its auth
    #: binding's SUPABASE_ANON_KEY and SUPABASE_SERVICE_ROLE_KEY as SUPABASE_PUBLISHABLE_KEY and
    #: SUPABASE_SECRET_KEY, and each as SUPABASE_PUBLISHABLE_KEYS and SUPABASE_SECRET_KEYS ({"default":"KEY"},
    #: the single-key variable's key), and its first database binding's URL as SUPABASE_DB_URL, each where no
    #: variable of the name is set otherwise (its own, the environment's, a binding's), and while its
    #: environment stays within what one workload takes.
    bindings: NotRequired[List[BindingRef]]
    #: How a binding's new credential (or its deletion) reaches the service. roll: a deployment of its own, a
    #: copy of its current one (its image, variables and settings as deployed, without canary steps), its
    #: instances booting with the new credential, once any deployment on its way has settled and a new one's
    #: rollback window has passed; the instances still running the old one then go (drained first). A service
    #: asleep is not woken: its next wake boots it cold with the new one. notify: nothing restarts, and the
    #: service's bindings say which one it runs older values of until its next deployment. Default: `roll`
    binding_rotation: NotRequired[Literal["roll", "notify"]]
    #: Default: `open`
    firewall_policy: NotRequired[str]

Name = str

class ServiceCreateHealthCheck(TypedDict):
    path: NotRequired[str]
    #: Default: `5`
    timeout_seconds: NotRequired[int]

class BindingRef(TypedDict):
    """One of the environment's bindings a workload uses, by its name. The workload gets the binding's variables,
    the credential its service's control plane pushed in, and boots with their values as they are when it
    boots. A binding deleted later gives nothing, and one pushed again under its name is not used until it is
    named again.
    """
    binding: str
    #: read_write: the binding's credential as it is. read_only is reserved, and refused. Default:
    #: `read_write`
    access: NotRequired[Literal["read_only", "read_write"]]
    #: Postgres: limit to these schemas. Reserved, and refused.
    schemas: NotRequired[List[str]]
    #: Not available (refused): name one prefix with prefix.
    prefixes: NotRequired[List[str]]
    #: A per-workload storage binding alone (refused for any other): the prefix of its bucket the workload's
    #: keys reach, path segments of letters, digits, '.', '_' and '-', each followed by '/', no segment '.' or
    #: '..'. The workload gets it as S3_PREFIX. Empty or absent: the whole bucket. A change of it is a change
    #: of the workload's configuration, which deploys as any other. A workload uses one per-workload storage
    #: binding at most. Should a later push make the binding other than per-workload, a workload whose opt-in
    #: names a prefix gets nothing from it (its credential would reach past the prefix) until the opt-in
    #: changes.
    prefix: NotRequired[str]
    #: A service's alone: its pull requests' previews get the binding too. Unmarked, a preview has none of it.
    #: Default: `false`
    previews: NotRequired[bool]

class ServiceUpdate(TypedDict):
    runtime: NotRequired[Runtime]
    scaling: NotRequired[Scaling]
    rollout: NotRequired[Rollout]
    idle_suspend: NotRequired[Optional[str]]
    health_check: NotRequired[ServiceUpdateHealthCheck]
    #: The bindings the service uses, all of them, in order (an empty list: none), taken as a service's create
    #: takes them. A change redeploys the service: its instances boot with the bindings' values as they are
    #: then.
    bindings: NotRequired[List[BindingRef]]
    #: Changes how the next rotation reaches it; nothing redeploys.
    binding_rotation: NotRequired[Literal["roll", "notify"]]
    firewall_policy: NotRequired[str]

class ServiceUpdateHealthCheck(TypedDict):
    path: NotRequired[str]
    timeout_seconds: NotRequired[int]

class Operation(TypedDict):
    id: OperationId
    kind: str
    state: Literal["queued", "running", "blocked", "succeeded", "failed"]
    terminal: bool
    reason_code: NotRequired[Optional[str]]
    resource_id: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    accepted_at: str
    #: An RFC 3339 time.
    updated_at: str
    #: An RFC 3339 time.
    completed_at: NotRequired[Optional[str]]

OperationId = str

class DeploymentPage(TypedDict):
    items: List[Deployment]
    next_cursor: Optional[str]

class Deployment(TypedDict):
    id: DeploymentId
    service: str
    state: Literal["queued", "building", "starting", "healthy", "canary", "active", "superseded", "rolled_back", "failed"]
    #: binding_rotation is a binding's new credential (or its deletion) rolling the service. platform is the
    #: platform's update of the service's guest kernel: a copy of its active deployment (the same code,
    #: variables and settings), rolled out as any deployment is (its health checks, its canary, its rollback
    #: window), with nothing for the customer to do.
    trigger: NotRequired[Literal["api", "cli", "git_push", "github", "rollback", "schedule", "binding_rotation", "platform"]]
    #: The share of the service's requests a canary takes, in percent; null unless the deployment is a canary.
    canary_weight: NotRequired[Optional[int]]
    git: NotRequired[Optional[DeploymentGit]]
    build: NotRequired[Optional[str]]
    #: For an image source, the digest its reference resolved to: what the deployment runs.
    image_digest: NotRequired[Optional[str]]
    #: A deployment of a git commit that never built may also say why its tree was not made:
    #: `commit_not_found`, `root_not_found` (the service's root is not a directory in the commit), `too_large`
    #: (past the plan's upload size), `source_refused` (the repository's grant ended), `source_changed` (the
    #: service's source changed first), `rate_limited` (the plan's pushes in an hour are spent: a deployment
    #: from git counts as one), `source_timed_out` or `source_failed`. A pull request's preview's deployment
    #: that is `starting` may say `waiting_for_capacity`: the plan's awake capacity has no room for it
    #: (previews yield to production, and together take at most half of it), so it waits for room instead of
    #: failing, and starts once there is some. The code clears when it starts. One larger by itself than the
    #: previews' half fails at once instead (`quota_exceeded`). A platform update's deployment (trigger
    #: `platform`) put off on its way fails with `platform_update_put_off`: the service keeps running as it
    #: was, and the update is made again later.
    reason_code: NotRequired[Optional[str]]
    #: The message the deployment was created with (for a deployment from git without one, the commit's
    #: subject).
    message: NotRequired[Optional[str]]
    #: Why the deployment failed or was rolled back, or why a preview's deployment waits for the plan's
    #: capacity, in words (reason_code is the code).
    reason: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    activated_at: NotRequired[Optional[str]]
    #: A function service's deployment's functions, once its build has run (empty before); absent for other
    #: kinds.
    functions: NotRequired[List[FunctionInfo]]

DeploymentId = str

class DeploymentGit(TypedDict):
    commit_sha: NotRequired[str]
    #: The branch it came from (refs/heads/…); empty for a commit deployed by its ID.
    ref: NotRequired[str]
    #: The commit's subject; empty until its tree is made.
    message: NotRequired[str]
    #: The commit's author; empty until its tree is made.
    author: NotRequired[str]
    #: owner/name for GitHub sources; null for the Impulse remote.
    repository: NotRequired[Optional[str]]

class DeploymentCreate(TypedDict):
    source: Source
    #: Target deployment slot (defaults to production; use staging to smoke-test before promoting). Default:
    #: `production`
    slot: NotRequired[Literal["production", "staging"]]
    message: NotRequired[str]
    #: How the request says it was made, recorded as the deployment's trigger. The client's word, never used
    #: to authorize anything. Default: `api`
    trigger: NotRequired[Literal["api", "cli"]]

#: Exactly one of upload, git or image.
Source = Union["SourceUpload", "SourceGit", "SourceImage"]

class SourceUpload(TypedDict):
    upload: TypedId
    #: `auto` picks the source's Dockerfile, else package.json (the Node template), else deno.json(c) or a
    #: Deno entrypoint (the Deno template); an executable upload is `binary`, which runs a static Linux amd64
    #: executable as nobody. `functions` builds a function service's functions tree, bundling each function
    #: with its imports (nothing is fetched while it runs): a function service builds with it alone (auto
    #: means it there), and no other service takes it. Default: `auto`
    builder: NotRequired[Literal["auto", "node", "deno", "dockerfile", "binary", "functions"]]
    #: Default: `Dockerfile`
    dockerfile_path: NotRequired[str]
    #: Default: `.`
    root: NotRequired[str]

class SourceGit(TypedDict):
    #: Deploy a commit of the service's git source, without a push. On the Impulse git remote: its deploy
    #: branch (its head, the last commit pushed to it that went live) or a full commit ID in that branch's
    #: history (one it does not hold fails the deployment with `commit_not_found`). From a connected GitHub
    #: repository: a branch (its head), or a full commit ID that the service's branch or the repository's
    #: default branch reaches (a commit only a fork holds is refused). The ref is resolved to one commit when
    #: the deployment is made (`git.commit_sha`); its tree at the service's root is then made in an isolated
    #: git machine and built as an upload is. The service's source gives the root and the builder.
    git: SourceGitGit

class SourceGitGit(TypedDict):
    """Deploy a commit of the service's git source, without a push. On the Impulse git remote: its deploy branch
    (its head, the last commit pushed to it that went live) or a full commit ID in that branch's history (one
    it does not hold fails the deployment with `commit_not_found`). From a connected GitHub repository: a
    branch (its head), or a full commit ID that the service's branch or the repository's default branch
    reaches (a commit only a fork holds is refused). The ref is resolved to one commit when the deployment is
    made (`git.commit_sha`); its tree at the service's root is then made in an isolated git machine and built
    as an upload is. The service's source gives the root and the builder.
    """
    #: A branch name or full commit SHA; resolved to one exact SHA at request time.
    ref: str

class SourceImage(TypedDict):
    #: An OCI image reference: `name:tag` or `name@sha256:…` (a name without a registry is on Docker Hub). A
    #: tag is resolved to its digest when the deployment builds, and the deployment runs that digest
    #: (`image_digest`); the image runs as its config says (entrypoint, user, environment). Images for
    #: linux/amd64.
    image: str
    #: The name of one of the service's secrets holding the credentials to pull the image, as
    #: `username:password` (for example a registry user and an access token that can only pull). Like every
    #: variable in its scope, the service sees it too. Without it the image is pulled anonymously.
    registry_secret: NotRequired[str]

BuildId = str

class JobPage(TypedDict):
    items: List[Job]
    next_cursor: Optional[str]

class Job(TypedDict):
    id: TypedId
    name: str
    #: deleted only in the answer to a retry of its create
    state: Literal["active", "deleting", "deleted"]
    runtime: JobRuntime
    max_runtime: NotRequired[Optional[str]]
    max_attempts: int
    firewall_policy: str
    bindings: NotRequired[List[WorkloadBinding]]
    #: The version its runs start from; null until one is built.
    current_version: Optional[str]
    #: The version requested last, built or not.
    latest_version: NotRequired[Optional[JobVersion]]
    #: Send it as If-Match to change the job only as you read it.
    revision: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: NotRequired[str]

class JobRuntime(TypedDict):
    vcpu: NotRequired[float]
    memory_mb: NotRequired[int]
    command: NotRequired[List[str]]

class JobVersion(TypedDict):
    id: JobVersionId
    job: str
    state: Literal["building", "ready", "failed"]
    #: Whether the job's runs start from it.
    current: bool
    message: NotRequired[Optional[str]]
    reason_code: NotRequired[Optional[str]]
    reason: NotRequired[Optional[str]]
    #: Its build's operation.
    operation: NotRequired[Optional[str]]
    build: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: NotRequired[str]

JobVersionId = str

class JobCreate(TypedDict):
    """A job and its first version, built from source: an upload or an image. An image's registry_secret names
    one of the job's secrets (its own or the environment's).
    """
    name: Name
    source: Source
    #: The first version's note.
    message: NotRequired[str]
    runtime: NotRequired[JobRuntime]
    #: How long an attempt of a run may take before it is stopped (timed_out). Optional, customer-set, at most
    #: 720h; there is no plan wall-clock limit.
    max_runtime: NotRequired[Optional[Duration]]
    #: How many times a run is made when its workload exits non-zero. Default: `1`
    max_attempts: NotRequired[int]
    #: The environment's bindings (GET /bindings) the job's runs use, in order, taken as a service's are
    #: (their egress grants joining an allowlist's pairs, and counted against it, alike); a run's own
    #: variables replace them too. A run takes the job's bindings as they are when it starts, and each of its
    #: attempts boots with their values as they are then.
    bindings: NotRequired[List[BindingRef]]
    #: Default: `open`
    firewall_policy: NotRequired[str]

class JobUpdate(TypedDict):
    runtime: NotRequired[JobRuntime]
    max_runtime: NotRequired[Optional[Duration]]
    max_attempts: NotRequired[int]
    #: The bindings the job's runs use, all of them, in order (an empty list, none). Runs under way keep
    #: theirs.
    bindings: NotRequired[List[BindingRef]]
    firewall_policy: NotRequired[str]

class JobVersionPage(TypedDict):
    items: List[JobVersion]
    next_cursor: Optional[str]

class JobVersionCreate(TypedDict):
    """A version built from source: an upload or an image. An image's registry_secret names one of the job's
    secrets (its own or the environment's).
    """
    source: Source
    message: NotRequired[str]

class JobRunPage(TypedDict):
    items: List[JobRun]
    next_cursor: Optional[str]

class JobRun(TypedDict):
    id: JobRunId
    job: str
    #: The job's current version when the run started. Every attempt runs it.
    version: JobVersionId
    #: `starting`: its attempt is on its way, or the run waits to make its next. `running`: its workload runs.
    #: `timed_out`: an attempt ran past the job's max_runtime.
    state: Literal["starting", "running", "succeeded", "failed", "timed_out", "cancelled"]
    trigger: Literal["api", "schedule"]
    #: The schedule whose tick started it (kept after the schedule is deleted).
    schedule: NotRequired[Optional[str]]
    args: List[str]
    #: The run's own variables.
    env: Dict[str, str]
    #: The attempt under way, or the last made: 1 to the job's max_attempts.
    attempt: int
    #: Attempts the platform lost (a host lost, a VM gone) and made again without using one.
    attempts_lost: int
    #: The last exit an attempt of the run had: 128 plus the signal's number for one a signal ended.
    exit_code: NotRequired[Optional[int]]
    #: Why the run ended as it did, or why its last attempt did.
    reason_code: NotRequired[Optional[str]]
    reason: NotRequired[Optional[str]]
    operation: OperationId
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    started_at: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    finished_at: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    updated_at: str

JobRunId = str

class JobRunStart(TypedDict):
    #: Arguments in the image's command's place (its entrypoint kept), or after the job's `command` when it
    #: has one. Each is one argument, never joined into a shell line. With the job's command, at most 256
    #: arguments and 128 KiB as JSON encodes them.
    args: NotRequired[List[str]]
    #: Variables of the run's own, over the environment's and the job's of the same name. They are plain:
    #: shown on the run. Secrets belong in the environment's or the job's variables.
    env: NotRequired[Dict[str, str]]

class SchedulePage(TypedDict):
    items: List[Schedule]
    next_cursor: Optional[str]

class Schedule(TypedDict):
    id: ScheduleId
    job: str
    #: deleted only in the answer to a retry of its create or a change
    state: Literal["active", "deleted"]
    #: Its cron, its fields as written joined by single spaces.
    cron: str
    overlap: ScheduleOverlap
    #: Whether it ticks. One whose cron ticks no more is disabled.
    enabled: bool
    #: Its next tick; null while it is disabled. An RFC 3339 time.
    next_run_at: Optional[str]
    #: The last tick it handled (when it was due), whether it started a run or not. Ticks missed while the
    #: service was unavailable count as one: the last of them. An RFC 3339 time.
    last_tick_at: Optional[str]
    #: The run its last tick that started one made.
    last_run: Optional[str]
    #: The last tick that started no run, and why.
    last_skip: Optional[ScheduleSkip]
    #: Send it as If-Match to change the schedule only as you read it.
    revision: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str

ScheduleId = str

#: What a tick does while a run the schedule started has not ended: `forbid` skips the tick, `allow` starts
#: another run beside it, `replace` cancels it (its reason `replaced`) and starts its own. Default: `forbid`
ScheduleOverlap = Literal["forbid", "allow", "replace"]

class ScheduleSkip(TypedDict):
    #: The tick: when it was due (after an outage, the last of the ticks it stands for). An RFC 3339 time.
    tick_at: str
    #: `overlap` (a run it started had not ended, overlap `forbid`), `missed` (its tick came more than an hour
    #: before it could start a run), `environment_suspended`, `environment_terminated`, `environment_purged`
    #: or `cron_unreadable`; a job's schedule's also `no_version`, `quota_exceeded`, `env_too_large`,
    #: `job_deleted` or `out_of_policy`; a function's schedule's also `service_deleted` or
    #: `function_not_found` (its service's active deployment serves no function of that name).
    reason_code: str
    reason: Optional[str]

class ScheduleCreate(TypedDict):
    cron: Cron
    overlap: NotRequired[ScheduleOverlap]
    #: Default: `true`
    enabled: NotRequired[bool]

#: Five fields separated by spaces, in UTC: the minute (0-59), the hour (0-23), the day of the month (1-31),
#: the month (1-12, or JAN to DEC) and the day of the week (0-6 from Sunday, or SUN to SAT). Each field is a
#: comma-separated list of `*`, a value, or a range `a-b`, any of them with a step (`*/15`, `0-30/10`; `5/10`
#: runs from 5 to the field's end). The days are read as cron reads them: a day field that starts with `*`
#: restricts no day, and when neither day field starts with `*`, a day that matches either is a day it ticks
#: (`0 0 */2 * 1` is the odd days that are Mondays; `0 0 13 * 5` is the 13th and every Friday). Nothing else
#: is taken: no seconds, no `@` names, no time zone, no `?`, `L`, `W` or `#`. A cron that ticks at no time in
#: the next five years is refused.
Cron = str

class ScheduleUpdate(TypedDict):
    cron: NotRequired[Cron]
    overlap: NotRequired[ScheduleOverlap]
    enabled: NotRequired[bool]

class FunctionSchedulePage(TypedDict):
    items: List[FunctionSchedule]
    next_cursor: Optional[str]

class FunctionSchedule(TypedDict):
    id: ScheduleId
    service: str
    function: FunctionName
    #: deleted only in the answer to a retry of its create or a change
    state: Literal["active", "deleted"]
    #: Its cron, its fields as written joined by single spaces.
    cron: str
    overlap: FunctionScheduleOverlap
    #: Whether it ticks. One whose cron ticks no more is disabled.
    enabled: bool
    body: FunctionScheduleBody
    #: Its next tick; null while it is disabled. An RFC 3339 time.
    next_run_at: Optional[str]
    #: The last tick it handled (when it was due), whether it made a run or not. Ticks missed while the
    #: service was unavailable count as one: the last of them. An RFC 3339 time.
    last_tick_at: Optional[str]
    #: The function run its last tick that made one made.
    last_run: Optional[str]
    #: The last tick that made no run, and why.
    last_skip: Optional[ScheduleSkip]
    #: Send it as If-Match to change the schedule only as you read it.
    revision: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str

#: A function of the service, by its name (`main` and `functions` are never one).
FunctionName = str

#: What a tick does while a run the schedule made has not ended: `forbid` skips the tick, `allow` makes
#: another run beside it, `replace` stops waiting for it (its state `replaced`: one not yet called is never
#: called, one whose call is open runs on) and makes its own. Default: `forbid`
FunctionScheduleOverlap = Literal["forbid", "allow", "replace"]

#: The body each call sends: any JSON value, at most 8 KiB, sent as given with `Content-Type:
#: application/json` (shown here as the same value, without its whitespace). None (`null`) sends `{}`.
FunctionScheduleBody = Any

class FunctionScheduleCreate(TypedDict):
    function: FunctionName
    cron: Cron
    overlap: NotRequired[FunctionScheduleOverlap]
    #: Default: `true`
    enabled: NotRequired[bool]
    body: NotRequired[FunctionScheduleBody]

class FunctionScheduleUpdate(TypedDict):
    function: NotRequired[FunctionName]
    cron: NotRequired[Cron]
    overlap: NotRequired[FunctionScheduleOverlap]
    enabled: NotRequired[bool]
    body: NotRequired[FunctionScheduleBody]

class FunctionRunPage(TypedDict):
    items: List[FunctionRun]
    next_cursor: Optional[str]

class FunctionRun(TypedDict):
    id: FunctionRunId
    schedule: ScheduleId
    service: str
    function: FunctionName
    #: `pending` (made by its tick), `calling` (its call made, or being made), then `succeeded` (a 2xx
    #: answer), `failed`, `lost` (never called again: the platform lost track of its call, or did not make it
    #: within an hour of its tick) or `replaced` (a later tick of its schedule stopped waiting for it). A run
    #: is called at most once.
    state: Literal["pending", "calling", "succeeded", "failed", "lost", "replaced"]
    #: The tick it stands for. An RFC 3339 time.
    tick_at: str
    #: The deployment whose instance it called; null when no call was made.
    deployment: Optional[str]
    #: The answer's HTTP status; null when none came. Its body is not kept.
    status: Optional[int]
    #: The time from its call's start to its answer's end, or to its failure.
    duration_ms: Optional[int]
    #: Why it failed, or was lost or replaced: `error_status` (the function answered other than 2xx),
    #: `timeout`, `no_answer`, `answer_cut`, `bad_answer` (headers past 64 KiB, or no final status),
    #: `connect_failed`, `no_instance`, `capacity` (the plan's awake capacity was taken),
    #: `function_not_found`, `service_deleted`, `unavailable`, `late`, `interrupted` or `replaced`.
    reason_code: Optional[str]
    reason: Optional[str]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    started_at: Optional[str]
    #: An RFC 3339 time.
    finished_at: Optional[str]

FunctionRunId = str

class SandboxPage(TypedDict):
    items: List[Sandbox]
    next_cursor: Optional[str]

class Sandbox(TypedDict):
    id: TypedId
    #: Its ID when it was created without a name.
    name: str
    template: str
    state: Literal["starting", "running", "suspended", "destroying", "destroyed", "failed"]
    #: The user its commands and files act as unless a request names another.
    user: NotRequired[str]
    vcpu: NotRequired[float]
    memory_mb: NotRequired[int]
    #: How long it may go without activity (a command running, or a call acting on it) before it is suspended;
    #: null: never.
    idle_suspend: NotRequired[Optional[str]]
    firewall_policy: NotRequired[str]
    labels: NotRequired[Dict[str, str]]
    persistent: NotRequired[bool]
    #: An RFC 3339 time.
    expires_at: Optional[str]
    parent_sandbox_id: NotRequired[Optional[str]]
    forked_from_checkpoint_id: NotRequired[Optional[str]]
    #: Present on desktop-browser sandboxes; private token-gated noVNC desktop endpoint (port 6080).
    #: access_token and signed_url are returned once on creation (rotate port 6080 token to mint a fresh
    #: session).
    desktop: NotRequired[Optional[SandboxDesktop]]
    #: Regional SSH & SFTP gateway connection metadata for this sandbox.
    ssh: NotRequired[Optional[SandboxSsh]]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    last_active_at: NotRequired[str]
    #: Its grant as its VM booted with it (empty for a sandbox made without one).
    bindings: NotRequired[List[SandboxGrant]]
    #: What it acts as (null for a sandbox made without act_as). Never the token.
    act_as: NotRequired[Optional[SandboxActAs]]

class SandboxDesktop(TypedDict):
    """Present on desktop-browser sandboxes; private token-gated noVNC desktop endpoint (port 6080). access_token
    and signed_url are returned once on creation (rotate port 6080 token to mint a fresh session).
    """
    port: NotRequired[int]
    public: NotRequired[bool]
    url: NotRequired[str]
    novnc_url: NotRequired[str]
    access_token: NotRequired[str]
    signed_url: NotRequired[str]

class SandboxSsh(TypedDict):
    """Regional SSH & SFTP gateway connection metadata for this sandbox."""
    host: NotRequired[str]
    port: NotRequired[int]
    user: NotRequired[str]
    command: NotRequired[str]
    sftp_command: NotRequired[str]

class SandboxGrant(TypedDict):
    binding: str
    prefix: str
    access: Literal["read_only", "read_write"]
    #: The bound service's credential generation the sandbox's VM booted with.
    generation: str

class SandboxActAs(TypedDict):
    """What it acts as (null for a sandbox made without act_as). Never the token."""
    #: The auth binding it acts through, by its name when the sandbox was made.
    auth_binding: str
    #: The user it acts as.
    user_id: str
    #: When the token it is served ends (null once dropped). An RFC 3339 time.
    expires_at: Optional[str]

class SandboxCreate(TypedDict):
    name: NotRequired[Name]
    #: Built-in base | node | deno | impulse-shell | desktop-browser (2 vCPU / 2048 MiB, Xfce + Chromium +
    #: Playwright + private noVNC :6080), or a custom template name. Default: `base`
    template: NotRequired[str]
    #: Duration such as 30m (10s..2160h), or "persistent" for no automatic TTL expiration.
    ttl: NotRequired[str]
    #: When true, disables automatic TTL expiration; the sandbox still sleeps on idle_suspend. Default:
    #: `false`
    persistent: NotRequired[bool]
    #: Default: `10m`
    idle_suspend: NotRequired[Optional[str]]
    vcpu: NotRequired[float]
    memory_mb: NotRequired[int]
    env: NotRequired[Dict[str, str]]
    #: Names of environment secrets to inject.
    secrets: NotRequired[List[str]]
    #: A scoped sandbox's grant: one per-workload storage binding of the environment, the prefix of its bucket
    #: the sandbox's keys reach, and their access. A grant needs a key with compute:manage as well as
    #: compute:sandbox (403 permission_denied otherwise), as a service's or a job's bindings do. The sandbox's
    #: VM holds no standing key: its host serves it short-lived keys of that scope alone (an hour each,
    #: replaced well before they end) at the AWS SDKs' container-credentials address, and the SDKs refresh
    #: them themselves. Its firewall policy lets it reach the binding's Objects server by name at 443 (an
    #: allowlist gains the server's name and its subdomains); under an allowlist, a binding whose Objects
    #: server is not on 443 by name is refused. Once the binding is deleted, the sandbox holds no keys and an
    #: allowlist no longer reaches the server. A binding of another kind, more than one grant, and a firewall
    #: policy that lets nothing out are refused. The binding counts at its most against what the sandbox
    #: takes, as a service's bindings do: variables with no room left for it are refused (422), as is an
    #: allowlist with no room left for its grants and the server's names (409 quota_exceeded). Should the
    #: Objects server not answer for the sandbox's first key, the create answers 503 and nothing is started (a
    #: retry, even with the same Idempotency-Key, makes another); should it refuse, or no key be had for the
    #: binding, 409 capability_unavailable, again nothing started (a retry is answered the same).
    bindings: NotRequired[List[SandboxBindingRef]]
    #: Act as one of an Impulse Auth service's users: the access token the service issued that user (yours to
    #: hand in; the platform never mints or refreshes one) and the environment's auth binding of the service.
    #: The service checks the token before the sandbox is made: it must be the user's own (a token issued to
    #: an application acting for the user is refused), end at least a minute from now and within the hour, and
    #: end no later than the sandbox does (give the sandbox a ttl that reaches it). A token refused answers
    #: 422 act_as_refused with the reason; the service not answering, 503 (retry). The sandbox's host serves
    #: the token at the address in IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in
    #: IMPULSE_ACT_AS_AUTHORIZATION, until it ends: a GET answers access_token, expires_at and user_id. The
    #: token is never in the sandbox's variables, files or view. Replace it before it ends with
    #: replaceSandboxActAs; stop serving it with dropSandboxActAs. The token is the user's whole credential:
    #: anything running in the sandbox can read it and use it with the Auth service as the user, which
    #: includes changing the user's password unless the project requires reauthentication for a password
    #: change, so require it in projects that use act_as. The sandbox's firewall policy does not open the Auth
    #: service: allow it if the sandbox calls the service. Dropping the token or the sandbox's end stops it
    #: being served; a copy a process made stays valid until the token's own end.
    act_as: NotRequired[Optional[SandboxCreateActAs]]
    #: A firewall policy of the environment, or a built-in: open, none or allowlist. A sandbox keeps the
    #: policy it is made with for its life, and follows each replace of it. It defaults to allowlist, the
    #: empty allowlist, which is never replaced: a sandbox made without a policy resolves and reaches nothing,
    #: ever. To reach the network, make the sandbox with a policy that allows what it needs. Default:
    #: `allowlist`
    firewall_policy: NotRequired[str]
    labels: NotRequired[Dict[str, str]]

class SandboxBindingRef(TypedDict):
    """A scoped sandbox's grant of one of the environment's per-workload storage bindings, by its name."""
    binding: str
    #: The prefix of the binding's bucket the sandbox's keys reach: path segments of letters, digits, '.', '_'
    #: and '-', each followed by '/', no segment '.' or '..'. The sandbox gets it as S3_PREFIX.
    prefix: str
    #: read_only: its keys read and list the objects under the prefix, and write nothing; read_write: they
    #: also write and delete there. Default: `read_only`
    access: NotRequired[Literal["read_only", "read_write"]]
    #: Not available (refused).
    schemas: NotRequired[List[str]]
    #: Not available (refused): name one prefix with prefix.
    prefixes: NotRequired[List[str]]

class SandboxCreateActAs(TypedDict):
    """Act as one of an Impulse Auth service's users: the access token the service issued that user (yours to
    hand in; the platform never mints or refreshes one) and the environment's auth binding of the service. The
    service checks the token before the sandbox is made: it must be the user's own (a token issued to an
    application acting for the user is refused), end at least a minute from now and within the hour, and end
    no later than the sandbox does (give the sandbox a ttl that reaches it). A token refused answers 422
    act_as_refused with the reason; the service not answering, 503 (retry). The sandbox's host serves the
    token at the address in IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in
    IMPULSE_ACT_AS_AUTHORIZATION, until it ends: a GET answers access_token, expires_at and user_id. The token
    is never in the sandbox's variables, files or view. Replace it before it ends with replaceSandboxActAs;
    stop serving it with dropSandboxActAs. The token is the user's whole credential: anything running in the
    sandbox can read it and use it with the Auth service as the user, which includes changing the user's
    password unless the project requires reauthentication for a password change, so require it in projects
    that use act_as. The sandbox's firewall policy does not open the Auth service: allow it if the sandbox
    calls the service. Dropping the token or the sandbox's end stops it being served; a copy a process made
    stays valid until the token's own end.
    """
    #: The name of an Impulse Auth binding of the environment.
    auth_binding: str
    user_access_token: str

class SandboxExtend(TypedDict):
    ttl: Duration

class SandboxFork(TypedDict):
    name: NotRequired[Name]
    #: Existing checkpoint ID (chk_...) or name on the source sandbox; omitted captures a live snapshot
    #: automatically.
    checkpoint: NotRequired[str]
    #: Duration such as 1h, or "persistent".
    ttl: NotRequired[str]
    persistent: NotRequired[bool]
    idle_suspend: NotRequired[Optional[str]]
    vcpu: NotRequired[float]
    memory_mb: NotRequired[int]
    firewall_policy: NotRequired[str]
    labels: NotRequired[Dict[str, str]]
    env: NotRequired[Dict[str, str]]
    secrets: NotRequired[List[str]]

class ListSandboxCheckpointsResponse(TypedDict):
    items: List[SandboxCheckpoint]

class SandboxCheckpoint(TypedDict):
    id: TypedId
    sandbox_id: TypedId
    name: str
    description: NotRequired[str]
    host_id: TypedId
    vmm: str
    mem_bytes: NotRequired[int]
    mem_allocated_bytes: NotRequired[int]
    disk_bytes: NotRequired[int]
    size_bytes: int
    #: An RFC 3339 time.
    created_at: str

class SandboxCheckpointCreate(TypedDict):
    name: NotRequired[str]
    description: NotRequired[str]

class SandboxActAsReplace(TypedDict):
    #: The auth binding the sandbox acts through.
    auth_binding: str
    #: A fresh access token for the same user.
    user_access_token: str

class ExecCreate(TypedDict):
    #: The program and its arguments (looked up on PATH), at most 128 KiB together.
    command: List[str]
    #: The working directory: absolute, or relative to the user's home (the default).
    cwd: NotRequired[str]
    env: NotRequired[Dict[str, str]]
    #: A user of the sandbox's image, by name or ID; the sandbox's default user if absent.
    user: NotRequired[str]
    #: Keep stdin open for writeExecInput and attachExec. Default: `false`
    stdin: NotRequired[bool]
    #: Run on a terminal: one output stream, tty, and input typed at it. Default: `false`
    tty: NotRequired[bool]
    tty_size: NotRequired[TerminalSize]
    #: Return once the command ends, with its output (a timeout_seconds of at most 3600). Default: `false`
    wait: NotRequired[bool]
    #: Default: `300`
    timeout_seconds: NotRequired[int]

class TerminalSize(TypedDict):
    #: Default: `24`
    rows: int
    #: Default: `80`
    cols: int

class ExecSession(TypedDict):
    id: ExecId
    #: `failed`: the sandbox refused the command, or never received it. `lost`: the sandbox no longer holds a
    #: command whose end was not seen.
    state: Literal["starting", "running", "exited", "timed_out", "killed", "failed", "lost"]
    exit_code: NotRequired[Optional[int]]
    #: The signal that ended it (KILL for a timeout).
    signal: NotRequired[Optional[str]]
    user: NotRequired[str]
    tty: NotRequired[bool]
    stdin: NotRequired[bool]
    #: Output, for a start that waited only: up to 1 MiB, as UTF-8 (invalid bytes replaced), each secret value
    #: the sandbox was given shown as `[redacted]`, as `startExec` says. Read binary output from the stream.
    stdout: NotRequired[Optional[str]]
    stderr: NotRequired[Optional[str]]
    #: More output than was returned, or some missed.
    truncated: NotRequired[bool]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    started_at: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    finished_at: NotRequired[Optional[str]]

ExecId = str

class ExecInput(TypedDict):
    #: 1 byte to 512 KiB, base64-encoded.
    data: NotRequired[str]
    #: Close standard input once data is written. Default: `false`
    close: NotRequired[bool]

class ExecInputResult(TypedDict):
    #: How much of data the command took (for a retry, its first attempt's).
    accepted: int
    #: How much of standard input the command has taken in all.
    written: int
    closed: bool

class ExecSignal(TypedDict):
    signal: Literal["TERM", "KILL", "INT", "HUP", "QUIT", "USR1", "USR2"]

class ListFilesResponse(TypedDict):
    #: The directory's absolute path.
    path: str
    entries: List[FileEntry]
    unlisted: int
    partial: bool

class FileEntry(TypedDict):
    name: str
    #: Its absolute path.
    path: str
    type: Literal["file", "dir", "symlink", "other"]
    size_bytes: int
    #: Permission bits, with setuid, setgid and sticky (0644 is 420).
    mode: int
    uid: int
    gid: int
    #: The owner's name, or its numeric ID when it has none.
    owner: str
    group: str
    #: An RFC 3339 time.
    modified_at: str
    symlink_target: Optional[str]

class MakeDirectoryRequest(TypedDict):
    #: Absolute, or relative to the user's home.
    path: str
    #: The user it acts as (the sandbox's default user when absent).
    user: NotRequired[str]
    #: Default: `true`
    parents: NotRequired[bool]

class MakeDirectoryResult(TypedDict):
    created: bool

RenameFileRequest = TypedDict(
    "RenameFileRequest",
    {
        "from": "str",
        "to": "str",
        "user": "NotRequired[str]",
        #: Default: `true`
        "overwrite": "NotRequired[bool]",
    },
)

class ListPortsResponse(TypedDict):
    items: List[ExposedPort]

class ExposedPort(TypedDict):
    port: int
    url: str
    public: bool
    #: An RFC 3339 time.
    created_at: str
    #: When a private port's token expires, if it was given an expiry; the gateways refuse it from then on and
    #: cut what it let in. Gateways go by their own clocks, kept in step to within a second or so. An RFC 3339
    #: time.
    token_expires_at: NotRequired[str]
    #: A private port's access token, in the answer that minted it and never again. Send it in the
    #: Impulse-Preview-Token request header.
    access_token: NotRequired[str]

class ExposePortRequest(TypedDict):
    port: int
    #: Default: `false`
    public: NotRequired[bool]
    #: When the token this request mints expires, from now: 10s up to the sandbox's remaining life. Not for a
    #: public port, nor for a port already private, whose token is kept (rotate it instead).
    token_ttl: NotRequired[Duration]

class RotatePortTokenRequest(TypedDict):
    #: When the new token expires, from now. 10s up to the sandbox's remaining life.
    token_ttl: NotRequired[Duration]

class ListTemplatesResponse(TypedDict):
    items: List[Template]
    next_cursor: Optional[str]

class Template(TypedDict):
    #: A custom template's ID: the resource_id of its build operations.
    id: NotRequired[TypedId]
    name: str
    kind: Literal["builtin", "custom"]
    #: `ready` once a build gave it an image (a rebuild on its way keeps it ready); `building` while it has
    #: none and a build is on its way; `failed` when it has none and its last build failed.
    state: Literal["building", "ready", "failed"]
    description: NotRequired[str]
    #: The user a sandbox's commands and files act as by default.
    user: str
    #: An RFC 3339 time.
    created_at: NotRequired[str]
    #: An RFC 3339 time.
    updated_at: NotRequired[str]
    #: A custom template's latest build.
    build: NotRequired[TemplateBuild]

class TemplateBuild(TypedDict):
    """A custom template's latest build."""
    id: TypedId
    state: Literal["queued", "building", "stopping", "collected", "exported", "succeeded", "failed"]
    reason_code: NotRequired[Optional[str]]
    message: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    finished_at: NotRequired[Optional[str]]

class CreateTemplateRequest(TypedDict):
    name: Name
    #: An upload built with its Dockerfile (builder `dockerfile`, the default here), or an image, whose
    #: `registry_secret` names one of the environment's secrets. A git source is refused.
    source: Source
    #: The user a sandbox's commands and files act as by default, by name or ID (an image's USER is not read).
    #: Default: `root`
    user: NotRequired[str]
    description: NotRequired[str]

class ListEnvVarsResponse(TypedDict):
    items: List[EnvVar]

class EnvVar(TypedDict):
    name: str
    scope: str
    secret: bool
    #: Null for secrets — values are write-only.
    value: NotRequired[Optional[str]]
    #: A cloaked secret's hosts and headers, and the placeholder its workloads hold.
    cloak: NotRequired[Optional[EnvVarCloak]]
    #: Whether pull requests' previews get it: a plain variable always, a secret only when marked for
    #: previews, and the @previews scope's always (over their service's and the environment's of the same
    #: name).
    previews: NotRequired[bool]
    #: An RFC 3339 time.
    updated_at: NotRequired[str]

class EnvVarCloak(TypedDict):
    """A cloaked secret's hosts and headers, and the placeholder its workloads hold."""
    hosts: List[str]
    headers: List[str]
    placeholder: str

class SetEnvVarRequest(TypedDict):
    #: At most 32 KiB as UTF-8, without NUL.
    value: str
    #: Default: `false`
    secret: NotRequired[bool]
    #: Cloaked secret (requires secret=true). The workload sees only a placeholder; the host egress proxy puts
    #: the real value into the request headers named here, and only on TLS requests to these hosts, verified
    #: for their names. The workload then trusts an Impulse certificate authority for these hosts alone. A
    #: response is read for the value (its headers, trailers and body; as sent, as JSON writes it,
    #: percent-encoded, and in base64), which is put back to the placeholder; its body comes uncompressed,
    #: whole (a range request is answered whole) and without the digests a host makes of it, and one the proxy
    #: cannot read is refused (502). A host that echoes the value in another form would show it to the
    #: workload, so name only hosts that do not, and cloak a random key, never a password a person chose. The
    #: value is 8 to 8192 bytes of header text, with no space or tab at either end, and does not end within an
    #: escape (%, % and a hex digit, a backslash, or a \u escape cut short). An environment's cloaked secrets
    #: are at most 32, naming at most 32 hosts (4 KiB of names), and 48 KiB together, each counted with its
    #: hosts and headers. Omitted, a secret keeps the cloak it has (its new value held to the same rules);
    #: null sets it without one.
    cloak: NotRequired[Optional[SetEnvVarRequestCloak]]
    #: Default: `next_deploy`
    apply: NotRequired[Literal["next_deploy", "restart"]]
    #: A secret alone: pull requests' previews get it too (off until marked). Omitted, a secret keeps its
    #: mark. A plain variable reaches previews always.
    previews: NotRequired[bool]

class SetEnvVarRequestCloak(TypedDict):
    """Cloaked secret (requires secret=true). The workload sees only a placeholder; the host egress proxy puts
    the real value into the request headers named here, and only on TLS requests to these hosts, verified for
    their names. The workload then trusts an Impulse certificate authority for these hosts alone. A response
    is read for the value (its headers, trailers and body; as sent, as JSON writes it, percent-encoded, and in
    base64), which is put back to the placeholder; its body comes uncompressed, whole (a range request is
    answered whole) and without the digests a host makes of it, and one the proxy cannot read is refused
    (502). A host that echoes the value in another form would show it to the workload, so name only hosts that
    do not, and cloak a random key, never a password a person chose. The value is 8 to 8192 bytes of header
    text, with no space or tab at either end, and does not end within an escape (%, % and a hex digit, a
    backslash, or a \\u escape cut short). An environment's cloaked secrets are at most 32, naming at most 32
    hosts (4 KiB of names), and 48 KiB together, each counted with its hosts and headers. Omitted, a secret
    keeps the cloak it has (its new value held to the same rules); null sets it without one.
    """
    #: Exact host names, never an address, a wildcard or a public suffix.
    hosts: List[str]
    #: The request headers the value goes in. Default Authorization.
    headers: NotRequired[List[str]]

class ListBindingsResponse(TypedDict):
    items: List[Binding]

class Binding(TypedDict):
    name: str
    service_type: str
    env_names: List[str]
    #: The variables that are not secrets; every other one is a secret, never shown.
    plain_names: List[str]
    #: static: the variables are the credential. proxied: a database the workload reaches through its host's
    #: proxy at 169.254.42.42:5432, which signs in to the server for it; the workload's variables
    #: (DATABASE_URL and the PG* ones) name the proxy and hold no password, which never reaches the workload.
    #: Keep the URL as given: the leg to the proxy stays inside the host (sslmode=disable). A client that asks
    #: for TLS without verifying it (sslmode=require) gets it; one that verifies the proxy's certificate
    #: (verify-ca, verify-full) does not connect, and neither does one that insists on making the sign-in
    #: itself (channel_binding=require). per_workload: object storage the workload holds no standing key for.
    #: Its host serves it short-lived keys of its own, limited to the bucket (or to the prefix its opt-in
    #: names), at the address the AWS SDKs ask for container credentials
    #: (AWS_CONTAINER_CREDENTIALS_RELATIVE_URI, with AWS_CONTAINER_AUTHORIZATION_TOKEN), and its AWS SDK
    #: fetches and refreshes them by itself: an S3 client built with no keys of its own works as it is.
    #: AWS_ENDPOINT_URL_S3 names the server. A workload that sets AWS_ACCESS_KEY_ID itself uses that key
    #: instead. With a prefix, a listing must name it, HeadBucket is refused, and a missing object may answer
    #: 403 rather than 404; a URL a key presigns lasts no longer than the key.
    credential_mode: Literal["static", "proxied", "per_workload"]
    #: The bound service's credential generation the binding has now.
    generation: str
    #: An RFC 3339 time.
    updated_at: str

class DomainPage(TypedDict):
    items: List[Domain]
    next_cursor: Optional[str]

class Domain(TypedDict):
    id: str
    #: Lowercase, with no trailing dot; an international name as punycode.
    hostname: str
    #: Its open alerts (a renewal blocked or failing, a certificate near its end, its name claimed elsewhere).
    #: Read views alone.
    alerts: NotRequired[List[Alert]]
    #: The service it serves (null for none).
    service: Optional[DomainServiceVariant1]
    #: pending: waiting for its records. issuing: verified, its certificate on its way. active: serving its
    #: certificate. failed: no certificate, and none ordered until it is checked.
    state: Literal["pending", "issuing", "active", "failed"]
    #: Why it waits or failed (null when there's nothing to say).
    reason: Optional[DomainReasonVariant1]
    #: The records to add at the name's DNS, and whether its last check saw each.
    records: List[DomainRecordsItem]
    #: Its addresses are a recognized proxy's (Cloudflare).
    proxied: bool
    #: Its certificate (null until one is issued).
    certificate: Optional[DomainCertificate]
    #: An active domain's renewal (null otherwise).
    renewal: Optional[DomainRenewal]
    #: Send it as If-Match to change the domain only as you read it.
    revision: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str
    #: An RFC 3339 time.
    checked_at: Optional[str]
    #: An RFC 3339 time.
    verified_at: Optional[str]

class Alert(TypedDict):
    id: str
    kind: Literal["usage", "tracing_paused", "disk", "held", "refused", "domain", "vulnerability", "ci_runner"]
    #: A limit's name; a service's ID; a refusal's site and limit (wake:concurrent_vcpu); a domain's ID.
    subject: str
    #: The reading's period: a UTC month (2026-11), a UTC day (2026-11-18), or none (empty).
    period: str
    level: Literal["warning", "critical"]
    #: 80 or 100 (a share of the limit), a cause (renewal_blocked, certificate_expired, ...), or the most
    #: severe advisory's severity (malicious, critical, high, ...).
    threshold: str
    #: Each change and the resolution take the next.
    revision: int
    #: The kind's fields: a limit's name, value and use; a service's name and whether it runs; a refusal's
    #: site and limit; a domain's hostname and cause; a service's name, its advisories (by ID) and how many
    #: there are, by severity.
    fields: Dict[str, Any]
    state: Literal["open", "resolved"]
    #: An RFC 3339 time.
    opened_at: str
    #: An RFC 3339 time.
    changed_at: str
    #: An RFC 3339 time.
    resolved_at: Optional[str]
    resolution: Optional[Literal["period_ended", "limit_raised", "cleared", "removed"]]

class DomainServiceVariant1(TypedDict):
    id: str
    name: str

class DomainReasonVariant1(TypedDict):
    code: Literal["txt_missing", "txt_ambiguous", "not_pointing", "caa_forbids", "dns_unknown", "checks_stopped", "claimed_elsewhere", "service_not_serving", "proxy_unreachable", "validation_failed", "certificate_expired"]
    message: str

class DomainRecordsItem(TypedDict):
    type: Literal["CNAME", "TXT"]
    name: str
    value: str
    #: seen: there as given (the CNAME naming its value, the TXT holding this domain's value; another value is
    #: missing). hidden: a CNAME behind a proxy, which hides it. unknown: its DNS servers didn't answer, or it
    #: isn't checked yet.
    seen: Literal["seen", "missing", "hidden", "unknown"]

class DomainCertificate(TypedDict):
    """Its certificate (null until one is issued)."""
    #: An RFC 3339 time.
    expires_at: str
    #: The certificate authority that issued it.
    issuer: str
    #: When it renews (a time in the authority's renewal window, or two thirds of its life). An RFC 3339 time.
    renews_after: str

class DomainRenewal(TypedDict):
    """An active domain's renewal (null otherwise)."""
    #: blocked: its records stopped passing, so it isn't renewed until they pass again. failing: its last
    #: attempt didn't succeed (the certificate authority refused it, or its proxy didn't pass the challenge
    #: through), and it is tried again, within a day.
    state: Literal["ok", "blocked", "failing"]
    reason: Optional[DomainRenewalReasonVariant1]
    #: When its certificate ends. An RFC 3339 time.
    serves_until: str

class DomainRenewalReasonVariant1(TypedDict):
    code: Literal["txt_missing", "not_pointing", "caa_forbids", "validation_failed", "proxy_unreachable"]
    message: str

class DomainCreate(TypedDict):
    hostname: str
    #: The service it serves: its ID or name (none if absent).
    service: NotRequired[Optional[str]]

class DomainUpdate(TypedDict):
    #: The service it serves: its ID or name, or null for none.
    service: Optional[str]

class ListFirewallPoliciesResponse(TypedDict):
    items: List[FirewallPolicy]

class FirewallPolicy(TypedDict):
    """A firewall policy as FirewallPolicyWrite describes it, with its revision, whether it is built in, what
    every policy blocks, and its warnings.
    """
    name: Name
    mode: Literal["open", "allowlist", "none"]
    allow: List[str]
    #: Moves on with each replace that changes the policy; PUT takes it in If-Match. A built-in is at 0.
    revision: str
    #: open, none and allowlist (the empty allowlist: every name refused at once, nothing out) are built in:
    #: never replaced or deleted.
    builtin: bool
    always_blocked: List[str]
    #: What an entry may allow beyond what it reads as (a wildcard under a wildcard-DNS service).
    warnings: NotRequired[List[str]]

class FirewallPolicyWrite(TypedDict):
    """An egress firewall policy: open (the internet), none (nothing out, not even DNS) or an allowlist, which
    lets a workload resolve and reach only the names it lists, at 80 and 443, and the IPv4 addresses and ports
    it lists. Whatever the policy, private, shared, loopback, link-local and metadata addresses, multicast,
    outbound port 25 and IPv6 are blocked (always_blocked). Allowing a name trusts that name's DNS: a workload
    that controls an allowed name's DNS can point it at any public address and reach that address at the
    name's ports. A headless browser reaches an allowlisted name over HTTPS only with encrypted client hello
    turned off (Chrome: --disable-features=EncryptedClientHello).
    """
    #: Not open, none or allowlist: the built-in policies have those names.
    name: Name
    mode: Literal["open", "allowlist", "none"]
    #: An allowlist's entries (open and none have none): a host name, allowed at 443 (api.openai.com); a host
    #: name at 80 or 443 (example.org:80); *. and a name of two labels or more, for every name under it, never
    #: the name itself (*.example.com); or a public IPv4 address and TCP port (203.0.113.10:5432), for traffic
    #: that is not HTTP or HTTPS. A name at any other port is refused. Names are taken in lowercase, and an
    #: entry given twice is kept once. A wildcard under a wildcard-DNS service (nip.io, sslip.io and the like)
    #: is accepted with a warning: it lets the workload reach any public address.
    allow: NotRequired[List[str]]

class ListSSHKeysResponse(TypedDict):
    items: List[SSHKey]

class SSHKey(TypedDict):
    id: TypedId
    name: str
    key_type: str
    fingerprint: str
    public_key: str
    #: An RFC 3339 time.
    last_used_at: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    created_at: str

class SSHKeyCreate(TypedDict):
    name: str
    public_key: str

class ListServiceGrantsResponse(TypedDict):
    items: List[ServiceGrant]

class ServiceGrant(TypedDict):
    id: TypedId
    name: str
    description: str
    enabled: bool
    status: Literal["active", "disabled", "expired"]
    effect: Literal["allow", "deny"]
    who: ServiceGrantWho
    can: List[ServiceGrantAction]
    on: ServiceGrantOn
    where: ServiceGrantWhere
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str

class ServiceGrantWho(TypedDict):
    type: Literal["api_key", "sandbox_label", "mcp_client", "any"]
    selector: str

ServiceGrantAction = Literal["read", "exec", "files", "checkpoint", "fork", "ssh", "deploy", "invoke", "secrets:read", "*"]

class ServiceGrantOn(TypedDict):
    type: Literal["worker", "sandbox", "secret", "any"]
    selector: str

class ServiceGrantWhere(TypedDict):
    slot: NotRequired[Literal["*", "production", "staging", "preview"]]
    region: NotRequired[str]
    #: An RFC 3339 time.
    expires_at: NotRequired[Optional[str]]

class ServiceGrantCreate(TypedDict):
    name: str
    description: NotRequired[str]
    enabled: NotRequired[bool]
    effect: Literal["allow", "deny"]
    who: ServiceGrantWho
    can: List[ServiceGrantAction]
    on: ServiceGrantOn
    where: NotRequired[ServiceGrantWhere]

class ServiceGrantEvaluateRequest(TypedDict):
    principal_type: Literal["api_key", "sandbox_label", "mcp_client"]
    principal: str
    principal_labels: NotRequired[Dict[str, str]]
    action: Literal["read", "exec", "files", "checkpoint", "fork", "ssh", "deploy", "invoke", "secrets:read"]
    resource_type: Literal["worker", "sandbox", "secret"]
    resource: str
    resource_labels: NotRequired[Dict[str, str]]
    slot: NotRequired[Literal["", "*", "production", "staging", "preview"]]
    region: NotRequired[str]

class ServiceGrantEvaluateResponse(TypedDict):
    allowed: bool
    decision: Literal["allow", "deny"]
    reason: Literal["explicit_deny", "matched_allow", "default_deny"]
    explanation: str
    evaluated_count: int
    skipped_inactive: int
    deciding_grant: Optional[ServiceGrantMatch]
    matched_grants: List[ServiceGrantMatch]

class ServiceGrantMatch(TypedDict):
    id: TypedId
    name: str
    effect: Literal["allow", "deny"]
    who: ServiceGrantWho
    can: List[ServiceGrantAction]
    on: ServiceGrantOn
    where: ServiceGrantMatchWhere

class ServiceGrantMatchWhere(TypedDict):
    slot: NotRequired[str]
    region: NotRequired[str]

class ServiceGrantUpdate(TypedDict):
    name: NotRequired[str]
    description: NotRequired[str]
    enabled: NotRequired[bool]
    effect: NotRequired[Literal["allow", "deny"]]
    who: NotRequired[ServiceGrantUpdateWho]
    can: NotRequired[List[ServiceGrantAction]]
    on: NotRequired[ServiceGrantUpdateOn]
    where: NotRequired[ServiceGrantUpdateWhere]

class ServiceGrantUpdateWho(TypedDict):
    type: NotRequired[Literal["api_key", "sandbox_label", "mcp_client", "any"]]
    selector: NotRequired[str]

class ServiceGrantUpdateOn(TypedDict):
    type: NotRequired[Literal["worker", "sandbox", "secret", "any"]]
    selector: NotRequired[str]

class ServiceGrantUpdateWhere(TypedDict):
    slot: NotRequired[Literal["*", "production", "staging", "preview"]]
    region: NotRequired[str]
    #: RFC 3339 timestamp, or empty string to clear expiration.
    expires_at: NotRequired[str]

class ListRegionsResponse(TypedDict):
    default_region: str
    items: List[Region]

class Region(TypedDict):
    code: str
    name: str
    country: str
    status: Literal["live", "planned"]
    default: bool
    online_hosts: int
    total_vcpus: NotRequired[int]
    free_vcpus: NotRequired[float]
    total_memory_mb: NotRequired[int]
    free_memory_mb: NotRequired[int]
    local_nvme_pool: bool
    ssh_gateway_host: str

class ListVolumesResponse(TypedDict):
    items: List[Volume]

class Volume(TypedDict):
    id: TypedId
    name: str
    region: str
    host_id: NotRequired[Optional[str]]
    storage_tier: str
    filesystem: str
    size_gb: int
    mount_path: str
    state: Literal["creating", "ready", "attached", "snapshotting", "deleting", "deleted"]
    attached_to: NotRequired[Optional[VolumeAttachedToVariant1]]
    snapshot_schedule: Literal["off", "hourly", "daily", "weekly"]
    snapshot_retention: int
    restored_from_snapshot_id: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str

class VolumeAttachedToVariant1(TypedDict):
    type: Literal["service", "sandbox"]
    id: str
    mount_path: str

class VolumeCreate(TypedDict):
    name: str
    region: NotRequired[Literal["dfw", "lax", "ewr", "fra"]]
    size_gb: NotRequired[int]
    mount_path: NotRequired[str]
    snapshot_schedule: NotRequired[Literal["off", "hourly", "daily", "weekly"]]
    snapshot_retention: NotRequired[int]
    snapshot_id: NotRequired[TypedId]

class VolumeUpdate(TypedDict):
    size_gb: NotRequired[int]
    mount_path: NotRequired[str]
    snapshot_schedule: NotRequired[Literal["off", "hourly", "daily", "weekly"]]
    snapshot_retention: NotRequired[int]

class VolumeAttach(TypedDict):
    workload_type: Literal["service", "sandbox"]
    workload: str
    mount_path: NotRequired[str]

class ListVolumeSnapshotsResponse(TypedDict):
    items: List[VolumeSnapshot]

class VolumeSnapshot(TypedDict):
    id: TypedId
    volume_id: TypedId
    volume_name: str
    name: str
    region: str
    size_gb: int
    size_bytes: int
    sha256: NotRequired[str]
    object_key: str
    storage_backend: str
    trigger: Literal["manual", "scheduled"]
    state: Literal["creating", "ready", "failed", "deleted"]
    #: An RFC 3339 time.
    created_at: str

class VolumeSnapshotCreate(TypedDict):
    name: NotRequired[str]

class ListRunnerPoolsResponse(TypedDict):
    items: List[CIRunnerPool]

class CIRunnerPool(TypedDict):
    id: str
    name: str
    provider: Literal["github", "gitlab", "azure_devops", "jenkins"]
    scope: Literal["repo", "org"]
    target: str
    region: str
    labels: List[str]
    default_size: Literal["2cpu", "4cpu", "8cpu", "16cpu"]
    max_concurrent: int
    timeout_minutes: int
    scratch_gb: int
    cache_volume_id: NotRequired[Optional[str]]
    firewall_policy: NotRequired[Optional[str]]
    allow_public_forks: bool
    alert_on_failure: bool
    enabled: bool
    has_github_token: bool
    github_installation_id: NotRequired[Optional[int]]
    webhook_url: str
    #: Returned once on creation or rotation.
    webhook_secret: NotRequired[str]
    yaml_snippet: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    updated_at: str

class CIRunnerPoolCreate(TypedDict):
    name: str
    #: Default: `github`
    provider: NotRequired[Literal["github"]]
    #: Default: `repo`
    scope: NotRequired[Literal["repo", "org"]]
    target: str
    #: Default: `dfw`
    region: NotRequired[str]
    labels: NotRequired[List[str]]
    #: Default: `4cpu`
    default_size: NotRequired[Literal["2cpu", "4cpu", "8cpu", "16cpu"]]
    #: Default: `2`
    max_concurrent: NotRequired[int]
    #: Default: `60`
    timeout_minutes: NotRequired[int]
    #: Default: `20`
    scratch_gb: NotRequired[int]
    cache_volume_id: NotRequired[str]
    firewall_policy: NotRequired[str]
    #: Default: `false`
    allow_public_forks: NotRequired[bool]
    #: Default: `true`
    alert_on_failure: NotRequired[bool]
    #: Default: `true`
    enabled: NotRequired[bool]
    #: Fine-grained PAT with repository Administration (read/write) or org Self-hosted runners (read/write) to
    #: mint single-use JIT runner configs.
    github_token: NotRequired[str]
    github_installation_id: NotRequired[int]

class CIRunnerPoolUpdate(TypedDict):
    region: NotRequired[str]
    labels: NotRequired[List[str]]
    default_size: NotRequired[Literal["2cpu", "4cpu", "8cpu", "16cpu"]]
    max_concurrent: NotRequired[int]
    timeout_minutes: NotRequired[int]
    scratch_gb: NotRequired[int]
    cache_volume_id: NotRequired[str]
    firewall_policy: NotRequired[str]
    allow_public_forks: NotRequired[bool]
    alert_on_failure: NotRequired[bool]
    enabled: NotRequired[bool]
    github_token: NotRequired[str]
    github_installation_id: NotRequired[int]

class ListRunnerJobsResponse(TypedDict):
    items: List[CIRunnerJob]

class CIRunnerJob(TypedDict):
    id: str
    pool_id: str
    provider: str
    external_job_id: str
    external_run_id: NotRequired[str]
    repository: str
    workflow_name: NotRequired[str]
    job_name: str
    branch: NotRequired[str]
    commit_sha: NotRequired[str]
    html_url: NotRequired[str]
    requested_label: NotRequired[str]
    size_profile: Literal["2cpu", "4cpu", "8cpu", "16cpu"]
    vcpus: int
    memory_mb: int
    region: str
    sandbox_id: NotRequired[Optional[str]]
    state: Literal["queued", "booting", "running", "succeeded", "failed", "cancelled", "timed_out", "rejected"]
    conclusion: NotRequired[Optional[str]]
    error_message: NotRequired[Optional[str]]
    duration_seconds: int
    billed_4cpu_minutes: float
    github_equiv_usd: float
    #: An RFC 3339 time.
    queued_at: str
    #: An RFC 3339 time.
    started_at: NotRequired[Optional[str]]
    #: An RFC 3339 time.
    completed_at: NotRequired[Optional[str]]

class CIRunnerSavings(TypedDict):
    month: str
    pools_count: int
    total_jobs: int
    succeeded_jobs: int
    failed_jobs: int
    active_jobs: int
    queued_jobs: int
    total_seconds: int
    billed_4cpu_minutes: float
    included_4cpu_minutes: int
    max_concurrent_runners: int
    max_runner_vcpus: int
    github_equiv_usd: float
    estimated_impulse_usd: float
    estimated_savings_usd: float
    estimated_savings_pct: int
    runner_template_ready: bool
    profiles: List[CIRunnerSavingsProfilesItem]

class CIRunnerSavingsProfilesItem(TypedDict):
    code: str
    label: str
    vcpus: int
    memory_mb: int
    norm_4cpu_multiplier: float
    github_usd_per_min: float

class Usage(TypedDict):
    #: An RFC 3339 time.
    period_start: str
    #: An RFC 3339 time.
    period_end: str
    used: UsageUsed
    limits: Limits
    #: The disk kept now against limits.disk_gb. Full, the environment's new services, deployments, jobs, job
    #: versions, templates and sandboxes are refused (429 quota_exceeded naming disk_gb) until it deletes what
    #: it no longer needs or the limit is raised; what runs keeps running.
    disk: NotRequired[UsageDisk]
    traces: NotRequired[TraceDay]
    #: The month's budgets the plan sets (build minutes, sandbox hours, egress in GB): an alert opens at 80%
    #: and 100%. At 100% of egress_gb_month the workloads' outbound traffic is slowed (egress).
    budgets: List[UsageBudgetsItem]
    #: The open alerts about these numbers (usage, disk, tracing_paused).
    alerts: List[Alert]
    #: The month's egress against the allowance. Once the workloads have sent egress_gb_month, their outbound
    #: traffic is slowed, not stopped, until a pack raises the allowance or the month ends; slowing starts and
    #: ends within a minute of either.
    egress: NotRequired[UsageEgress]

class UsageUsed(TypedDict):
    #: Awake vCPU-seconds: each instance's awake time times its vCPUs (builders excluded).
    vcpu_seconds: NotRequired[float]
    #: Awake memory in GiB times seconds.
    memory_gb_seconds: NotRequired[float]
    #: Sandboxes' awake seconds.
    sandbox_seconds: NotRequired[float]
    #: Job runs' awake seconds, each attempt's.
    job_seconds: NotRequired[float]
    #: Build time, each build from its start to its end.
    build_seconds: NotRequired[float]
    #: Bytes the environment's workloads and builds sent, less what the platform dropped of them (its rate
    #: limits, a firewall policy's refusals, a slowed rate).
    egress_bytes: NotRequired[int]
    #: The largest awake vCPU count this period, as concurrent_vcpu counts it.
    concurrent_vcpu_peak: NotRequired[float]
    #: Disk kept now, in GiB: the memory snapshots its instances keep on their hosts and the images of each
    #: service's active and previous deployments and of each job's current version.
    disk_gb: NotRequired[float]

class UsageDisk(TypedDict):
    """The disk kept now against limits.disk_gb. Full, the environment's new services, deployments, jobs, job
    versions, templates and sandboxes are refused (429 quota_exceeded naming disk_gb) until it deletes what it
    no longer needs or the limit is raised; what runs keeps running.
    """
    #: Whether the environment keeps its disk_gb or more now, so new work that keeps disk is refused.
    full: bool

class TraceDay(TypedDict):
    """The environment's traces today (a UTC day)."""
    #: The day (UTC).
    day: str
    units_kept: int
    spans_kept: int
    #: The plan's trace units a day (null: no limit).
    units_limit: Optional[int]
    #: The day's units are spent: spans are not kept until the day ends.
    paused: bool
    #: Spans not kept today, and the units they would have taken, by reason: quota (past the day's units),
    #: pace (past a minute's share of what is left of the day), reserve (the gateway's spans of failed
    #: requests past their tenth of the units), trace_cap (past the 2,000 spans a trace keeps), off (tracing
    #: was off), untraced (a workload Impulse does not trace), redaction (a secret that could not be read to
    #: redact it), lost (spans that could not be stored).
    dropped: Dict[str, TraceDayDroppedValue]

class TraceDayDroppedValue(TypedDict):
    spans: int
    units: int

class UsageBudgetsItem(TypedDict):
    name: Literal["build_minutes_month", "sandbox_hours_month", "egress_gb_month"]
    limit: float
    use: float
    #: The percentage of the limit used.
    share: float

class UsageEgress(TypedDict):
    """The month's egress against the allowance. Once the workloads have sent egress_gb_month, their outbound
    traffic is slowed, not stopped, until a pack raises the allowance or the month ends; slowing starts and
    ends within a minute of either.
    """
    #: Whether the workloads are slowed now.
    slowed: bool
    #: The rate the workloads are slowed to, shared between them (each keeps at least 0.1), in megabits a
    #: second; null where the plan sets no egress allowance.
    slowed_mbps: Optional[float]

class AlertPage(TypedDict):
    items: List[Alert]
    next_cursor: Optional[str]
    #: The feed's head as the list's first page was read (each page answers it): follow GET /alert-events from
    #: it.
    feed_cursor: str

class AlertEventPage(TypedDict):
    items: List[AlertEvent]
    #: Where the next read starts. Always present.
    next_cursor: str

class AlertEvent(TypedDict):
    """An event as the feed and webhooks carry it. Fields are added in later versions, never renamed or dropped."""
    version: Literal[1]
    id: str
    #: webhook.test: a webhook's test, sent to it alone.
    type: Literal["alert.opened", "alert.changed", "alert.resolved", "feed.gap", "webhook.test"]
    #: An RFC 3339 time.
    at: str
    #: The environment's first judging recorded what it found: webhooks and email skip it.
    backfill: bool
    environment: AlertEventEnvironment
    #: The alert at this event's revision (absent for feed.gap).
    alert: NotRequired[Dict[str, Any]]
    #: A feed.gap's scope, its UTC day and resumes_at: the feed records nothing more until then.
    gap: NotRequired[Dict[str, Any]]
    summary: str

class AlertEventEnvironment(TypedDict):
    id: str
    handle: str

class AlertWebhookList(TypedDict):
    items: List[AlertWebhook]

class AlertWebhook(TypedDict):
    """A webhook receiving the environment's alert events (alert.opened, alert.changed, alert.resolved,
    feed.gap), each delivered at least once within a day, in no order (each carries its alert's revision); and
    webhook.challenge and webhook.test when asked.
    """
    id: str
    #: Its whole URL (to a key with compute:manage alone).
    url: NotRequired[str]
    #: Its URL's scheme and host.
    url_host: str
    #: A changed URL waiting for its challenge (to a key with compute:manage alone).
    url_next: NotRequired[str]
    #: A changed URL's scheme and host, served once its challenge is echoed.
    url_changing_to: Optional[str]
    state: Literal["pending_verification", "active", "paused"]
    #: Paused by its owner; by its host name resolving to no public address; by its receiver answering 410; or
    #: after 20 deliveries in a row its receiver refused. PATCH paused false resumes it (one whose receiver
    #: answered 410 waits for its challenge's echo, as a new one does).
    paused_reason: Optional[Literal["owner", "address_refused", "gone", "failures"]]
    #: The alert kinds it receives (empty: every kind).
    kinds: List[Literal["usage", "tracing_paused", "disk", "held", "refused", "domain", "vulnerability"]]
    #: The lowest level it is sent an alert at; once sent one, it is sent every later revision of that alert,
    #: whatever its level.
    min_level: Literal["warning", "critical"]
    #: An RFC 3339 time.
    verified_at: Optional[str]
    #: An RFC 3339 time.
    last_success_at: Optional[str]
    #: An RFC 3339 time.
    last_failure_at: Optional[str]
    #: How the last failed delivery ended (answered 503, no answer within 5s...).
    last_failure: Optional[str]
    deliveries_waiting: int
    secret_rotation: AlertWebhookSecretRotation
    #: Its signing secret, shown once: when it is made, and (the new one) by a rotation.
    secret: NotRequired[str]
    #: Send it as If-Match to change the webhook only as you read it.
    revision: str
    #: An RFC 3339 time.
    created_at: str

class AlertWebhookSecretRotation(TypedDict):
    #: A new secret is staged: both sign until it is activated.
    staged: bool
    #: An RFC 3339 time.
    rotated_at: Optional[str]

class AlertWebhookCreate(TypedDict):
    #: An https URL on port 443 at a public host name, with no user and no fragment.
    url: str
    #: Omitted or empty: every kind.
    kinds: NotRequired[List[Literal["usage", "tracing_paused", "disk", "held", "refused", "domain", "vulnerability"]]]
    #: Default: `warning`
    min_level: NotRequired[Literal["warning", "critical"]]

class AlertWebhookUpdate(TypedDict):
    url: NotRequired[str]
    kinds: NotRequired[List[Literal["usage", "tracing_paused", "disk", "held", "refused", "domain", "vulnerability"]]]
    min_level: NotRequired[Literal["warning", "critical"]]
    paused: NotRequired[bool]

class AlertWebhookTest(TypedDict):
    outcome: Literal["delivered", "failed", "refused", "gone", "address_refused"]
    #: The receiver's HTTP status (null: none).
    status: Optional[int]
    detail: Optional[str]

class SourceConfig(TypedDict):
    type: Literal["none", "git_push", "github"]
    branch: str
    #: Optional GitHub branch whose pushes auto-deploy to the built-in staging slot.
    staging_branch: NotRequired[Optional[str]]
    root: str
    builder: NotRequired[str]
    repository: NotRequired[Optional[str]]
    auto_deploy: NotRequired[Optional[bool]]
    #: For git_push, the Impulse remote (the CLI writes it into the repo).
    remote_url: NotRequired[Optional[str]]
    last_deployed_commit: NotRequired[Optional[str]]
    #: A github source's: its open pull requests get previews.
    previews: NotRequired[bool]
    #: A github source's: bots' pull requests get previews too.
    preview_bots: NotRequired[bool]
    revision: str

SourceConfigWrite = Union["SourceConfigWriteGitPush", "SourceConfigWriteGithub"]

class SourceConfigWriteGitPush(TypedDict):
    type: Literal["git_push"]
    #: Default: `main`
    branch: NotRequired[str]
    #: Default: `.`
    root: NotRequired[str]
    #: Default: `auto`
    builder: NotRequired[Literal["auto", "node", "deno", "dockerfile", "binary"]]

class SourceConfigWriteGithub(TypedDict):
    type: Literal["github"]
    #: owner/name, one this environment's bindings grant.
    repository: str
    #: The branch whose pushes deploy: the repository's default branch when not given.
    branch: NotRequired[str]
    #: Optional branch whose pushes auto-deploy straight to the built-in staging slot.
    staging_branch: NotRequired[Optional[str]]
    #: Default: `.`
    root: NotRequired[str]
    #: Default: `true`
    auto_deploy: NotRequired[bool]
    #: Default: `auto`
    builder: NotRequired[Literal["auto", "node", "deno", "dockerfile", "binary"]]
    #: A preview for each open pull request into the branch, from the repository's own branches and by people
    #: who can write to it, at its own URL, made again at each push and removed when it closes (or after seven
    #: days without one). Omitted: as it is (off until turned on).
    previews: NotRequired[bool]
    #: Bots' pull requests (Dependabot, Renovate) previewed too, with previews on. Omitted: as it is (off).
    preview_bots: NotRequired[bool]

class CreateGithubInstallLinkResponse(TypedDict):
    url: str
    #: An RFC 3339 time.
    expires_at: str

class ListGithubInstallationsResponse(TypedDict):
    items: List[ListGithubInstallationsResponseItemsItem]

class ListGithubInstallationsResponseItemsItem(TypedDict):
    installation_id: int
    account: str
    repository_selection: Literal["all", "selected"]
    suspended: NotRequired[bool]

class ListGithubRepositoriesResponse(TypedDict):
    items: List[ListGithubRepositoriesResponseItemsItem]
    next_cursor: Optional[str]

class ListGithubRepositoriesResponseItemsItem(TypedDict):
    full_name: str
    default_branch: str
    private: NotRequired[bool]

class PreviewPage(TypedDict):
    items: List[Preview]
    next_cursor: Optional[str]

class Preview(TypedDict):
    """A service's preview of one of its repository's open pull requests: made for one into its branch, from the
    repository's own branch, by a person who can write to the repository (a bot's when the source previews
    bots'), that changes something under its root, within the plan's previews. A fork's pull request gets
    none.
    """
    pull_request: int
    #: The pull request's author's GitHub login.
    author: str
    #: Its head's branch.
    branch: str
    #: Its head commit.
    commit_sha: str
    #: waiting: not made yet (its turn for the plan's previews, its build minutes or fetches, or being
    #: judged); building (its deployment may wait for the plan's capacity: reason says so); active, at url;
    #: failed (its deployment did: its service's deployments say why); destroying; refused (reason says why);
    #: skipped: nothing under the service's root changes; removed until its next push (through the API, or
    #: after seven days without a push).
    state: Literal["waiting", "building", "active", "failed", "destroying", "refused", "skipped", "removed"]
    #: Why it has no preview made; once one is, why its deployment waits for the plan's capacity while it
    #: waits (previews yield to production). Null otherwise.
    reason: NotRequired[Optional[str]]
    #: Its preview's own service, read with GET /services/{service} (absent while none is made).
    service: NotRequired[str]
    #: Absent until it is active.
    url: NotRequired[str]
    #: When its running deployment went live (active alone). An RFC 3339 time.
    deployed_at: NotRequired[Optional[str]]
    #: Removed then unless the pull request is pushed to; the push makes it again. An RFC 3339 time.
    expires_at: str
    #: When its preview was made (absent while none is). An RFC 3339 time.
    created_at: NotRequired[str]

class VulnerabilityPage(TypedDict):
    service: str
    #: The deployment read (null when the service runs none).
    deployment: Optional[str]
    sbom: PackageList
    #: When the advisories were last brought up to date (null before they first were). Newer advisories are
    #: matched once they are. An RFC 3339 time.
    advisories_updated_at: Optional[str]
    items: List[Vulnerability]
    next_cursor: Optional[str]

class PackageList(TypedDict):
    """The list of packages the deployment's build found in its image."""
    #: partial: something was not read (its notes say what); unavailable: no list was made (its reason says
    #: why).
    state: Literal["complete", "partial", "unavailable"]
    #: Why no list was made: not_built, the deployment has no image yet (it is building, or its build failed);
    #: not_scanned, it was built before packages were listed; not_reported, its build listed none; not_read,
    #: its build's list could not be read. Deploying again makes one.
    reason: Optional[Literal["not_built", "not_scanned", "not_reported", "not_read"]]
    packages: int
    #: The image's operating system, as it names itself.
    os: Optional[str]
    notes: List[str]
    #: An RFC 3339 time.
    scanned_at: Optional[str]

class Vulnerability(TypedDict):
    """A package of the deployment's image that a published advisory affects."""
    id: str
    advisory: VulnerabilityAdvisory
    package: VulnerabilityPackage
    #: The lowest version that fixes it (null when none is known).
    fixed_in: Optional[str]
    #: An operating system package of the runtime image the build's template (node, deno, functions, binary)
    #: builds on: Impulse moves that image on, and a deployment after it picks up the fix.
    platform_managed: bool
    #: Whether it raises the service's vulnerability alert: a malicious package; an application package with a
    #: known fix, or rated critical or high; an operating system package of an image you chose (a Dockerfile's
    #: or an image source's) with a known fix that its distribution ships.
    alerts: bool
    #: An RFC 3339 time.
    found_at: str

class VulnerabilityAdvisory(TypedDict):
    id: str
    #: Its other IDs (a CVE's, for one).
    aliases: List[str]
    summary: str
    #: As the advisory rates it, or by its CVSS v3 base score; unknown when it has neither.
    severity: Literal["critical", "high", "medium", "low", "unknown"]
    #: The CVSS v3 base score its severity came from.
    score: Optional[float]
    #: The package is reported as malicious: remove it.
    malicious: bool
    #: An RFC 3339 time.
    published_at: Optional[str]
    #: An RFC 3339 time.
    modified_at: str
    #: Where to read it.
    url: str

class VulnerabilityPackage(TypedDict):
    #: npm, Go, or an operating system's release (Debian:13, Alpine:v3.20).
    ecosystem: str
    #: Its name (an operating system's package by its source package's).
    name: str
    version: str
    #: Where the image holds it (a lockfile, a package.json, a package database, an executable).
    paths: List[str]

class SearchTracesResponse(TypedDict):
    items: List[TraceSummary]
    next_cursor: Optional[str]

class TraceSummary(TypedDict):
    trace_id: str
    #: The root span's name: the earliest span with no parent, or whose parent is in another process. Until
    #: one has come (complete is false), the earliest span's.
    root_name: str
    #: What made the root span: a service's name, or a job run's ID.
    workload: str
    #: An RFC 3339 time.
    start_time: str
    #: From the first span's start to the last span's end.
    duration_ms: float
    span_count: int
    #: The trace units its spans took of their days' (a span of up to 2 KiB as kept is one).
    units: int
    #: error: a span's status is an error.
    status: Literal["ok", "error"]
    #: Whether its root span has come.
    complete: bool
    #: Whether spans were left out or cut: to a span's bounds, past the 2,000 spans a trace keeps, or past the
    #: day's trace units.
    truncated: bool
    #: When Impulse first took one of its spans: the order traces are listed in, and what since filters. An
    #: RFC 3339 time.
    first_seen_at: str

class Trace(TypedDict):
    """A trace's summary, and its spans by start."""
    trace_id: str
    #: The root span's name: the earliest span with no parent, or whose parent is in another process. Until
    #: one has come (complete is false), the earliest span's.
    root_name: str
    #: What made the root span: a service's name, or a job run's ID.
    workload: str
    #: An RFC 3339 time.
    start_time: str
    #: From the first span's start to the last span's end.
    duration_ms: float
    span_count: int
    #: The trace units its spans took of their days' (a span of up to 2 KiB as kept is one).
    units: int
    #: error: a span's status is an error.
    status: Literal["ok", "error"]
    #: Whether its root span has come.
    complete: bool
    #: Whether spans were left out or cut: to a span's bounds, past the 2,000 spans a trace keeps, or past the
    #: day's trace units.
    truncated: bool
    #: When Impulse first took one of its spans: the order traces are listed in, and what since filters. An
    #: RFC 3339 time.
    first_seen_at: str
    spans: List[Span]

class Span(TypedDict):
    """A span, as the workload that made it sent it (every string in it is the workload's), or the gateway's own
    span of a request to a service (origin gateway): named by its method, with the request's method, scheme,
    path (never its query), host, protocol and status, and a wake span beneath it when the request waited for
    its service to start.
    """
    span_id: str
    #: Null for a span with no parent.
    parent_span_id: Optional[str]
    name: str
    kind: Literal["unspecified", "internal", "server", "client", "producer", "consumer"]
    #: An RFC 3339 time.
    start_time: str
    duration_ms: float
    status: Literal["unset", "ok", "error"]
    status_message: str
    #: What made it: a service's name, or a job run's ID.
    workload: str
    #: The service's deployment that made it ("" for a job run's).
    deployment_id: str
    #: Who made it: the workload, or the gateway in front of the service (its workload is then the service the
    #: request was for).
    origin: Literal["workload", "gateway"]
    attributes: SpanAttributes
    events: List[SpanEventsItem]
    links: List[SpanLinksItem]

#: Attributes by key: a string, boolean, integer or number; an array of values; an object of attributes; bytes
#: in base64. A number JSON cannot write (NaN, an infinity) is the string NaN, Infinity or -Infinity.
SpanAttributes = Dict[str, Any]

class SpanEventsItem(TypedDict):
    #: An RFC 3339 time.
    time: str
    name: str
    attributes: SpanAttributes

class SpanLinksItem(TypedDict):
    trace_id: str
    span_id: str
    attributes: SpanAttributes

class OtlpTracesData(TypedDict):
    """OpenTelemetry's JSON encoding of a TracesData (OTLP), IDs in hex."""
    resourceSpans: List[Dict[str, Any]]

class Tracing(TypedDict):
    #: Whether the environment keeps its workloads' spans, and the gateway's spans of requests to its services
    #: (seven days).
    enabled: bool
    #: Whether pull requests' previews are traced too (off until turned on).
    previews: bool
    #: The share of traces kept: of requests to its services, and of those workloads start themselves, as each
    #: is told at its start.
    sample_ratio: float
    #: The collector the environment's kept spans are also sent to (null: none).
    export: Optional[TraceExport]
    state: TracingState

class TraceExport(TypedDict):
    #: The collector's traces URL the spans are sent to.
    endpoint: str
    headers: List[TraceExportHeader]
    state: TraceExportState

class TraceExportHeader(TypedDict):
    #: The header, as Authorization.
    name: str
    #: The environment secret (scope environment: a workload's own of the same name does not count) whose
    #: value the header is sent with: cloaked to the endpoint's host, with this header among its headers. It
    #: is checked again at every delivery; one no longer cloaked so stops the export.
    secret: str

class TraceExportState(TypedDict):
    #: retrying: the last request failed in a way that may pass (no answer, 408, 429 or 5xx): it is sent again
    #: from retry_at, waiting from 5 seconds to 5 minutes (longer if the collector's Retry-After asks), spans
    #: kept more than an hour ago left out. stopped: the collector answered another status (or a header's
    #: secret is no longer cloaked to it, or no longer opens): nothing is sent until the export is set again.
    status: Literal["delivering", "retrying", "stopped"]
    #: When the collector last took a batch. An RFC 3339 time.
    last_delivered_at: Optional[str]
    last_failure: Optional[TraceExportStateLastFailure]
    #: While retrying: when it is sent again. An RFC 3339 time.
    retry_at: Optional[str]
    #: The spans the collector took today (UTC), and their trace units.
    delivered_today: TraceExportStateDeliveredToday
    #: The spans not sent today (UTC), and their units: kept more than an hour before they could be sent, or
    #: too large for the collector to take in a request of their own.
    dropped_today: TraceExportStateDroppedToday

class TraceExportStateLastFailure(TypedDict):
    #: An RFC 3339 time.
    at: str
    #: http: the collector answered `status` (null: no valid HTTP status), as a 413 for spans too large even
    #: alone (passed, the export delivering still); timeout, unreachable, tls: no answer came (none in time,
    #: no connection to a public address, no certificate trusted for its name); secret: a header's secret is
    #: no longer one the export may send.
    reason: Literal["http", "timeout", "unreachable", "tls", "secret"]
    #: The collector's HTTP status, for reason http.
    status: Optional[int]

class TraceExportStateDeliveredToday(TypedDict):
    """The spans the collector took today (UTC), and their trace units."""
    spans: int
    units: int

class TraceExportStateDroppedToday(TypedDict):
    """The spans not sent today (UTC), and their units: kept more than an hour before they could be sent, or too
    large for the collector to take in a request of their own.
    """
    spans: int
    units: int

class TracingState(TypedDict):
    #: paused: the day's trace units are spent, and spans are not kept until resets_at.
    status: Literal["on", "off", "paused"]
    #: The share of requests to its services traced now: sample_ratio, lowered while the recent rate would
    #: spend the rest of the day's units before resets_at; 0 while tracing is off or paused (while paused, a
    #: failed request is still traced, from the last tenth of the units).
    effective_sample_ratio: float
    #: Trace units kept today (UTC).
    units_kept: int
    #: The plan's trace units a day (null: no limit). Sampled spans may take nine tenths of them, no more in a
    #: minute than an hour's worth of what is left of the day; the last tenth is kept for the gateway's spans
    #: of failed requests it did not sample.
    units_limit: Optional[int]
    #: When the day's units start again. An RFC 3339 time.
    resets_at: str
    #: Running instances that started while tracing was off: their spans are kept from their next start.
    awaiting_restart: int

class TracingChange(TypedDict):
    #: Omitted: as it is.
    enabled: NotRequired[bool]
    #: Omitted: the ratio as it is.
    sample_ratio: NotRequired[float]
    #: Pull requests' previews traced too. Omitted: as it is.
    previews: NotRequired[bool]
    #: Omitted: the export as it is; null: none.
    export: NotRequired[Optional[TraceExportChange]]

class TraceExportChange(TypedDict):
    #: The collector's OTLP/HTTP endpoint, https on port 443: its base (`https://api.example.com`, sent to
    #: `/v1/traces`) or its traces URL (ending in `/v1/traces`); a host name under a public top-level domain,
    #: never an address; no user, query or fragment. Spans go as OTLP protobuf, gzip, up to 1,000 in a request
    #: (more when one trace's spans were kept together).
    endpoint: str
    #: The request headers the collector needs (its API key), each named once, none the export sets itself
    #: (Content-Type, Content-Encoding) or one that frames or routes a request; their values 16 KiB in all.
    headers: NotRequired[List[TraceExportHeader]]

class ListAuditEventsResponse(TypedDict):
    items: List[AuditEvent]
    next_cursor: Optional[str]

class AuditEvent(TypedDict):
    """One change in the environment, or a known key's or sandbox access token's refusal (an E2B-compatible
    call's too). A request taken whose work goes on (outcome allowed) names its operation, and that
    operation's end is a second event: the same action, request ID and operation, by system, succeeded or
    failed with its reason. A command's end is sandbox.exec.end. A key's or token's refusals of one action are
    one event a minute. Events are kept 90 days, and go with the environment's purge.

    Actions. By a key or a sandbox's access token: upload.create; service.create, service.update,
    service.delete, service.restart, service.source.set, service.preview_destroy; deployment.create (a git
    push's too), deployment.activate; env.set, env.unset; github.install_link.create, github.installation.bind
    (confirmed in the installer's browser, through the key's link; refused, installation_not_yours),
    github.installation.unbind; sandbox.create, sandbox.destroy, sandbox.suspend, sandbox.resume,
    sandbox.extend, sandbox.act_as.replace, sandbox.act_as.drop, sandbox.exec, sandbox.exec.signal,
    sandbox.files.write, sandbox.files.delete, sandbox.files.mkdir, sandbox.files.rename, sandbox.port.expose,
    sandbox.port.unexpose, sandbox.port.rotate_token, sandbox.envd_token; template.build, template.delete;
    job.create, job.update, job.delete, job.version.create, job.run, job.run.cancel; schedule.create,
    schedule.update, schedule.delete; firewall_policy.create, firewall_policy.replace, firewall_policy.delete;
    domain.add, domain.update, domain.remove, domain.check; tracing.update; alert.webhook_add,
    alert.webhook_change, alert.webhook_remove, alert.webhook_verify (a challenge not echoed, failed),
    alert.webhook_rotate, alert.webhook_activate_secret, alert.webhook_test. Refused, also sandbox.exec.input
    and sandbox.exec.resize. By the platform: environment.provision, environment.change_policy,
    environment.suspend, environment.unsuspend, environment.terminate, environment.restore,
    environment.reconcile, key.create, key.revoke, binding.put, binding.delete. By support: env.set,
    env.unset, upload.create, service.create, service.delete, environment.create, deployment.create,
    deployment.activate, instance.create, instance.start, instance.stop, instance.suspend, instance.resume,
    instance.destroy, restriction.apply and restriction.lift (the restriction's ID; GET /environment shows
    those in force, with their notice). By the system: each operation's end, sandbox.exec.end,
    deployment.activated, deployment.rolled_back (a platform update's too, its reason the copy's),
    sandbox.expire, deployment.create (a GitHub push's, on its delivery; a platform update's, reason_code
    platform_update), deployment.activate (a platform update's return to the deployment it copied, reason_code
    platform_update), sandbox.restart (a security update that cannot wait: the sandbox booted again from its
    files, reason_code platform_update), github.installation.unbind (its installation deleted on GitHub),
    service.preview_made and service.preview_removed (a pull request's preview), restriction.lift (a
    restriction past its expiry).
    """
    #: The event (aud_…).
    id: str
    #: When the event was recorded. An RFC 3339 time.
    occurred_at: str
    action: str
    #: The resource; a variable as scope/NAME; null for the environment itself.
    resource_id: Optional[str]
    #: Who: a key's ID and name; a sandbox's ID (access token); platform, and the kind and ID the provider
    #: gave; support; system.
    actor: str
    actor_type: Literal["key", "sandbox_token", "platform", "support", "system"]
    outcome: Literal["allowed", "denied", "failed", "succeeded"]
    request_id: str
    #: The operation an allowed event began and its end closes.
    operation_id: Optional[str]
    #: Why it failed, was refused or happened: permission, key_revoked, key_expired, signature_expired (an
    #: upload URL used past its expiry), nonzero_exit, ttl, …
    reason_code: Optional[str]

class Problem(TypedDict):
    type: str
    title: str
    status: int
    detail: NotRequired[str]
    instance: NotRequired[str]
    code: Literal["invalid_request", "invalid_params", "unsupported_media_type", "payload_too_large", "unauthenticated", "permission_denied", "source_denied", "resource_not_found", "name_conflict", "precondition_failed", "idempotency_conflict", "idempotency_key_required", "lifecycle_conflict", "environment_suspended", "capability_unavailable", "quota_exceeded", "rate_limited", "build_failed", "deploy_unhealthy", "rolled_back", "sandbox_expired", "exec_timeout", "act_as_refused", "secret_already_issued", "internal_error", "service_unavailable", "preview_managed", "cursor_expired", "webhook_unverified"]
    request_id: NotRequired[str]
    retryable: NotRequired[bool]
    retry_after: NotRequired[Optional[int]]
    resource_id: NotRequired[Optional[str]]
    operation_id: NotRequired[Optional[str]]
    limit: NotRequired[Optional[ProblemLimit]]
    invalid_params: NotRequired[List[ProblemInvalidParamsItem]]

class ProblemLimit(TypedDict):
    name: NotRequired[str]
    value: NotRequired[float]

class ProblemInvalidParamsItem(TypedDict):
    name: str
    code: str
    guidance: NotRequired[str]


class Api:
    """The Compute API's operations, one method each: what the SDK's helpers are built on."""

    def __init__(self, transport: SyncTransport) -> None:
        self._transport = transport

    def get_environment(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Environment:
        """The calling key's environment, plan limits and current usage.

        Needs ``compute:read``.
        """
        return cast("Environment", self._transport.request(
            operation="getEnvironment",
            method="GET",
            path="/environment",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_upload(
        self,
        body: CreateUploadRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Upload:
        """Reserve a source upload and receive a single-use presigned PUT URL.

        Needs ``compute:deploy``.
        """
        return cast("Upload", self._transport.request(
            operation="createUpload",
            method="POST",
            path="/uploads",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_services(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServicePage:
        """List services.

        Needs ``compute:read``.
        """
        return cast("ServicePage", self._transport.request(
            operation="listServices",
            method="GET",
            path="/services",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_service(
        self,
        body: ServiceCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Service:
        """Create a service (an HTTP workload or a function service). Deploy separately.

        Needs ``compute:manage``.
        """
        return cast("Service", self._transport.request(
            operation="createService",
            method="POST",
            path="/services",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_service(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Service:
        """Get service.

        Needs ``compute:read``.
        """
        return cast("Service", self._transport.request(
            operation="getService",
            method="GET",
            path="/services/{}".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_service(
        self,
        service: str,
        body: ServiceUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Update scaling, idle behaviour, health check, bindings or firewall policy. Name and kind are
        immutable.

        Needs ``compute:manage``.
        """
        return cast("Operation", self._transport.request(
            operation="updateService",
            method="PATCH",
            path="/services/{}".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_service(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Delete service.

        Needs ``compute:manage``.
        """
        return cast("Operation", self._transport.request(
            operation="deleteService",
            method="DELETE",
            path="/services/{}".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def restart_service(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Restart service.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="restartService",
            method="POST",
            path="/services/{}/actions/restart".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_deployments(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> DeploymentPage:
        """List deployments.

        Needs ``compute:read``.
        """
        return cast("DeploymentPage", self._transport.request(
            operation="listDeployments",
            method="GET",
            path="/services/{}/deployments".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_deployment(
        self,
        service: str,
        body: DeploymentCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build (if needed) and roll out a new deployment, with health-gated automatic rollback.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="createDeployment",
            method="POST",
            path="/services/{}/deployments".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_deployment(
        self,
        service: str,
        deployment: DeploymentId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Deployment:
        """Get deployment.

        Needs ``compute:read``.
        """
        return cast("Deployment", self._transport.request(
            operation="getDeployment",
            method="GET",
            path="/services/{}/deployments/{}".format(_p(service), _p(deployment)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def activate_deployment(
        self,
        service: str,
        deployment: DeploymentId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Roll back (or forward) to an existing deployment.

        Its instances take the service's firewall policy as it is now. Refused with 409 quota_exceeded when
        that policy is an allowlist without room for the deployment's bindings' egress grants, each binding
        counted at its most.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="activateDeployment",
            method="POST",
            path="/services/{}/deployments/{}/actions/activate".format(_p(service), _p(deployment)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def stream_build_logs(
        self,
        build: BuildId,
        *,
        follow: Optional[bool] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Stream build logs.

        The response is streamed: read it, then close it.

        Needs ``compute:read``.
        """
        return cast("httpx.Response", self._transport.request(
            operation="streamBuildLogs",
            method="GET",
            path="/builds/{}/logs".format(_p(build)),
            query={"follow": follow, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_jobs(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobPage:
        """List jobs.

        Needs ``compute:read``.
        """
        return cast("JobPage", self._transport.request(
            operation="listJobs",
            method="GET",
            path="/jobs",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_job(
        self,
        body: JobCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Create a job, and build its first version from its source.

        Needs ``compute:manage``.
        """
        return cast("Job", self._transport.request(
            operation="createJob",
            method="POST",
            path="/jobs",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_job(
        self,
        job: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Get job.

        Needs ``compute:read``.
        """
        return cast("Job", self._transport.request(
            operation="getJob",
            method="GET",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_job(
        self,
        job: str,
        body: JobUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Change a job's runtime, limits or firewall policy; its next run takes them. Name and versions are
        changed elsewhere.

        Needs ``compute:manage``.
        """
        return cast("Job", self._transport.request(
            operation="updateJob",
            method="PATCH",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_job(
        self,
        job: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Delete job.

        Needs ``compute:manage``.
        """
        return cast("Operation", self._transport.request(
            operation="deleteJob",
            method="DELETE",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_job_versions(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobVersionPage:
        """List a job's versions, newest first.

        Needs ``compute:read``.
        """
        return cast("JobVersionPage", self._transport.request(
            operation="listJobVersions",
            method="GET",
            path="/jobs/{}/versions".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_job_version(
        self,
        job: str,
        body: JobVersionCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build a new version of the job from a source; once built, its runs start from it.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="createJobVersion",
            method="POST",
            path="/jobs/{}/versions".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_job_version(
        self,
        job: str,
        version: JobVersionId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobVersion:
        """Get a version of the job.

        Needs ``compute:read``.
        """
        return cast("JobVersion", self._transport.request(
            operation="getJobVersion",
            method="GET",
            path="/jobs/{}/versions/{}".format(_p(job), _p(version)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_job_runs(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobRunPage:
        """List a job's runs, newest first (each kept 30 days after it ends).

        Needs ``compute:read``.
        """
        return cast("JobRunPage", self._transport.request(
            operation="listJobRuns",
            method="GET",
            path="/jobs/{}/runs".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def start_job_run(
        self,
        job: str,
        body: Optional[JobRunStart] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Start a run of the job's current version.

        The run's first attempt is admitted against the environment's awake capacity as it starts: over it,
        the start is refused (`429 quota_exceeded`) and nothing waits for room. The operation's resource is
        the run; it settles when the run ends. A job should be safe to run again: a run whose attempt the
        platform loses is made again.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="startJobRun",
            method="POST",
            path="/jobs/{}/runs".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_job_run(
        self,
        job: str,
        run: JobRunId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobRun:
        """Get a run of the job.

        Needs ``compute:read``.
        """
        return cast("JobRun", self._transport.request(
            operation="getJobRun",
            method="GET",
            path="/jobs/{}/runs/{}".format(_p(job), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def cancel_job_run(
        self,
        job: str,
        run: JobRunId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Cancel a run. Its attempt's workload is stopped and the run ends cancelled; a run that has ended is
        left as it is.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="cancelJobRun",
            method="POST",
            path="/jobs/{}/runs/{}/actions/cancel".format(_p(job), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_schedules(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SchedulePage:
        """List the job's schedules, newest first.

        Needs ``compute:read``.
        """
        return cast("SchedulePage", self._transport.request(
            operation="listSchedules",
            method="GET",
            path="/jobs/{}/schedules".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_schedule(
        self,
        job: str,
        body: ScheduleCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Create a schedule that starts a run of the job at each tick of its cron.

        A tick starts a run of the job's current version, as a run's start does (its arguments and variables
        its job's and its environment's), or is skipped, with the reason kept on the schedule: while a run the
        schedule started has not ended and its overlap is `forbid`; while the environment is suspended; before
        the job has a version; over the plan's awake capacity (nothing waits for room). A tick fires within a
        few seconds of its minute. Ticks missed while the service was unavailable are fired as one when it is
        back, if the last of them is less than an hour late. The environment's plan bounds its schedules
        across its jobs (`schedules`).

        Needs ``compute:manage``.
        """
        return cast("Schedule", self._transport.request(
            operation="createSchedule",
            method="POST",
            path="/jobs/{}/schedules".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Get a schedule of the job.

        Needs ``compute:read``.
        """
        return cast("Schedule", self._transport.request(
            operation="getSchedule",
            method="GET",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        body: ScheduleUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Change a schedule's cron, overlap or whether it ticks.

        A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. Its runs
        under way are left as they are. Send its `revision` as `If-Match` to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("Schedule", self._transport.request(
            operation="updateSchedule",
            method="PATCH",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a schedule. It ticks no more; the runs it started go on to their end.

        `204`, and again for one deleted already.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteSchedule",
            method="DELETE",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_function_schedules(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedulePage:
        """List the function service's schedules, newest first.

        Needs ``compute:read``.
        """
        return cast("FunctionSchedulePage", self._transport.request(
            operation="listFunctionSchedules",
            method="GET",
            path="/services/{}/schedules".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_function_schedule(
        self,
        service: str,
        body: FunctionScheduleCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Create a schedule that calls one of the function service's functions at each tick of its cron.

        A tick makes a run of the function: a call of `POST /{function}` with the schedule's body (`{}` when
        it has none) and `Content-Type: application/json`, made by the platform, at most once. The call
        carries `X-Impulse-Schedule` (the schedule's ID), which only the platform sets, and no credential: no
        `Authorization` and no `apikey`, whether or not the function verifies its callers. A function that
        reads its caller's `Authorization` finds none; use the service-role key its auth binding gives. A tick
        is skipped, with the reason kept on the schedule: while a run it made has not ended and its overlap is
        `forbid` (with `allow`, while ten have not); while the environment is suspended; while the service's
        active deployment serves no function of that name. A tick fires within a few seconds of its minute;
        ticks missed while the platform was unavailable are fired as one when it is back, if the last of them
        is less than an hour late. An environment has a few calls open at once at most: a run waits its turn,
        and one not called within an hour of its tick is lost. Only a function service takes schedules (`409`
        `capability_unavailable` otherwise), and only a function its active deployment serves (any valid name
        before its first deployment). The environment's plan bounds its schedules across its jobs and its
        functions (`schedules`). A retry with the same `Idempotency-Key` whose body differs only in whitespace
        is the same request.

        Needs ``compute:manage``.
        """
        return cast("FunctionSchedule", self._transport.request(
            operation="createFunctionSchedule",
            method="POST",
            path="/services/{}/schedules".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Get a schedule of the function service.

        Needs ``compute:read``.
        """
        return cast("FunctionSchedule", self._transport.request(
            operation="getFunctionSchedule",
            method="GET",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        body: FunctionScheduleUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Change a function's schedule's function, cron, overlap, body or whether it ticks.

        A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. A new
        function must be one the service's active deployment serves. A new body is what its next calls send
        (`null`: none). Its runs under way are left as they are. Send its `revision` as `If-Match` to change
        it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("FunctionSchedule", self._transport.request(
            operation="updateFunctionSchedule",
            method="PATCH",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a function's schedule. It ticks no more; the runs it made go on to their end.

        `204`, and again for one deleted already. Deleting the service deletes its schedules.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteFunctionSchedule",
            method="DELETE",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_function_runs(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRunPage:
        """List the schedule's function runs, newest first.

        A run is kept for 30 days after it ends, and stays readable here when its schedule is deleted.

        Needs ``compute:read``.
        """
        return cast("FunctionRunPage", self._transport.request(
            operation="listFunctionRuns",
            method="GET",
            path="/services/{}/schedules/{}/runs".format(_p(service), _p(schedule)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_function_run(
        self,
        service: str,
        schedule: ScheduleId,
        run: FunctionRunId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRun:
        """Get a run of the schedule.

        Needs ``compute:read``.
        """
        return cast("FunctionRun", self._transport.request(
            operation="getFunctionRun",
            method="GET",
            path="/services/{}/schedules/{}/runs/{}".format(_p(service), _p(schedule), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def trigger_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRun:
        """Trigger a function schedule immediately.

        Needs ``compute:deploy``.
        """
        return cast("FunctionRun", self._transport.request(
            operation="triggerFunctionSchedule",
            method="POST",
            path="/services/{}/schedules/{}/trigger".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_service_slots(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Inspect production and staging deployment slots for a service.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", self._transport.request(
            operation="getServiceSlots",
            method="GET",
            path="/services/{}/slots".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Update ImpulseID protection settings for staging and preview URLs.

        Needs ``compute:manage``.
        """
        return cast("Dict[str, Any]", self._transport.request(
            operation="updateStagingSlot",
            method="PATCH",
            path="/services/{}/slots/staging".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def clear_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Clear the service's staging slot and retire its staging instances.

        Needs ``compute:deploy``.
        """
        self._transport.request(
            operation="clearStagingSlot",
            method="DELETE",
            path="/services/{}/slots/staging".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def promote_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Promote the staging slot's built image to production (all-at-once, canary split, or swap).

        Needs ``compute:deploy``.
        """
        self._transport.request(
            operation="promoteStagingSlot",
            method="POST",
            path="/services/{}/slots/staging/promote".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def set_service_canary(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Start, adjust, promote (100), or abort (0) a manual canary traffic split.

        Needs ``compute:deploy``.
        """
        self._transport.request(
            operation="setServiceCanary",
            method="POST",
            path="/services/{}/canary".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def get_service_metrics(
        self,
        service: str,
        *,
        range: Optional[Literal["30m", "1h", "6h", "24h", "7d", "30d"]] = None,
        slot: Optional[Literal["all", "production", "staging"]] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Get per-service request volume, error rates, latency percentiles, cold starts, and deploy markers.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", self._transport.request(
            operation="getServiceMetrics",
            method="GET",
            path="/services/{}/metrics".format(_p(service)),
            query={"range": range, "slot": slot},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_service_issues(
        self,
        service: str,
        *,
        state: Optional[Literal["active", "resolved", "ignored", "all"]] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """List grouped 5xx, upstream, and crash issues for a service.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", self._transport.request(
            operation="listServiceIssues",
            method="GET",
            path="/services/{}/issues".format(_p(service)),
            query={"state": state, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_service_issue(
        self,
        service: str,
        issue: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Resolve, reopen, or ignore a grouped service issue.

        Needs ``compute:manage``.
        """
        return cast("Dict[str, Any]", self._transport.request(
            operation="updateServiceIssue",
            method="PATCH",
            path="/services/{}/issues/{}".format(_p(service), _p(issue)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_sandboxes(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        label: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxPage:
        """List sandboxes.

        Needs ``compute:read``.
        """
        return cast("SandboxPage", self._transport.request(
            operation="listSandboxes",
            method="GET",
            path="/sandboxes",
            query={"cursor": cursor, "limit": limit, "label": label},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_sandbox(
        self,
        body: SandboxCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Create a sandbox from a template (a snapshot restore, not a cold boot). Returns when ready.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="createSandbox",
            method="POST",
            path="/sandboxes",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_sandbox(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Get sandbox.

        Needs ``compute:read``.
        """
        return cast("Sandbox", self._transport.request(
            operation="getSandbox",
            method="GET",
            path="/sandboxes/{}".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def destroy_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Destroy sandbox.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="destroySandbox",
            method="DELETE",
            path="/sandboxes/{}".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def suspend_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Snapshot memory + disk and release the sandbox's RAM. State is retained on its host until TTL.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="suspendSandbox",
            method="POST",
            path="/sandboxes/{}/actions/suspend".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def resume_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Resume sandbox.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="resumeSandbox",
            method="POST",
            path="/sandboxes/{}/actions/resume".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def extend_sandbox(
        self,
        sandbox: str,
        body: SandboxExtend,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Make the sandbox expire its TTL from now, within its plan's maximum lifetime from its creation.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="extendSandbox",
            method="POST",
            path="/sandboxes/{}/actions/extend".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def fork_sandbox(
        self,
        sandbox: str,
        body: Optional[SandboxFork] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Create a copy-on-write fork of a sandbox (from an existing checkpoint or an automatic live snapshot).

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="forkSandbox",
            method="POST",
            path="/sandboxes/{}/actions/fork".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_sandbox_checkpoints(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListSandboxCheckpointsResponse:
        """List named checkpoints for a sandbox, newest first.

        Needs ``compute:read``.
        """
        return cast("ListSandboxCheckpointsResponse", self._transport.request(
            operation="listSandboxCheckpoints",
            method="GET",
            path="/sandboxes/{}/checkpoints".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_sandbox_checkpoint(
        self,
        sandbox: str,
        body: Optional[SandboxCheckpointCreate] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxCheckpoint:
        """Capture a named copy-on-write checkpoint of a running or suspended sandbox.

        Needs ``compute:sandbox``.
        """
        return cast("SandboxCheckpoint", self._transport.request(
            operation="createSandboxCheckpoint",
            method="POST",
            path="/sandboxes/{}/checkpoints".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxCheckpoint:
        """Get a sandbox checkpoint by ID or name.

        Needs ``compute:read``.
        """
        return cast("SandboxCheckpoint", self._transport.request(
            operation="getSandboxCheckpoint",
            method="GET",
            path="/sandboxes/{}/checkpoints/{}".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a sandbox checkpoint and reclaim disk space.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="deleteSandboxCheckpoint",
            method="DELETE",
            path="/sandboxes/{}/checkpoints/{}".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def restore_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Instantly restore a sandbox in-place to a named checkpoint (disk + Firecracker memory snapshot).

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="restoreSandboxCheckpoint",
            method="POST",
            path="/sandboxes/{}/checkpoints/{}/actions/restore".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def replace_sandbox_act_as(
        self,
        sandbox: str,
        body: SandboxActAsReplace,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Give a sandbox made with act_as another access token for its user.

        The token is checked as a create's is (422 act_as_refused when it is refused, 503 when the Auth
        service does not answer), and must be for the auth binding and the user the sandbox was made with. The
        sandbox's host then serves it in place of the one before, within seconds; a copy of that one a process
        made stays valid until its own end. The token it is served already, handed in again, changes nothing.
        A sandbox holds at most 16 tokens that have not ended: another is refused (429 rate_limited) until one
        ends. A sandbox made without act_as takes none (409 lifecycle_conflict): what a sandbox acts as is
        fixed when it is made. When replacements cross, the last to be accepted is served.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="replaceSandboxActAs",
            method="PUT",
            path="/sandboxes/{}/act_as".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def drop_sandbox_act_as(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Stop serving a sandbox's act_as token.

        Within seconds the sandbox's host serves no token. The sandbox keeps its auth binding and user, so
        replaceSandboxActAs can give it a token again. A copy a process made stays valid until the token's own
        end.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", self._transport.request(
            operation="dropSandboxActAs",
            method="DELETE",
            path="/sandboxes/{}/act_as".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def start_exec(
        self,
        sandbox: str,
        body: ExecCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecSession:
        """Start a command in the sandbox (it runs in the sandbox's guest, never on its host).

        Runs as the sandbox's default user unless `user` names another, in the user's home unless `cwd` names
        a directory. A suspended sandbox is resumed first, admitted as a resume (`429` at the plan's caps).
        With `wait: true`, the call returns once the command ends (its `timeout_seconds` bounds it), with up
        to 1 MiB of each stream; that output is then read, so a retry of the start returns the exec without
        it. Wherever a command's output is returned (here, `streamExecOutput` and `attachExec`, each to a key
        with `compute:sandbox` only), each secret value the sandbox was given (but one of fewer than 4 bytes,
        not counting its trailing line ends) shows as `[redacted]`, wherever records cut it; a value whose
        start was returned before its end was written shows only its end as `[redacted]` (a start that waits
        holds its output until the command ends), and one that ends more than half of the read that returned
        its start past the start of the record it begins in (by records or by bytes: a read holds at most
        2,048 records or 512 KiB, and one cut short by bytes more than 448 KiB), or cut by missed output (a
        `gap`, output the sandbox no longer holds before where a stream resumes, or the timeout of a start
        that waits), may show in part. While one of the sandbox's secrets cannot be read, its commands' output
        is not returned: a start that waits answers `503`, before anything runs, as an output stream and an
        attach do; so it does, to retry, while what the environment's open output holds to redact it is at its
        bound. A start that waits takes a `timeout_seconds` of at most 3600, and counts while it waits against
        the output streams and attaches an environment may have open (`429` past them). Otherwise it returns
        the exec; read it with `streamExecOutput` (SSE) or `attachExec` (WebSocket). A retry with the same
        `Idempotency-Key` returns the exec the first request started, or the problem it got.

        Needs ``compute:sandbox``.
        """
        return cast("ExecSession", self._transport.request(
            operation="startExec",
            method="POST",
            path="/sandboxes/{}/exec".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_exec(
        self,
        sandbox: str,
        exec: ExecId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecSession:
        """Get exec. A suspended sandbox's exec is answered as it was when the sandbox slept.

        Needs ``compute:read``.
        """
        return cast("ExecSession", self._transport.request(
            operation="getExec",
            method="GET",
            path="/sandboxes/{}/exec/{}".format(_p(sandbox), _p(exec)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def stream_exec_output(
        self,
        sandbox: str,
        exec: ExecId,
        *,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Output-only SSE stream; resumable with Last-Event-ID.

        Events: `stdout`, `stderr` or `tty` with the record's sequence number as its ID and its bytes
        base64-encoded, each secret value the sandbox was given shown as `[redacted]`, as `startExec` says;
        `gap` (`{"after_seq":n,"next_seq":m}`) when records were missed; and a last `exit` with the
        ExecSession. A stream cut short (the sandbox suspended or destroyed under it, or its guest not
        reached) ends with an `error` event, `{"code":…,"message":…}`. A stream lasts while its key does:
        once the key is revoked or expires it ends with an `error` event, `unauthenticated`. Each record is
        read once: resume after the last ID seen. A suspended sandbox is resumed first. Output streams and
        attaches open at once in an environment are bounded (`429`).

        The response is streamed: read it, then close it.

        Needs ``compute:sandbox``.
        """
        return cast("httpx.Response", self._transport.request(
            operation="streamExecOutput",
            method="GET",
            path="/sandboxes/{}/exec/{}/output".format(_p(sandbox), _p(exec)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def write_exec_input(
        self,
        sandbox: str,
        exec: ExecId,
        body: ExecInput,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecInputResult:
        """Write to an exec's standard input (or its terminal), and optionally close it.

        Applied once and in order, whoever writes: one write at a time, so a write may wait (up to 30 s) for
        another, and then answers `503` to send it again. `accepted` is how much of `data` the command took
        (less when it stopped reading its input for a while); write the rest again. A retry answers what its
        first attempt came to.

        Needs ``compute:sandbox``.
        """
        return cast("ExecInputResult", self._transport.request(
            operation="writeExecInput",
            method="POST",
            path="/sandboxes/{}/exec/{}/input".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def signal_exec(
        self,
        sandbox: str,
        exec: ExecId,
        body: ExecSignal,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Send a signal to an exec's process group.

        Sent once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it while
        it is on its way.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="signalExec",
            method="POST",
            path="/sandboxes/{}/exec/{}/signal".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def resize_exec(
        self,
        sandbox: str,
        exec: ExecId,
        body: TerminalSize,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Resize an exec's terminal.

        Applied once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it
        while it is on its way.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="resizeExec",
            method="POST",
            path="/sandboxes/{}/exec/{}/resize".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def read_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Read a file.

        The file's bytes, with its length when the guest knows it (a file that says it is empty yet has bytes,
        as `/proc` files do, is streamed to its end). A file over the plan's `max_file_transfer_mb` is refused
        (`429 quota_exceeded`) before a byte is sent. The bytes are what one open of the file reads: once they
        are on their way, a file replaced meanwhile (an editor's save, a move, an upload), a read that fails,
        or a file that shrinks cuts the response off, so a client sees a broken transfer rather than a short
        file or a mix of two; retry it. A file appended to meanwhile downloads whole, up to its size when the
        download began. A suspended sandbox is resumed first. Downloads, uploads, listings and deletes open at
        once in an environment are bounded (`429`), and on the service (`503`). A refusal by the sandbox
        answers `422 invalid_params` naming `path` with the sandbox's reason: `not_found`,
        `permission_denied`, `not_a_directory` or `is_a_directory`.

        The response is streamed: read it, then close it.

        Needs ``compute:sandbox``.
        """
        return cast("httpx.Response", self._transport.request(
            operation="readFile",
            method="GET",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def write_file(
        self,
        sandbox: str,
        body: Body,
        *,
        path: str,
        user: Optional[str] = None,
        content_digest: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Write a file.

        The body is written under a temporary name beside the file, then renamed over it, so a reader never
        sees half a file. Missing directories are made. A replaced file keeps its permission bits exactly:
        read, write and execute for its owner, group and others, not setuid, setgid or sticky (the new file
        belongs to the user who wrote it). A symlink at the path is replaced, as `mv` would, not followed. A
        directory, anything other than a regular file, or a path too long for a temporary name beside it, is
        refused. A body over the plan's `max_file_transfer_mb` is refused (`413`), before any of it is read
        when its length is given; one that stops arriving for 30 s is given up. With a `Content-Digest`
        (`sha-256`), a body that does not match it changes nothing (`422`). The temporary file is written as
        the file the upload made and no other: if something in the sandbox moves or replaces it while it is
        written, the upload is refused (`409`). A sandbox whose guest software predates these guards refuses
        uploads (`409`). Applied once per `Idempotency-Key`: a retry is answered as its first attempt came to,
        or, when that attempt changed nothing, uploads anew. A client that sends its body without waiting for
        `100 Continue` has it read before a retry is answered from the record.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="writeFile",
            method="PUT",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=body,
            body_kind="binary",
            mutation=True,
            result="empty",
            headers={"Content-Digest": content_digest},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def delete_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        recursive: Optional[bool] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a file or directory.

        A symlink is removed itself, not what it names; a directory only with `recursive`, and never `/`. A
        recursive delete runs in the sandbox to its end; one not finished within two minutes answers `503`,
        and until it ends, another recursive delete of the tree, however named (its retry included), answers
        `503` with `Retry-After`. Applied once per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="deleteFile",
            method="DELETE",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user, "recursive": recursive},
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_files(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListFilesResponse:
        """List a directory.

        Every entry of the directory (following the path if it is a symlink), sorted by name. Names that are
        not UTF-8 are counted in `unlisted`, not listed; a directory of more than 100,000 names is listed in
        part (`partial`). A page that fails once the listing is on its way cuts the response off.

        Needs ``compute:sandbox``.
        """
        return cast("ListFilesResponse", self._transport.request(
            operation="listFiles",
            method="GET",
            path="/sandboxes/{}/ls".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def stat_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FileEntry:
        """Describe a file (a symlink itself, with its target).

        Needs ``compute:sandbox``.
        """
        return cast("FileEntry", self._transport.request(
            operation="statFile",
            method="GET",
            path="/sandboxes/{}/stat".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def make_directory(
        self,
        sandbox: str,
        body: MakeDirectoryRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> MakeDirectoryResult:
        """Make a directory.

        With its missing parents unless `parents` is false. Applied once per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        return cast("MakeDirectoryResult", self._transport.request(
            operation="makeDirectory",
            method="POST",
            path="/sandboxes/{}/mkdir".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def rename_file(
        self,
        sandbox: str,
        body: RenameFileRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Rename or move a file or directory.

        The destination is replaced unless `overwrite` is false (then `409 name_conflict` if it exists). A
        path not found is named in `invalid_params` (`to` when the source is there, else `from`). Applied once
        per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="renameFile",
            method="POST",
            path="/sandboxes/{}/rename".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_ports(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListPortsResponse:
        """List a sandbox's exposed ports.

        Needs ``compute:read``.
        """
        return cast("ListPortsResponse", self._transport.request(
            operation="listPorts",
            method="GET",
            path="/sandboxes/{}/ports".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def expose_port(
        self,
        sandbox: str,
        body: ExposePortRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExposedPort:
        """Expose a guest port at https://{port}-{sandbox}.{region}.sbx.impulse.run, token-gated unless public.

        Exposes one of the sandbox's guest ports through the region's gateways, or changes whether an exposed
        one is public. A private port answers only requests that carry its access token in the
        Impulse-Preview-Token header (APIs, your backend); the token never goes in a URL, and the preview
        domain never sets a cookie. A browser or an iframe needs a public port: its URL is unguessable, anyone
        who has it may open it, and it dies with the sandbox. Making a port public drops its token; making it
        private again mints a new one; an exposed port asked for as it is stays as it is. A token lives as
        long as its port stays exposed (so at most as long as the sandbox), unless token_ttl gives it an
        expiry: at most the sandbox's remaining life, named only when this request mints the token. A request
        let in stays held to what let it in: once the port is made private, its token is replaced or its token
        expires, a request already on its way (a WebSocket, a stream) is cut. The access token is in this
        answer only, when this request minted it: a retry with the same Idempotency-Key answers 409
        secret_already_issued, and rotating the token mints a new one in its place. A cookie a sandbox's
        answer sets is its own preview hostname's alone (any Domain attribute is dropped), and a
        Clear-Site-Data header is dropped. A sandbox exposes at most 8 ports. A suspended sandbox wakes for a
        request that may reach it.

        Needs ``compute:sandbox``.
        """
        return cast("ExposedPort", self._transport.request(
            operation="exposePort",
            method="POST",
            path="/sandboxes/{}/ports".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def unexpose_port(
        self,
        sandbox: str,
        port: int,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unexpose a port.

        Its URL stops taking requests at once, and a connection already open through it (a WebSocket, a
        request in flight) is cut moments later.

        Needs ``compute:sandbox``.
        """
        self._transport.request(
            operation="unexposePort",
            method="DELETE",
            path="/sandboxes/{}/ports/{}".format(_p(sandbox), _p(port)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def rotate_port_token(
        self,
        sandbox: str,
        port: int,
        body: Optional[RotatePortTokenRequest] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExposedPort:
        """Give a private port a new access token in place of its old one.

        The port stays exposed and private throughout: no request without a token gets through. Each gateway
        switches tokens as it gets the change, normally well under a second after this answer: from then on it
        takes the new token, refuses the old one, and cuts a request let in with the old one that is still on
        its way (a WebSocket, a stream). Until then a gateway still takes the old token and answers the new
        one 401, so a client that uses the new token at once should retry a 401 for a moment before rotating
        again. The new token is in this answer only: a retry with the same Idempotency-Key answers 409
        secret_already_issued, and another rotation mints another. token_ttl gives the new token an expiry, at
        most the sandbox's remaining life; without it the token lives as long as the port stays exposed. A
        public port has no token to rotate (409), and a suspended environment's tokens are not rotated
        (unexposing the port revokes its token there).

        Needs ``compute:sandbox``.
        """
        return cast("ExposedPort", self._transport.request(
            operation="rotatePortToken",
            method="POST",
            path="/sandboxes/{}/ports/{}/actions/rotate-token".format(_p(sandbox), _p(port)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_templates(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListTemplatesResponse:
        """List templates.

        Needs ``compute:read``.
        """
        return cast("ListTemplatesResponse", self._transport.request(
            operation="listTemplates",
            method="GET",
            path="/templates",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_template(
        self,
        body: CreateTemplateRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build a custom sandbox template from a Dockerfile source upload or an image.

        Builds the environment's template `name` with the builder, as a deployment is built: its build
        minutes, its builds at once and its limits are the environment's. A name the environment has rebuilds
        that template: the image it has, with its user and description, keeps serving creates until the new
        one is built (when the rebuild's take its place), and stays if the build fails; one build at a time
        (`409`). A built-in template's name is refused, unless the environment has its own template of the
        name, made before the built-in was: that one is rebuilt. The operation (kind `template.build`) ends
        with the build.

        Needs ``compute:manage``.
        """
        return cast("Operation", self._transport.request(
            operation="createTemplate",
            method="POST",
            path="/templates",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_template(
        self,
        template: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Template:
        """Get a template, built-in or custom.

        Needs ``compute:read``.
        """
        return cast("Template", self._transport.request(
            operation="getTemplate",
            method="GET",
            path="/templates/{}".format(_p(template)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_template(
        self,
        template: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a custom template.

        New sandboxes can no longer be made from it; sandboxes made from it keep running from the image they
        were made from. A build of it on its way fails. `204`, and again for one already gone; a built-in
        template is `409`.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteTemplate",
            method="DELETE",
            path="/templates/{}".format(_p(template)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_env_vars(
        self,
        *,
        scope: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListEnvVarsResponse:
        """Env vars and secrets (secret values are never returned).

        Needs ``compute:read``.
        """
        return cast("ListEnvVarsResponse", self._transport.request(
            operation="listEnvVars",
            method="GET",
            path="/env",
            query={"scope": scope},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def set_env_var(
        self,
        name: str,
        body: SetEnvVarRequest,
        *,
        scope: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> EnvVar:
        """Set an env var or secret. Running workloads pick it up on next deploy or restart (or immediately with
        `apply`).

        Needs ``compute:manage``.
        """
        return cast("EnvVar", self._transport.request(
            operation="setEnvVar",
            method="PUT",
            path="/env/{}".format(_p(name)),
            query={"scope": scope},
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def unset_env_var(
        self,
        name: str,
        *,
        scope: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unset env var.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="unsetEnvVar",
            method="DELETE",
            path="/env/{}".format(_p(name)),
            query={"scope": scope},
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_bindings(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListBindingsResponse:
        """Project services pushed in by the control plane (names, variable names and which are plain; values
        never returned).

        Needs ``compute:read``.
        """
        return cast("ListBindingsResponse", self._transport.request(
            operation="listBindings",
            method="GET",
            path="/bindings",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_domains(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        service: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> DomainPage:
        """List the environment's custom domains.

        Needs ``compute:read``.
        """
        return cast("DomainPage", self._transport.request(
            operation="listDomains",
            method="GET",
            path="/domains",
            query={"cursor": cursor, "limit": limit, "service": service},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def add_domain(
        self,
        body: DomainCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Add a custom domain.

        The domain is pending, with the two records to add at the name's DNS: a CNAME to the environment's
        target, and a TXT record proving the name is yours (keep it: renewals check it). It is checked at
        once, then on a back-off, and verified once both are seen and its CAA records allow the platform's
        authority. Anyone can add any name; the first environment whose own TXT value is seen holds it.

        Needs ``compute:manage``.
        """
        return cast("Domain", self._transport.request(
            operation="addDomain",
            method="POST",
            path="/domains",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_domain(
        self,
        domain: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Get a custom domain, with its records as last seen.

        Needs ``compute:read``.
        """
        return cast("Domain", self._transport.request(
            operation="getDomain",
            method="GET",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_domain(
        self,
        domain: str,
        body: DomainUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Name another service for a domain (or none). Its records and certificate stay as they are.

        Send its `revision` as `If-Match` to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("Domain", self._transport.request(
            operation="updateDomain",
            method="PATCH",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def remove_domain(
        self,
        domain: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Remove a custom domain. Its name is held no longer; adding it again needs no change to its records.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="removeDomain",
            method="DELETE",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def check_domain(
        self,
        domain: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Check a domain's records now, and start its automatic checks again.

        Answers with the domain as just checked; its lookups take a few seconds at most. A few checks a minute
        per domain.

        Needs ``compute:manage``.
        """
        return cast("Domain", self._transport.request(
            operation="checkDomain",
            method="POST",
            path="/domains/{}/check".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_firewall_policies(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListFirewallPoliciesResponse:
        """List firewall policies.

        Needs ``compute:read``.
        """
        return cast("ListFirewallPoliciesResponse", self._transport.request(
            operation="listFirewallPolicies",
            method="GET",
            path="/firewall-policies",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_firewall_policy(
        self,
        body: FirewallPolicyWrite,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FirewallPolicy:
        """Create firewall policy.

        Needs ``compute:manage``.
        """
        return cast("FirewallPolicy", self._transport.request(
            operation="createFirewallPolicy",
            method="POST",
            path="/firewall-policies",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_s_s_h_keys(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListSSHKeysResponse:
        """List registered SSH public keys authorized for regional sandbox SSH & SFTP access.

        Needs ``compute:read``.
        """
        return cast("ListSSHKeysResponse", self._transport.request(
            operation="listSSHKeys",
            method="GET",
            path="/ssh-keys",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_s_s_h_key(
        self,
        body: SSHKeyCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SSHKey:
        """Register an OpenSSH public key (Ed25519, ECDSA, or RSA >= 2048-bit) for sandbox SSH & SFTP access.

        Needs ``compute:manage``.
        """
        return cast("SSHKey", self._transport.request(
            operation="createSSHKey",
            method="POST",
            path="/ssh-keys",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_s_s_h_key(
        self,
        key: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Revoke a registered SSH public key by ID or name.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteSSHKey",
            method="DELETE",
            path="/ssh-keys/{}".format(_p(key)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_service_grants(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListServiceGrantsResponse:
        """List Multi-Agent Service Grants (Who -> Can -> On -> Where RBAC rules) in this environment.

        Needs ``compute:read``.
        """
        return cast("ListServiceGrantsResponse", self._transport.request(
            operation="listServiceGrants",
            method="GET",
            path="/grants",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_service_grant(
        self,
        body: ServiceGrantCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Create a Multi-Agent Service Grant (Allow or Deny rule with explicit-deny precedence).

        Needs ``compute:manage``.
        """
        return cast("ServiceGrant", self._transport.request(
            operation="createServiceGrant",
            method="POST",
            path="/grants",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def evaluate_service_grants(
        self,
        body: ServiceGrantEvaluateRequest,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrantEvaluateResponse:
        """Simulate a request against active Service Grants to see whether it is allowed or denied and which
        grant decided it.

        Needs ``compute:read``.
        """
        return cast("ServiceGrantEvaluateResponse", self._transport.request(
            operation="evaluateServiceGrants",
            method="POST",
            path="/grants/evaluate",
            query=None,
            body=body,
            body_kind="json",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_service_grant(
        self,
        grant: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Fetch one Service Grant by grt_ ID or name.

        Needs ``compute:read``.
        """
        return cast("ServiceGrant", self._transport.request(
            operation="getServiceGrant",
            method="GET",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_service_grant(
        self,
        grant: str,
        body: ServiceGrantUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Update, enable/disable, or change the scope/actions of an existing Service Grant.

        Needs ``compute:manage``.
        """
        return cast("ServiceGrant", self._transport.request(
            operation="updateServiceGrant",
            method="PATCH",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_service_grant(
        self,
        grant: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Revoke and delete a Service Grant by ID or name.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteServiceGrant",
            method="DELETE",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_regions(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRegionsResponse:
        """List available ImpulseCompute bare-metal regions, live host capacity, local NVMe pool readiness, and
        regional SSH gateway hostnames.

        Needs ``compute:read``.
        """
        return cast("ListRegionsResponse", self._transport.request(
            operation="listRegions",
            method="GET",
            path="/regions",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_volumes(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListVolumesResponse:
        """List persistent local bare-metal NVMe volumes in this environment.

        Needs ``compute:read``.
        """
        return cast("ListVolumesResponse", self._transport.request(
            operation="listVolumes",
            method="GET",
            path="/volumes",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_volume(
        self,
        body: VolumeCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Create a persistent local bare-metal NVMe ext4 volume (optionally restored from an object-storage
        snapshot in any region).

        Needs ``compute:manage``.
        """
        return cast("Volume", self._transport.request(
            operation="createVolume",
            method="POST",
            path="/volumes",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_volume(
        self,
        volume: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Fetch one persistent NVMe volume by vol_ ID or name.

        Needs ``compute:read``.
        """
        return cast("Volume", self._transport.request(
            operation="getVolume",
            method="GET",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_volume(
        self,
        volume: str,
        body: VolumeUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Extend volume capacity (GiB) or update mount_path and automated object-storage snapshot schedule.

        Needs ``compute:manage``.
        """
        return cast("Volume", self._transport.request(
            operation="updateVolume",
            method="PATCH",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_volume(
        self,
        volume: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a detached persistent NVMe volume.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteVolume",
            method="DELETE",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def attach_volume(
        self,
        volume: str,
        body: VolumeAttach,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Attach a local NVMe persistent volume exclusively to a worker or sandbox at mount_path (/dev/vdc ->
        /data).

        Needs ``compute:manage``.
        """
        return cast("Volume", self._transport.request(
            operation="attachVolume",
            method="POST",
            path="/volumes/{}/actions/attach".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def detach_volume(
        self,
        volume: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Detach a persistent NVMe volume from its currently attached workload.

        Needs ``compute:manage``.
        """
        return cast("Volume", self._transport.request(
            operation="detachVolume",
            method="POST",
            path="/volumes/{}/actions/detach".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_volume_snapshots(
        self,
        volume: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListVolumeSnapshotsResponse:
        """List point-in-time object-storage snapshots for a volume.

        Needs ``compute:read``.
        """
        return cast("ListVolumeSnapshotsResponse", self._transport.request(
            operation="listVolumeSnapshots",
            method="GET",
            path="/volumes/{}/snapshots".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_volume_snapshot(
        self,
        volume: str,
        body: Optional[VolumeSnapshotCreate] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> VolumeSnapshot:
        """Capture an on-demand object-storage snapshot of a local NVMe volume for backup or cross-region
        restore.

        Needs ``compute:manage``.
        """
        return cast("VolumeSnapshot", self._transport.request(
            operation="createVolumeSnapshot",
            method="POST",
            path="/volumes/{}/snapshots".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_volume_snapshot(
        self,
        volume: str,
        snapshot: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a volume snapshot by vsn_ ID or name.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteVolumeSnapshot",
            method="DELETE",
            path="/volumes/{}/snapshots/{}".format(_p(volume), _p(snapshot)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_runner_pools(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRunnerPoolsResponse:
        """List ephemeral Firecracker CI runner pools in the environment.

        Needs ``compute:read``.
        """
        return cast("ListRunnerPoolsResponse", self._transport.request(
            operation="listRunnerPools",
            method="GET",
            path="/runners/pools",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_runner_pool(
        self,
        body: CIRunnerPoolCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Create an ephemeral Firecracker CI runner pool and generate its HMAC webhook secret.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", self._transport.request(
            operation="createRunnerPool",
            method="POST",
            path="/runners/pools",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_runner_pool(
        self,
        pool: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Get one CI runner pool by ID (rnp_...) or name.

        Needs ``compute:read``.
        """
        return cast("CIRunnerPool", self._transport.request(
            operation="getRunnerPool",
            method="GET",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_runner_pool(
        self,
        pool: str,
        body: CIRunnerPoolUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Update CI runner pool concurrency, labels, cache volume, or credentials.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", self._transport.request(
            operation="updateRunnerPool",
            method="PATCH",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_runner_pool(
        self,
        pool: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a CI runner pool and stop accepting webhook dispatches for it.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteRunnerPool",
            method="DELETE",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def rotate_runner_webhook_secret(
        self,
        pool: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Rotate a CI runner pool's HMAC-SHA256 webhook signing secret.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", self._transport.request(
            operation="rotateRunnerWebhookSecret",
            method="POST",
            path="/runners/pools/{}/actions/rotate-webhook-secret".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_runner_jobs(
        self,
        *,
        pool: Optional[str] = None,
        state: Optional[Literal["queued", "booting", "running", "succeeded", "failed", "cancelled", "timed_out", "rejected"]] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRunnerJobsResponse:
        """List recent ephemeral Firecracker CI runner jobs.

        Needs ``compute:read``.
        """
        return cast("ListRunnerJobsResponse", self._transport.request(
            operation="listRunnerJobs",
            method="GET",
            path="/runners/jobs",
            query={"pool": pool, "state": state, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def cancel_runner_job(
        self,
        job: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerJob:
        """Cancel an active CI runner job and immediately destroy its ephemeral Firecracker microVM.

        Needs ``compute:deploy``.
        """
        return cast("CIRunnerJob", self._transport.request(
            operation="cancelRunnerJob",
            method="POST",
            path="/runners/jobs/{}/actions/cancel".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_runner_savings(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerSavings:
        """Current UTC month CI runner usage, normalized 4-vCPU minutes, and estimated GitHub Actions cost saved.

        Needs ``compute:read``.
        """
        return cast("CIRunnerSavings", self._transport.request(
            operation="getRunnerSavings",
            method="GET",
            path="/runners/savings",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def replace_firewall_policy(
        self,
        policy: str,
        body: FirewallPolicyWrite,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FirewallPolicy:
        """Replace firewall policy.

        Needs ``compute:manage``.
        """
        return cast("FirewallPolicy", self._transport.request(
            operation="replaceFirewallPolicy",
            method="PUT",
            path="/firewall-policies/{}".format(_p(policy)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def delete_firewall_policy(
        self,
        policy: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete firewall policy.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="deleteFirewallPolicy",
            method="DELETE",
            path="/firewall-policies/{}".format(_p(policy)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def get_operation(
        self,
        operation: OperationId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Get operation.

        Needs ``compute:read``.
        """
        return cast("Operation", self._transport.request(
            operation="getOperation",
            method="GET",
            path="/operations/{}".format(_p(operation)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="operation",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def stream_logs(
        self,
        *,
        workload: str,
        since: Optional[str] = None,
        q: Optional[str] = None,
        follow: Optional[bool] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Workload logs (stdout/stderr). SSE when `follow=true`, otherwise a bounded page.

        The response is streamed: read it, then close it.

        Needs ``compute:read``.
        """
        return cast("httpx.Response", self._transport.request(
            operation="streamLogs",
            method="GET",
            path="/logs",
            query={"workload": workload, "since": since, "q": q, "follow": follow, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_usage(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Usage:
        """Get usage.

        Needs ``compute:read``.
        """
        return cast("Usage", self._transport.request(
            operation="getUsage",
            method="GET",
            path="/usage",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_alerts(
        self,
        *,
        state: Optional[Literal["open", "resolved"]] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertPage:
        """The environment's alerts, newest first, with its feed's head.

        An alert is opened when a budget passes 80% or 100% of the plan's, tracing pauses for the day, the
        disk passes 80% or 100% of the plan's, a service is held at the plan's capacity, a wake or a
        background run is refused at it, a custom domain needs attention, or a service runs packages with
        known vulnerabilities; it changes as its level or threshold moves (or a vulnerability alert's
        advisories do), and resolves with a reason. Take this snapshot, then follow GET /alert-events from its
        feed_cursor: nothing is missed.

        Needs ``compute:read``.
        """
        return cast("AlertPage", self._transport.request(
            operation="listAlerts",
            method="GET",
            path="/alerts",
            query={"state": state, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_alert(
        self,
        alert: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Alert:
        """One alert, at its latest revision.

        Needs ``compute:read``.
        """
        return cast("Alert", self._transport.request(
            operation="getAlert",
            method="GET",
            path="/alerts/{}".format(_p(alert)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_alert_events(
        self,
        *,
        after: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertEventPage:
        """The environment's alert events, oldest first, after a cursor.

        Each alert's every revision is an event (alert.opened, alert.changed, alert.resolved), in the order
        they were recorded; a feed.gap event says the day's events passed what the feed keeps: it records
        nothing more until its gap.resumes_at (the next UTC day), when a reader reads GET /alerts again. With
        no cursor, the feed starts at its head. Follow next_cursor: a cursor the feed no longer keeps answers
        410 cursor_expired. Events are kept 30 days; each carries its alert's revision, for a reader to order
        by.

        Needs ``compute:read``.
        """
        return cast("AlertEventPage", self._transport.request(
            operation="listAlertEvents",
            method="GET",
            path="/alert-events",
            query={"after": after, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_alert_webhooks(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhookList:
        """The environment's alert webhooks, oldest first.

        A key with compute:read sees each URL's scheme and host; one with compute:manage, the whole URL.

        Needs ``compute:read``.
        """
        return cast("AlertWebhookList", self._transport.request(
            operation="listAlertWebhooks",
            method="GET",
            path="/alerts/webhooks",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def add_alert_webhook(
        self,
        body: AlertWebhookCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Add a webhook for the environment's alerts (up to 5, each URL once).

        It is made waiting for its verification and answered with its signing secret, shown this once (a retry
        of the request answers secret_already_issued). Verify it with POST /alerts/webhooks/{webhook}/verify:
        until its receiver echoes the challenge it receives nothing else. Events from its making are kept for
        it and delivered once it is active, within the day; one never verified is removed after a day. Every
        delivery is signed as Standard Webhooks sign (webhook-id, webhook-timestamp, webhook-signature),
        afresh at each attempt: verify the signature, and never allowlist the addresses deliveries come from,
        which every environment's share.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", self._transport.request(
            operation="addAlertWebhook",
            method="POST",
            path="/alerts/webhooks",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def update_alert_webhook(
        self,
        webhook: str,
        body: AlertWebhookUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Change a webhook's URL or filter, or pause or resume it.

        A changed URL is verified again (POST .../verify) before it replaces the old one, which is served
        meanwhile; a webhook never verified takes it at once, and its own URL cancels a change waiting.
        Resuming sends what waits, from its oldest delivery still within the day. Send its revision as
        If-Match to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", self._transport.request(
            operation="updateAlertWebhook",
            method="PATCH",
            path="/alerts/webhooks/{}".format(_p(webhook)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def remove_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Remove a webhook, its secrets and what waits for it.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="removeAlertWebhook",
            method="DELETE",
            path="/alerts/webhooks/{}".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def verify_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Send the webhook a signed challenge; echoed, its URL (or its changed one) is verified and it is
        active.

        The receiver is sent {"type": "webhook.challenge", "challenge": "...", "webhook": "whk_..."}, signed
        like every delivery, and answers 200, application/json, with {"challenge": "the same value"}. One not
        echoed answers 422 webhook_unverified, saying coarsely why, and records nothing. Challenges and tests
        take turns: one at a time and 6 a minute an environment (429 rate_limited past them). A webhook its
        owner paused stays paused once verified.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", self._transport.request(
            operation="verifyAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/verify".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def rotate_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Stage a new signing secret, shown this once; both secrets sign each delivery until it is activated.

        Give the receiver the new secret, then activate it (POST .../activate-secret); seven days on it is
        activated on its own. A retry of the request answers secret_already_issued; rotating again replaces a
        secret staged.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", self._transport.request(
            operation="rotateAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/rotate".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def activate_alert_webhook_secret(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Make the staged secret the webhook's own; the old one signs nothing more.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", self._transport.request(
            operation="activateAlertWebhookSecret",
            method="POST",
            path="/alerts/webhooks/{}/activate-secret".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def test_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhookTest:
        """Send a verified webhook a signed test event (webhook.test), outside the feed.

        Sent to its verified URL, under the challenges' turns and budget. A retry of the request is answered
        the first's outcome, and sends nothing.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhookTest", self._transport.request(
            operation="testAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/test".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_service_source(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SourceConfig:
        """How this service is deployed from git (Impulse remote or connected GitHub repo), its deploy branch and
        root.

        Needs ``compute:read``.
        """
        return cast("SourceConfig", self._transport.request(
            operation="getServiceSource",
            method="GET",
            path="/services/{}/source".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def set_service_source(
        self,
        service: str,
        body: SourceConfigWrite,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SourceConfig:
        """Choose the git source for this service (git_push remote or a connected GitHub repository).

        Needs ``compute:manage``.
        """
        return cast("SourceConfig", self._transport.request(
            operation="setServiceSource",
            method="PUT",
            path="/services/{}/source".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def create_github_install_link(
        self,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CreateGithubInstallLinkResponse:
        """Get a one-time link that installs the Impulse GitHub App and binds the installation to this
        environment.

        Needs ``compute:manage``.
        """
        return cast("CreateGithubInstallLinkResponse", self._transport.request(
            operation="createGithubInstallLink",
            method="POST",
            path="/github/install-link",
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_github_installations(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListGithubInstallationsResponse:
        """GitHub App installations bound to this environment.

        Needs ``compute:read``.
        """
        return cast("ListGithubInstallationsResponse", self._transport.request(
            operation="listGithubInstallations",
            method="GET",
            path="/github/installations",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def unbind_github_installation(
        self,
        installation: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unbind a GitHub App installation from this environment. Services connected through it deploy no more
        until a bound installation reads their repository again.

        `204`, and again for one not bound.

        Needs ``compute:manage``.
        """
        self._transport.request(
            operation="unbindGithubInstallation",
            method="DELETE",
            path="/github/installations/{}".format(_p(installation)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    def list_github_repositories(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListGithubRepositoriesResponse:
        """Repositories this environment's bindings grant (for the connect picker): those the installer who
        confirmed each binding reaches through it.

        Needs ``compute:read``.
        """
        return cast("ListGithubRepositoriesResponse", self._transport.request(
            operation="listGithubRepositories",
            method="GET",
            path="/github/repositories",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_preview_deployments(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> PreviewPage:
        """Preview deployments for open pull requests on the connected GitHub repository.

        The service's previews of its repository's open pull requests, by number: each judged, or with a
        preview made. Turned on with the source's previews.

        Needs ``compute:read``.
        """
        return cast("PreviewPage", self._transport.request(
            operation="listPreviewDeployments",
            method="GET",
            path="/services/{}/previews".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def destroy_preview_deployment(
        self,
        service: str,
        pull_request: int,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Destroy a preview before its pull request closes.

        Removes the preview until the pull request's next push, which makes it again. 404 when the pull
        request has no preview made.

        Needs ``compute:deploy``.
        """
        return cast("Operation", self._transport.request(
            operation="destroyPreviewDeployment",
            method="DELETE",
            path="/services/{}/previews/{}".format(_p(service), _p(pull_request)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_service_vulnerabilities(
        self,
        service: str,
        *,
        deployment: Optional[str] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> VulnerabilityPage:
        """The known vulnerabilities in the packages a service's deployment runs, newest first.

        Each build lists the packages of the image it made (its SBOM): the operating system's (Debian,
        Alpine), the npm packages installed or locked (package-lock, pnpm, yarn and Deno lockfiles), and the
        Go modules of Go executables. Each package is matched against published advisories (OSV, which carries
        GitHub's, Go's, Debian's and Alpine's) when the build ends and again whenever a new or changed
        advisory names it; each match is one item. With no deployment named, the deployment the service runs
        is read. An empty list is as good as its sbom.state (a partial SBOM's notes say what was not read;
        unavailable: nothing was) and its advisories_updated_at. A cursor pages within the deployment its
        first page read. A service whose vulnerabilities alert raises the vulnerability alert (GET /alerts).

        Needs ``compute:read``.
        """
        return cast("VulnerabilityPage", self._transport.request(
            operation="listServiceVulnerabilities",
            method="GET",
            path="/services/{}/vulnerabilities".format(_p(service)),
            query={"deployment": deployment, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def search_traces(
        self,
        *,
        workload: Optional[str] = None,
        since: Optional[str] = None,
        min_duration_ms: Optional[int] = None,
        status: Optional[Literal["ok", "error"]] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SearchTracesResponse:
        """Search the environment's traces of the last seven days, newest first.

        Traces' summaries, newest first by when Impulse first took one of their spans. Workloads send
        OpenTelemetry spans (OTLP over HTTP) to their host, as the variables Impulse sets at their start tell
        them; traces are kept seven days. A filter that matches few traces may answer a page shorter than
        `limit`, even an empty one, with a `next_cursor` to go on from where it stopped: the list ends at a
        page whose `next_cursor` is null.

        Needs ``compute:read``.
        """
        return cast("SearchTracesResponse", self._transport.request(
            operation="searchTraces",
            method="GET",
            path="/traces",
            query={"workload": workload, "since": since, "min_duration_ms": min_duration_ms, "status": status, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_trace(
        self,
        trace_id: str,
        *,
        format: Optional[Literal["otlp"]] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Union[Trace, OtlpTracesData]:
        """One trace with its spans.

        The trace's summary and its spans, by start: at most 2,000 spans and 8 MiB of span data, past 131,072
        attribute values (each element of an array or a list counted) the rest of the spans without their
        attributes, events and links; `truncated` when spans were left out or cut as they were kept or as they
        are read here. With `format=otlp`, the spans as OpenTelemetry's JSON (a `TracesData`, every resource
        and scope as it was kept), for tools that read it; the header `Impulse-Trace-Truncated` then says
        whether spans were left out. Only this environment's spans are read: another environment's spans of
        the same trace ID are never among them.

        Needs ``compute:read``.
        """
        return cast("Union[Trace, OtlpTracesData]", self._transport.request(
            operation="getTrace",
            method="GET",
            path="/traces/{}".format(_p(trace_id)),
            query={"format": format},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def get_tracing(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Tracing:
        """Whether the environment keeps its workloads' traces, at what sample ratio, where it exports them, and
        today's use.

        Needs ``compute:read``.
        """
        return cast("Tracing", self._transport.request(
            operation="getTracing",
            method="GET",
            path="/observability/tracing",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def set_tracing(
        self,
        body: TracingChange,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Tracing:
        """Turn tracing on or off, set its sample ratio, or export its traces to a collector of the customer's
        own.

        Each member left out is as it is. Off stops keeping running workloads' spans at once. On, or a new
        ratio, reaches each workload as it next starts (a restart or a deployment): `state.awaiting_restart`
        counts the running instances that started while tracing was off. An export sends every span kept from
        then on to the collector, as it is kept (redacted, within the day's units), within a minute or so, at
        least once (a batch may be sent again after the export is set again mid-request, or the server
        restarts). Set, it is sent a test export of no spans with its headers, and refused (`invalid_params`
        at `export.endpoint`: `unreachable`, or `refused` with the collector's status; `too_large` at
        `export.headers`) unless the collector takes it; an environment's exports are tested at most 6 times
        in a clock minute, and a test while another is under way may be refused (`rate_limited`). A 413 halves
        a batch, and later batches are no larger until the export is set again. Set again (after a stop, or to
        change it), it sends again from where it stopped, up to an hour back; null removes it. A suspended
        environment can turn tracing off and remove its export, neither turn tracing on nor set an export.

        Needs ``compute:manage``.
        """
        return cast("Tracing", self._transport.request(
            operation="setTracing",
            method="PUT",
            path="/observability/tracing",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    def list_audit_events(
        self,
        *,
        since: Optional[str] = None,
        actor: Optional[str] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListAuditEventsResponse:
        """Every mutation in this environment, by key, actor, request ID and outcome (newest first).

        Needs ``compute:read``.
        """
        return cast("ListAuditEventsResponse", self._transport.request(
            operation="listAuditEvents",
            method="GET",
            path="/audit-events",
            query={"since": since, "actor": actor, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))


def _p(value: Any) -> str:
    """A path parameter, escaped."""
    from urllib.parse import quote

    return quote(str(value), safe="")


class AsyncApi:
    """The Compute API's operations, one method each: what the SDK's helpers are built on."""

    def __init__(self, transport: AsyncTransport) -> None:
        self._transport = transport

    async def get_environment(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Environment:
        """The calling key's environment, plan limits and current usage.

        Needs ``compute:read``.
        """
        return cast("Environment", await self._transport.request(
            operation="getEnvironment",
            method="GET",
            path="/environment",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_upload(
        self,
        body: CreateUploadRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Upload:
        """Reserve a source upload and receive a single-use presigned PUT URL.

        Needs ``compute:deploy``.
        """
        return cast("Upload", await self._transport.request(
            operation="createUpload",
            method="POST",
            path="/uploads",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_services(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServicePage:
        """List services.

        Needs ``compute:read``.
        """
        return cast("ServicePage", await self._transport.request(
            operation="listServices",
            method="GET",
            path="/services",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_service(
        self,
        body: ServiceCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Service:
        """Create a service (an HTTP workload or a function service). Deploy separately.

        Needs ``compute:manage``.
        """
        return cast("Service", await self._transport.request(
            operation="createService",
            method="POST",
            path="/services",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_service(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Service:
        """Get service.

        Needs ``compute:read``.
        """
        return cast("Service", await self._transport.request(
            operation="getService",
            method="GET",
            path="/services/{}".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_service(
        self,
        service: str,
        body: ServiceUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Update scaling, idle behaviour, health check, bindings or firewall policy. Name and kind are
        immutable.

        Needs ``compute:manage``.
        """
        return cast("Operation", await self._transport.request(
            operation="updateService",
            method="PATCH",
            path="/services/{}".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_service(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Delete service.

        Needs ``compute:manage``.
        """
        return cast("Operation", await self._transport.request(
            operation="deleteService",
            method="DELETE",
            path="/services/{}".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def restart_service(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Restart service.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="restartService",
            method="POST",
            path="/services/{}/actions/restart".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_deployments(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> DeploymentPage:
        """List deployments.

        Needs ``compute:read``.
        """
        return cast("DeploymentPage", await self._transport.request(
            operation="listDeployments",
            method="GET",
            path="/services/{}/deployments".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_deployment(
        self,
        service: str,
        body: DeploymentCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build (if needed) and roll out a new deployment, with health-gated automatic rollback.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="createDeployment",
            method="POST",
            path="/services/{}/deployments".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_deployment(
        self,
        service: str,
        deployment: DeploymentId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Deployment:
        """Get deployment.

        Needs ``compute:read``.
        """
        return cast("Deployment", await self._transport.request(
            operation="getDeployment",
            method="GET",
            path="/services/{}/deployments/{}".format(_p(service), _p(deployment)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def activate_deployment(
        self,
        service: str,
        deployment: DeploymentId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Roll back (or forward) to an existing deployment.

        Its instances take the service's firewall policy as it is now. Refused with 409 quota_exceeded when
        that policy is an allowlist without room for the deployment's bindings' egress grants, each binding
        counted at its most.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="activateDeployment",
            method="POST",
            path="/services/{}/deployments/{}/actions/activate".format(_p(service), _p(deployment)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def stream_build_logs(
        self,
        build: BuildId,
        *,
        follow: Optional[bool] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Stream build logs.

        The response is streamed: read it, then close it.

        Needs ``compute:read``.
        """
        return cast("httpx.Response", await self._transport.request(
            operation="streamBuildLogs",
            method="GET",
            path="/builds/{}/logs".format(_p(build)),
            query={"follow": follow, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_jobs(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobPage:
        """List jobs.

        Needs ``compute:read``.
        """
        return cast("JobPage", await self._transport.request(
            operation="listJobs",
            method="GET",
            path="/jobs",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_job(
        self,
        body: JobCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Create a job, and build its first version from its source.

        Needs ``compute:manage``.
        """
        return cast("Job", await self._transport.request(
            operation="createJob",
            method="POST",
            path="/jobs",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_job(
        self,
        job: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Get job.

        Needs ``compute:read``.
        """
        return cast("Job", await self._transport.request(
            operation="getJob",
            method="GET",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_job(
        self,
        job: str,
        body: JobUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Job:
        """Change a job's runtime, limits or firewall policy; its next run takes them. Name and versions are
        changed elsewhere.

        Needs ``compute:manage``.
        """
        return cast("Job", await self._transport.request(
            operation="updateJob",
            method="PATCH",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_job(
        self,
        job: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Delete job.

        Needs ``compute:manage``.
        """
        return cast("Operation", await self._transport.request(
            operation="deleteJob",
            method="DELETE",
            path="/jobs/{}".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_job_versions(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobVersionPage:
        """List a job's versions, newest first.

        Needs ``compute:read``.
        """
        return cast("JobVersionPage", await self._transport.request(
            operation="listJobVersions",
            method="GET",
            path="/jobs/{}/versions".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_job_version(
        self,
        job: str,
        body: JobVersionCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build a new version of the job from a source; once built, its runs start from it.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="createJobVersion",
            method="POST",
            path="/jobs/{}/versions".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_job_version(
        self,
        job: str,
        version: JobVersionId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobVersion:
        """Get a version of the job.

        Needs ``compute:read``.
        """
        return cast("JobVersion", await self._transport.request(
            operation="getJobVersion",
            method="GET",
            path="/jobs/{}/versions/{}".format(_p(job), _p(version)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_job_runs(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobRunPage:
        """List a job's runs, newest first (each kept 30 days after it ends).

        Needs ``compute:read``.
        """
        return cast("JobRunPage", await self._transport.request(
            operation="listJobRuns",
            method="GET",
            path="/jobs/{}/runs".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def start_job_run(
        self,
        job: str,
        body: Optional[JobRunStart] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Start a run of the job's current version.

        The run's first attempt is admitted against the environment's awake capacity as it starts: over it,
        the start is refused (`429 quota_exceeded`) and nothing waits for room. The operation's resource is
        the run; it settles when the run ends. A job should be safe to run again: a run whose attempt the
        platform loses is made again.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="startJobRun",
            method="POST",
            path="/jobs/{}/runs".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_job_run(
        self,
        job: str,
        run: JobRunId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> JobRun:
        """Get a run of the job.

        Needs ``compute:read``.
        """
        return cast("JobRun", await self._transport.request(
            operation="getJobRun",
            method="GET",
            path="/jobs/{}/runs/{}".format(_p(job), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def cancel_job_run(
        self,
        job: str,
        run: JobRunId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Cancel a run. Its attempt's workload is stopped and the run ends cancelled; a run that has ended is
        left as it is.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="cancelJobRun",
            method="POST",
            path="/jobs/{}/runs/{}/actions/cancel".format(_p(job), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_schedules(
        self,
        job: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SchedulePage:
        """List the job's schedules, newest first.

        Needs ``compute:read``.
        """
        return cast("SchedulePage", await self._transport.request(
            operation="listSchedules",
            method="GET",
            path="/jobs/{}/schedules".format(_p(job)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_schedule(
        self,
        job: str,
        body: ScheduleCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Create a schedule that starts a run of the job at each tick of its cron.

        A tick starts a run of the job's current version, as a run's start does (its arguments and variables
        its job's and its environment's), or is skipped, with the reason kept on the schedule: while a run the
        schedule started has not ended and its overlap is `forbid`; while the environment is suspended; before
        the job has a version; over the plan's awake capacity (nothing waits for room). A tick fires within a
        few seconds of its minute. Ticks missed while the service was unavailable are fired as one when it is
        back, if the last of them is less than an hour late. The environment's plan bounds its schedules
        across its jobs (`schedules`).

        Needs ``compute:manage``.
        """
        return cast("Schedule", await self._transport.request(
            operation="createSchedule",
            method="POST",
            path="/jobs/{}/schedules".format(_p(job)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Get a schedule of the job.

        Needs ``compute:read``.
        """
        return cast("Schedule", await self._transport.request(
            operation="getSchedule",
            method="GET",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        body: ScheduleUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Schedule:
        """Change a schedule's cron, overlap or whether it ticks.

        A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. Its runs
        under way are left as they are. Send its `revision` as `If-Match` to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("Schedule", await self._transport.request(
            operation="updateSchedule",
            method="PATCH",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_schedule(
        self,
        job: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a schedule. It ticks no more; the runs it started go on to their end.

        `204`, and again for one deleted already.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteSchedule",
            method="DELETE",
            path="/jobs/{}/schedules/{}".format(_p(job), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_function_schedules(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedulePage:
        """List the function service's schedules, newest first.

        Needs ``compute:read``.
        """
        return cast("FunctionSchedulePage", await self._transport.request(
            operation="listFunctionSchedules",
            method="GET",
            path="/services/{}/schedules".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_function_schedule(
        self,
        service: str,
        body: FunctionScheduleCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Create a schedule that calls one of the function service's functions at each tick of its cron.

        A tick makes a run of the function: a call of `POST /{function}` with the schedule's body (`{}` when
        it has none) and `Content-Type: application/json`, made by the platform, at most once. The call
        carries `X-Impulse-Schedule` (the schedule's ID), which only the platform sets, and no credential: no
        `Authorization` and no `apikey`, whether or not the function verifies its callers. A function that
        reads its caller's `Authorization` finds none; use the service-role key its auth binding gives. A tick
        is skipped, with the reason kept on the schedule: while a run it made has not ended and its overlap is
        `forbid` (with `allow`, while ten have not); while the environment is suspended; while the service's
        active deployment serves no function of that name. A tick fires within a few seconds of its minute;
        ticks missed while the platform was unavailable are fired as one when it is back, if the last of them
        is less than an hour late. An environment has a few calls open at once at most: a run waits its turn,
        and one not called within an hour of its tick is lost. Only a function service takes schedules (`409`
        `capability_unavailable` otherwise), and only a function its active deployment serves (any valid name
        before its first deployment). The environment's plan bounds its schedules across its jobs and its
        functions (`schedules`). A retry with the same `Idempotency-Key` whose body differs only in whitespace
        is the same request.

        Needs ``compute:manage``.
        """
        return cast("FunctionSchedule", await self._transport.request(
            operation="createFunctionSchedule",
            method="POST",
            path="/services/{}/schedules".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Get a schedule of the function service.

        Needs ``compute:read``.
        """
        return cast("FunctionSchedule", await self._transport.request(
            operation="getFunctionSchedule",
            method="GET",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        body: FunctionScheduleUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionSchedule:
        """Change a function's schedule's function, cron, overlap, body or whether it ticks.

        A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. A new
        function must be one the service's active deployment serves. A new body is what its next calls send
        (`null`: none). Its runs under way are left as they are. Send its `revision` as `If-Match` to change
        it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("FunctionSchedule", await self._transport.request(
            operation="updateFunctionSchedule",
            method="PATCH",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a function's schedule. It ticks no more; the runs it made go on to their end.

        `204`, and again for one deleted already. Deleting the service deletes its schedules.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteFunctionSchedule",
            method="DELETE",
            path="/services/{}/schedules/{}".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_function_runs(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRunPage:
        """List the schedule's function runs, newest first.

        A run is kept for 30 days after it ends, and stays readable here when its schedule is deleted.

        Needs ``compute:read``.
        """
        return cast("FunctionRunPage", await self._transport.request(
            operation="listFunctionRuns",
            method="GET",
            path="/services/{}/schedules/{}/runs".format(_p(service), _p(schedule)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_function_run(
        self,
        service: str,
        schedule: ScheduleId,
        run: FunctionRunId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRun:
        """Get a run of the schedule.

        Needs ``compute:read``.
        """
        return cast("FunctionRun", await self._transport.request(
            operation="getFunctionRun",
            method="GET",
            path="/services/{}/schedules/{}/runs/{}".format(_p(service), _p(schedule), _p(run)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def trigger_function_schedule(
        self,
        service: str,
        schedule: ScheduleId,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FunctionRun:
        """Trigger a function schedule immediately.

        Needs ``compute:deploy``.
        """
        return cast("FunctionRun", await self._transport.request(
            operation="triggerFunctionSchedule",
            method="POST",
            path="/services/{}/schedules/{}/trigger".format(_p(service), _p(schedule)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_service_slots(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Inspect production and staging deployment slots for a service.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", await self._transport.request(
            operation="getServiceSlots",
            method="GET",
            path="/services/{}/slots".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Update ImpulseID protection settings for staging and preview URLs.

        Needs ``compute:manage``.
        """
        return cast("Dict[str, Any]", await self._transport.request(
            operation="updateStagingSlot",
            method="PATCH",
            path="/services/{}/slots/staging".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def clear_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Clear the service's staging slot and retire its staging instances.

        Needs ``compute:deploy``.
        """
        await self._transport.request(
            operation="clearStagingSlot",
            method="DELETE",
            path="/services/{}/slots/staging".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def promote_staging_slot(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Promote the staging slot's built image to production (all-at-once, canary split, or swap).

        Needs ``compute:deploy``.
        """
        await self._transport.request(
            operation="promoteStagingSlot",
            method="POST",
            path="/services/{}/slots/staging/promote".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def set_service_canary(
        self,
        service: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Start, adjust, promote (100), or abort (0) a manual canary traffic split.

        Needs ``compute:deploy``.
        """
        await self._transport.request(
            operation="setServiceCanary",
            method="POST",
            path="/services/{}/canary".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def get_service_metrics(
        self,
        service: str,
        *,
        range: Optional[Literal["30m", "1h", "6h", "24h", "7d", "30d"]] = None,
        slot: Optional[Literal["all", "production", "staging"]] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Get per-service request volume, error rates, latency percentiles, cold starts, and deploy markers.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", await self._transport.request(
            operation="getServiceMetrics",
            method="GET",
            path="/services/{}/metrics".format(_p(service)),
            query={"range": range, "slot": slot},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_service_issues(
        self,
        service: str,
        *,
        state: Optional[Literal["active", "resolved", "ignored", "all"]] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """List grouped 5xx, upstream, and crash issues for a service.

        Needs ``compute:read``.
        """
        return cast("Dict[str, Any]", await self._transport.request(
            operation="listServiceIssues",
            method="GET",
            path="/services/{}/issues".format(_p(service)),
            query={"state": state, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_service_issue(
        self,
        service: str,
        issue: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Dict[str, Any]:
        """Resolve, reopen, or ignore a grouped service issue.

        Needs ``compute:manage``.
        """
        return cast("Dict[str, Any]", await self._transport.request(
            operation="updateServiceIssue",
            method="PATCH",
            path="/services/{}/issues/{}".format(_p(service), _p(issue)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_sandboxes(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        label: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxPage:
        """List sandboxes.

        Needs ``compute:read``.
        """
        return cast("SandboxPage", await self._transport.request(
            operation="listSandboxes",
            method="GET",
            path="/sandboxes",
            query={"cursor": cursor, "limit": limit, "label": label},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_sandbox(
        self,
        body: SandboxCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Create a sandbox from a template (a snapshot restore, not a cold boot). Returns when ready.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="createSandbox",
            method="POST",
            path="/sandboxes",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_sandbox(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Get sandbox.

        Needs ``compute:read``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="getSandbox",
            method="GET",
            path="/sandboxes/{}".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def destroy_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Destroy sandbox.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="destroySandbox",
            method="DELETE",
            path="/sandboxes/{}".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def suspend_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Snapshot memory + disk and release the sandbox's RAM. State is retained on its host until TTL.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="suspendSandbox",
            method="POST",
            path="/sandboxes/{}/actions/suspend".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def resume_sandbox(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Resume sandbox.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="resumeSandbox",
            method="POST",
            path="/sandboxes/{}/actions/resume".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def extend_sandbox(
        self,
        sandbox: str,
        body: SandboxExtend,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Make the sandbox expire its TTL from now, within its plan's maximum lifetime from its creation.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="extendSandbox",
            method="POST",
            path="/sandboxes/{}/actions/extend".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def fork_sandbox(
        self,
        sandbox: str,
        body: Optional[SandboxFork] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Create a copy-on-write fork of a sandbox (from an existing checkpoint or an automatic live snapshot).

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="forkSandbox",
            method="POST",
            path="/sandboxes/{}/actions/fork".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_sandbox_checkpoints(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListSandboxCheckpointsResponse:
        """List named checkpoints for a sandbox, newest first.

        Needs ``compute:read``.
        """
        return cast("ListSandboxCheckpointsResponse", await self._transport.request(
            operation="listSandboxCheckpoints",
            method="GET",
            path="/sandboxes/{}/checkpoints".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_sandbox_checkpoint(
        self,
        sandbox: str,
        body: Optional[SandboxCheckpointCreate] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxCheckpoint:
        """Capture a named copy-on-write checkpoint of a running or suspended sandbox.

        Needs ``compute:sandbox``.
        """
        return cast("SandboxCheckpoint", await self._transport.request(
            operation="createSandboxCheckpoint",
            method="POST",
            path="/sandboxes/{}/checkpoints".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SandboxCheckpoint:
        """Get a sandbox checkpoint by ID or name.

        Needs ``compute:read``.
        """
        return cast("SandboxCheckpoint", await self._transport.request(
            operation="getSandboxCheckpoint",
            method="GET",
            path="/sandboxes/{}/checkpoints/{}".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a sandbox checkpoint and reclaim disk space.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="deleteSandboxCheckpoint",
            method="DELETE",
            path="/sandboxes/{}/checkpoints/{}".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def restore_sandbox_checkpoint(
        self,
        sandbox: str,
        checkpoint: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Instantly restore a sandbox in-place to a named checkpoint (disk + Firecracker memory snapshot).

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="restoreSandboxCheckpoint",
            method="POST",
            path="/sandboxes/{}/checkpoints/{}/actions/restore".format(_p(sandbox), _p(checkpoint)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def replace_sandbox_act_as(
        self,
        sandbox: str,
        body: SandboxActAsReplace,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Give a sandbox made with act_as another access token for its user.

        The token is checked as a create's is (422 act_as_refused when it is refused, 503 when the Auth
        service does not answer), and must be for the auth binding and the user the sandbox was made with. The
        sandbox's host then serves it in place of the one before, within seconds; a copy of that one a process
        made stays valid until its own end. The token it is served already, handed in again, changes nothing.
        A sandbox holds at most 16 tokens that have not ended: another is refused (429 rate_limited) until one
        ends. A sandbox made without act_as takes none (409 lifecycle_conflict): what a sandbox acts as is
        fixed when it is made. When replacements cross, the last to be accepted is served.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="replaceSandboxActAs",
            method="PUT",
            path="/sandboxes/{}/act_as".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def drop_sandbox_act_as(
        self,
        sandbox: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Sandbox:
        """Stop serving a sandbox's act_as token.

        Within seconds the sandbox's host serves no token. The sandbox keeps its auth binding and user, so
        replaceSandboxActAs can give it a token again. A copy a process made stays valid until the token's own
        end.

        Needs ``compute:sandbox``.
        """
        return cast("Sandbox", await self._transport.request(
            operation="dropSandboxActAs",
            method="DELETE",
            path="/sandboxes/{}/act_as".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def start_exec(
        self,
        sandbox: str,
        body: ExecCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecSession:
        """Start a command in the sandbox (it runs in the sandbox's guest, never on its host).

        Runs as the sandbox's default user unless `user` names another, in the user's home unless `cwd` names
        a directory. A suspended sandbox is resumed first, admitted as a resume (`429` at the plan's caps).
        With `wait: true`, the call returns once the command ends (its `timeout_seconds` bounds it), with up
        to 1 MiB of each stream; that output is then read, so a retry of the start returns the exec without
        it. Wherever a command's output is returned (here, `streamExecOutput` and `attachExec`, each to a key
        with `compute:sandbox` only), each secret value the sandbox was given (but one of fewer than 4 bytes,
        not counting its trailing line ends) shows as `[redacted]`, wherever records cut it; a value whose
        start was returned before its end was written shows only its end as `[redacted]` (a start that waits
        holds its output until the command ends), and one that ends more than half of the read that returned
        its start past the start of the record it begins in (by records or by bytes: a read holds at most
        2,048 records or 512 KiB, and one cut short by bytes more than 448 KiB), or cut by missed output (a
        `gap`, output the sandbox no longer holds before where a stream resumes, or the timeout of a start
        that waits), may show in part. While one of the sandbox's secrets cannot be read, its commands' output
        is not returned: a start that waits answers `503`, before anything runs, as an output stream and an
        attach do; so it does, to retry, while what the environment's open output holds to redact it is at its
        bound. A start that waits takes a `timeout_seconds` of at most 3600, and counts while it waits against
        the output streams and attaches an environment may have open (`429` past them). Otherwise it returns
        the exec; read it with `streamExecOutput` (SSE) or `attachExec` (WebSocket). A retry with the same
        `Idempotency-Key` returns the exec the first request started, or the problem it got.

        Needs ``compute:sandbox``.
        """
        return cast("ExecSession", await self._transport.request(
            operation="startExec",
            method="POST",
            path="/sandboxes/{}/exec".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_exec(
        self,
        sandbox: str,
        exec: ExecId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecSession:
        """Get exec. A suspended sandbox's exec is answered as it was when the sandbox slept.

        Needs ``compute:read``.
        """
        return cast("ExecSession", await self._transport.request(
            operation="getExec",
            method="GET",
            path="/sandboxes/{}/exec/{}".format(_p(sandbox), _p(exec)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def stream_exec_output(
        self,
        sandbox: str,
        exec: ExecId,
        *,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Output-only SSE stream; resumable with Last-Event-ID.

        Events: `stdout`, `stderr` or `tty` with the record's sequence number as its ID and its bytes
        base64-encoded, each secret value the sandbox was given shown as `[redacted]`, as `startExec` says;
        `gap` (`{"after_seq":n,"next_seq":m}`) when records were missed; and a last `exit` with the
        ExecSession. A stream cut short (the sandbox suspended or destroyed under it, or its guest not
        reached) ends with an `error` event, `{"code":…,"message":…}`. A stream lasts while its key does:
        once the key is revoked or expires it ends with an `error` event, `unauthenticated`. Each record is
        read once: resume after the last ID seen. A suspended sandbox is resumed first. Output streams and
        attaches open at once in an environment are bounded (`429`).

        The response is streamed: read it, then close it.

        Needs ``compute:sandbox``.
        """
        return cast("httpx.Response", await self._transport.request(
            operation="streamExecOutput",
            method="GET",
            path="/sandboxes/{}/exec/{}/output".format(_p(sandbox), _p(exec)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def write_exec_input(
        self,
        sandbox: str,
        exec: ExecId,
        body: ExecInput,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExecInputResult:
        """Write to an exec's standard input (or its terminal), and optionally close it.

        Applied once and in order, whoever writes: one write at a time, so a write may wait (up to 30 s) for
        another, and then answers `503` to send it again. `accepted` is how much of `data` the command took
        (less when it stopped reading its input for a while); write the rest again. A retry answers what its
        first attempt came to.

        Needs ``compute:sandbox``.
        """
        return cast("ExecInputResult", await self._transport.request(
            operation="writeExecInput",
            method="POST",
            path="/sandboxes/{}/exec/{}/input".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def signal_exec(
        self,
        sandbox: str,
        exec: ExecId,
        body: ExecSignal,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Send a signal to an exec's process group.

        Sent once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it while
        it is on its way.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="signalExec",
            method="POST",
            path="/sandboxes/{}/exec/{}/signal".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def resize_exec(
        self,
        sandbox: str,
        exec: ExecId,
        body: TerminalSize,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Resize an exec's terminal.

        Applied once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it
        while it is on its way.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="resizeExec",
            method="POST",
            path="/sandboxes/{}/exec/{}/resize".format(_p(sandbox), _p(exec)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def read_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Read a file.

        The file's bytes, with its length when the guest knows it (a file that says it is empty yet has bytes,
        as `/proc` files do, is streamed to its end). A file over the plan's `max_file_transfer_mb` is refused
        (`429 quota_exceeded`) before a byte is sent. The bytes are what one open of the file reads: once they
        are on their way, a file replaced meanwhile (an editor's save, a move, an upload), a read that fails,
        or a file that shrinks cuts the response off, so a client sees a broken transfer rather than a short
        file or a mix of two; retry it. A file appended to meanwhile downloads whole, up to its size when the
        download began. A suspended sandbox is resumed first. Downloads, uploads, listings and deletes open at
        once in an environment are bounded (`429`), and on the service (`503`). A refusal by the sandbox
        answers `422 invalid_params` naming `path` with the sandbox's reason: `not_found`,
        `permission_denied`, `not_a_directory` or `is_a_directory`.

        The response is streamed: read it, then close it.

        Needs ``compute:sandbox``.
        """
        return cast("httpx.Response", await self._transport.request(
            operation="readFile",
            method="GET",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def write_file(
        self,
        sandbox: str,
        body: Body,
        *,
        path: str,
        user: Optional[str] = None,
        content_digest: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Write a file.

        The body is written under a temporary name beside the file, then renamed over it, so a reader never
        sees half a file. Missing directories are made. A replaced file keeps its permission bits exactly:
        read, write and execute for its owner, group and others, not setuid, setgid or sticky (the new file
        belongs to the user who wrote it). A symlink at the path is replaced, as `mv` would, not followed. A
        directory, anything other than a regular file, or a path too long for a temporary name beside it, is
        refused. A body over the plan's `max_file_transfer_mb` is refused (`413`), before any of it is read
        when its length is given; one that stops arriving for 30 s is given up. With a `Content-Digest`
        (`sha-256`), a body that does not match it changes nothing (`422`). The temporary file is written as
        the file the upload made and no other: if something in the sandbox moves or replaces it while it is
        written, the upload is refused (`409`). A sandbox whose guest software predates these guards refuses
        uploads (`409`). Applied once per `Idempotency-Key`: a retry is answered as its first attempt came to,
        or, when that attempt changed nothing, uploads anew. A client that sends its body without waiting for
        `100 Continue` has it read before a retry is answered from the record.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="writeFile",
            method="PUT",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=body,
            body_kind="binary",
            mutation=True,
            result="empty",
            headers={"Content-Digest": content_digest},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def delete_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        recursive: Optional[bool] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a file or directory.

        A symlink is removed itself, not what it names; a directory only with `recursive`, and never `/`. A
        recursive delete runs in the sandbox to its end; one not finished within two minutes answers `503`,
        and until it ends, another recursive delete of the tree, however named (its retry included), answers
        `503` with `Retry-After`. Applied once per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="deleteFile",
            method="DELETE",
            path="/sandboxes/{}/files".format(_p(sandbox)),
            query={"path": path, "user": user, "recursive": recursive},
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_files(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListFilesResponse:
        """List a directory.

        Every entry of the directory (following the path if it is a symlink), sorted by name. Names that are
        not UTF-8 are counted in `unlisted`, not listed; a directory of more than 100,000 names is listed in
        part (`partial`). A page that fails once the listing is on its way cuts the response off.

        Needs ``compute:sandbox``.
        """
        return cast("ListFilesResponse", await self._transport.request(
            operation="listFiles",
            method="GET",
            path="/sandboxes/{}/ls".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def stat_file(
        self,
        sandbox: str,
        *,
        path: str,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FileEntry:
        """Describe a file (a symlink itself, with its target).

        Needs ``compute:sandbox``.
        """
        return cast("FileEntry", await self._transport.request(
            operation="statFile",
            method="GET",
            path="/sandboxes/{}/stat".format(_p(sandbox)),
            query={"path": path, "user": user},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def make_directory(
        self,
        sandbox: str,
        body: MakeDirectoryRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> MakeDirectoryResult:
        """Make a directory.

        With its missing parents unless `parents` is false. Applied once per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        return cast("MakeDirectoryResult", await self._transport.request(
            operation="makeDirectory",
            method="POST",
            path="/sandboxes/{}/mkdir".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def rename_file(
        self,
        sandbox: str,
        body: RenameFileRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Rename or move a file or directory.

        The destination is replaced unless `overwrite` is false (then `409 name_conflict` if it exists). A
        path not found is named in `invalid_params` (`to` when the source is there, else `from`). Applied once
        per `Idempotency-Key`.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="renameFile",
            method="POST",
            path="/sandboxes/{}/rename".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_ports(
        self,
        sandbox: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListPortsResponse:
        """List a sandbox's exposed ports.

        Needs ``compute:read``.
        """
        return cast("ListPortsResponse", await self._transport.request(
            operation="listPorts",
            method="GET",
            path="/sandboxes/{}/ports".format(_p(sandbox)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def expose_port(
        self,
        sandbox: str,
        body: ExposePortRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExposedPort:
        """Expose a guest port at https://{port}-{sandbox}.{region}.sbx.impulse.run, token-gated unless public.

        Exposes one of the sandbox's guest ports through the region's gateways, or changes whether an exposed
        one is public. A private port answers only requests that carry its access token in the
        Impulse-Preview-Token header (APIs, your backend); the token never goes in a URL, and the preview
        domain never sets a cookie. A browser or an iframe needs a public port: its URL is unguessable, anyone
        who has it may open it, and it dies with the sandbox. Making a port public drops its token; making it
        private again mints a new one; an exposed port asked for as it is stays as it is. A token lives as
        long as its port stays exposed (so at most as long as the sandbox), unless token_ttl gives it an
        expiry: at most the sandbox's remaining life, named only when this request mints the token. A request
        let in stays held to what let it in: once the port is made private, its token is replaced or its token
        expires, a request already on its way (a WebSocket, a stream) is cut. The access token is in this
        answer only, when this request minted it: a retry with the same Idempotency-Key answers 409
        secret_already_issued, and rotating the token mints a new one in its place. A cookie a sandbox's
        answer sets is its own preview hostname's alone (any Domain attribute is dropped), and a
        Clear-Site-Data header is dropped. A sandbox exposes at most 8 ports. A suspended sandbox wakes for a
        request that may reach it.

        Needs ``compute:sandbox``.
        """
        return cast("ExposedPort", await self._transport.request(
            operation="exposePort",
            method="POST",
            path="/sandboxes/{}/ports".format(_p(sandbox)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def unexpose_port(
        self,
        sandbox: str,
        port: int,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unexpose a port.

        Its URL stops taking requests at once, and a connection already open through it (a WebSocket, a
        request in flight) is cut moments later.

        Needs ``compute:sandbox``.
        """
        await self._transport.request(
            operation="unexposePort",
            method="DELETE",
            path="/sandboxes/{}/ports/{}".format(_p(sandbox), _p(port)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def rotate_port_token(
        self,
        sandbox: str,
        port: int,
        body: Optional[RotatePortTokenRequest] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ExposedPort:
        """Give a private port a new access token in place of its old one.

        The port stays exposed and private throughout: no request without a token gets through. Each gateway
        switches tokens as it gets the change, normally well under a second after this answer: from then on it
        takes the new token, refuses the old one, and cuts a request let in with the old one that is still on
        its way (a WebSocket, a stream). Until then a gateway still takes the old token and answers the new
        one 401, so a client that uses the new token at once should retry a 401 for a moment before rotating
        again. The new token is in this answer only: a retry with the same Idempotency-Key answers 409
        secret_already_issued, and another rotation mints another. token_ttl gives the new token an expiry, at
        most the sandbox's remaining life; without it the token lives as long as the port stays exposed. A
        public port has no token to rotate (409), and a suspended environment's tokens are not rotated
        (unexposing the port revokes its token there).

        Needs ``compute:sandbox``.
        """
        return cast("ExposedPort", await self._transport.request(
            operation="rotatePortToken",
            method="POST",
            path="/sandboxes/{}/ports/{}/actions/rotate-token".format(_p(sandbox), _p(port)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_templates(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListTemplatesResponse:
        """List templates.

        Needs ``compute:read``.
        """
        return cast("ListTemplatesResponse", await self._transport.request(
            operation="listTemplates",
            method="GET",
            path="/templates",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_template(
        self,
        body: CreateTemplateRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Build a custom sandbox template from a Dockerfile source upload or an image.

        Builds the environment's template `name` with the builder, as a deployment is built: its build
        minutes, its builds at once and its limits are the environment's. A name the environment has rebuilds
        that template: the image it has, with its user and description, keeps serving creates until the new
        one is built (when the rebuild's take its place), and stays if the build fails; one build at a time
        (`409`). A built-in template's name is refused, unless the environment has its own template of the
        name, made before the built-in was: that one is rebuilt. The operation (kind `template.build`) ends
        with the build.

        Needs ``compute:manage``.
        """
        return cast("Operation", await self._transport.request(
            operation="createTemplate",
            method="POST",
            path="/templates",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_template(
        self,
        template: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Template:
        """Get a template, built-in or custom.

        Needs ``compute:read``.
        """
        return cast("Template", await self._transport.request(
            operation="getTemplate",
            method="GET",
            path="/templates/{}".format(_p(template)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_template(
        self,
        template: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a custom template.

        New sandboxes can no longer be made from it; sandboxes made from it keep running from the image they
        were made from. A build of it on its way fails. `204`, and again for one already gone; a built-in
        template is `409`.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteTemplate",
            method="DELETE",
            path="/templates/{}".format(_p(template)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_env_vars(
        self,
        *,
        scope: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListEnvVarsResponse:
        """Env vars and secrets (secret values are never returned).

        Needs ``compute:read``.
        """
        return cast("ListEnvVarsResponse", await self._transport.request(
            operation="listEnvVars",
            method="GET",
            path="/env",
            query={"scope": scope},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def set_env_var(
        self,
        name: str,
        body: SetEnvVarRequest,
        *,
        scope: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> EnvVar:
        """Set an env var or secret. Running workloads pick it up on next deploy or restart (or immediately with
        `apply`).

        Needs ``compute:manage``.
        """
        return cast("EnvVar", await self._transport.request(
            operation="setEnvVar",
            method="PUT",
            path="/env/{}".format(_p(name)),
            query={"scope": scope},
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def unset_env_var(
        self,
        name: str,
        *,
        scope: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unset env var.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="unsetEnvVar",
            method="DELETE",
            path="/env/{}".format(_p(name)),
            query={"scope": scope},
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_bindings(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListBindingsResponse:
        """Project services pushed in by the control plane (names, variable names and which are plain; values
        never returned).

        Needs ``compute:read``.
        """
        return cast("ListBindingsResponse", await self._transport.request(
            operation="listBindings",
            method="GET",
            path="/bindings",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_domains(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        service: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> DomainPage:
        """List the environment's custom domains.

        Needs ``compute:read``.
        """
        return cast("DomainPage", await self._transport.request(
            operation="listDomains",
            method="GET",
            path="/domains",
            query={"cursor": cursor, "limit": limit, "service": service},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def add_domain(
        self,
        body: DomainCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Add a custom domain.

        The domain is pending, with the two records to add at the name's DNS: a CNAME to the environment's
        target, and a TXT record proving the name is yours (keep it: renewals check it). It is checked at
        once, then on a back-off, and verified once both are seen and its CAA records allow the platform's
        authority. Anyone can add any name; the first environment whose own TXT value is seen holds it.

        Needs ``compute:manage``.
        """
        return cast("Domain", await self._transport.request(
            operation="addDomain",
            method="POST",
            path="/domains",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_domain(
        self,
        domain: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Get a custom domain, with its records as last seen.

        Needs ``compute:read``.
        """
        return cast("Domain", await self._transport.request(
            operation="getDomain",
            method="GET",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_domain(
        self,
        domain: str,
        body: DomainUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Name another service for a domain (or none). Its records and certificate stay as they are.

        Send its `revision` as `If-Match` to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("Domain", await self._transport.request(
            operation="updateDomain",
            method="PATCH",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def remove_domain(
        self,
        domain: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Remove a custom domain. Its name is held no longer; adding it again needs no change to its records.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="removeDomain",
            method="DELETE",
            path="/domains/{}".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def check_domain(
        self,
        domain: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Domain:
        """Check a domain's records now, and start its automatic checks again.

        Answers with the domain as just checked; its lookups take a few seconds at most. A few checks a minute
        per domain.

        Needs ``compute:manage``.
        """
        return cast("Domain", await self._transport.request(
            operation="checkDomain",
            method="POST",
            path="/domains/{}/check".format(_p(domain)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_firewall_policies(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListFirewallPoliciesResponse:
        """List firewall policies.

        Needs ``compute:read``.
        """
        return cast("ListFirewallPoliciesResponse", await self._transport.request(
            operation="listFirewallPolicies",
            method="GET",
            path="/firewall-policies",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_firewall_policy(
        self,
        body: FirewallPolicyWrite,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FirewallPolicy:
        """Create firewall policy.

        Needs ``compute:manage``.
        """
        return cast("FirewallPolicy", await self._transport.request(
            operation="createFirewallPolicy",
            method="POST",
            path="/firewall-policies",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_s_s_h_keys(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListSSHKeysResponse:
        """List registered SSH public keys authorized for regional sandbox SSH & SFTP access.

        Needs ``compute:read``.
        """
        return cast("ListSSHKeysResponse", await self._transport.request(
            operation="listSSHKeys",
            method="GET",
            path="/ssh-keys",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_s_s_h_key(
        self,
        body: SSHKeyCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SSHKey:
        """Register an OpenSSH public key (Ed25519, ECDSA, or RSA >= 2048-bit) for sandbox SSH & SFTP access.

        Needs ``compute:manage``.
        """
        return cast("SSHKey", await self._transport.request(
            operation="createSSHKey",
            method="POST",
            path="/ssh-keys",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_s_s_h_key(
        self,
        key: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Revoke a registered SSH public key by ID or name.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteSSHKey",
            method="DELETE",
            path="/ssh-keys/{}".format(_p(key)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_service_grants(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListServiceGrantsResponse:
        """List Multi-Agent Service Grants (Who -> Can -> On -> Where RBAC rules) in this environment.

        Needs ``compute:read``.
        """
        return cast("ListServiceGrantsResponse", await self._transport.request(
            operation="listServiceGrants",
            method="GET",
            path="/grants",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_service_grant(
        self,
        body: ServiceGrantCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Create a Multi-Agent Service Grant (Allow or Deny rule with explicit-deny precedence).

        Needs ``compute:manage``.
        """
        return cast("ServiceGrant", await self._transport.request(
            operation="createServiceGrant",
            method="POST",
            path="/grants",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def evaluate_service_grants(
        self,
        body: ServiceGrantEvaluateRequest,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrantEvaluateResponse:
        """Simulate a request against active Service Grants to see whether it is allowed or denied and which
        grant decided it.

        Needs ``compute:read``.
        """
        return cast("ServiceGrantEvaluateResponse", await self._transport.request(
            operation="evaluateServiceGrants",
            method="POST",
            path="/grants/evaluate",
            query=None,
            body=body,
            body_kind="json",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_service_grant(
        self,
        grant: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Fetch one Service Grant by grt_ ID or name.

        Needs ``compute:read``.
        """
        return cast("ServiceGrant", await self._transport.request(
            operation="getServiceGrant",
            method="GET",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_service_grant(
        self,
        grant: str,
        body: ServiceGrantUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceGrant:
        """Update, enable/disable, or change the scope/actions of an existing Service Grant.

        Needs ``compute:manage``.
        """
        return cast("ServiceGrant", await self._transport.request(
            operation="updateServiceGrant",
            method="PATCH",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_service_grant(
        self,
        grant: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Revoke and delete a Service Grant by ID or name.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteServiceGrant",
            method="DELETE",
            path="/grants/{}".format(_p(grant)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_regions(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRegionsResponse:
        """List available ImpulseCompute bare-metal regions, live host capacity, local NVMe pool readiness, and
        regional SSH gateway hostnames.

        Needs ``compute:read``.
        """
        return cast("ListRegionsResponse", await self._transport.request(
            operation="listRegions",
            method="GET",
            path="/regions",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_volumes(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListVolumesResponse:
        """List persistent local bare-metal NVMe volumes in this environment.

        Needs ``compute:read``.
        """
        return cast("ListVolumesResponse", await self._transport.request(
            operation="listVolumes",
            method="GET",
            path="/volumes",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_volume(
        self,
        body: VolumeCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Create a persistent local bare-metal NVMe ext4 volume (optionally restored from an object-storage
        snapshot in any region).

        Needs ``compute:manage``.
        """
        return cast("Volume", await self._transport.request(
            operation="createVolume",
            method="POST",
            path="/volumes",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_volume(
        self,
        volume: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Fetch one persistent NVMe volume by vol_ ID or name.

        Needs ``compute:read``.
        """
        return cast("Volume", await self._transport.request(
            operation="getVolume",
            method="GET",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_volume(
        self,
        volume: str,
        body: VolumeUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Extend volume capacity (GiB) or update mount_path and automated object-storage snapshot schedule.

        Needs ``compute:manage``.
        """
        return cast("Volume", await self._transport.request(
            operation="updateVolume",
            method="PATCH",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_volume(
        self,
        volume: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a detached persistent NVMe volume.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteVolume",
            method="DELETE",
            path="/volumes/{}".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def attach_volume(
        self,
        volume: str,
        body: VolumeAttach,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Attach a local NVMe persistent volume exclusively to a worker or sandbox at mount_path (/dev/vdc ->
        /data).

        Needs ``compute:manage``.
        """
        return cast("Volume", await self._transport.request(
            operation="attachVolume",
            method="POST",
            path="/volumes/{}/actions/attach".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def detach_volume(
        self,
        volume: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Volume:
        """Detach a persistent NVMe volume from its currently attached workload.

        Needs ``compute:manage``.
        """
        return cast("Volume", await self._transport.request(
            operation="detachVolume",
            method="POST",
            path="/volumes/{}/actions/detach".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_volume_snapshots(
        self,
        volume: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListVolumeSnapshotsResponse:
        """List point-in-time object-storage snapshots for a volume.

        Needs ``compute:read``.
        """
        return cast("ListVolumeSnapshotsResponse", await self._transport.request(
            operation="listVolumeSnapshots",
            method="GET",
            path="/volumes/{}/snapshots".format(_p(volume)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_volume_snapshot(
        self,
        volume: str,
        body: Optional[VolumeSnapshotCreate] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> VolumeSnapshot:
        """Capture an on-demand object-storage snapshot of a local NVMe volume for backup or cross-region
        restore.

        Needs ``compute:manage``.
        """
        return cast("VolumeSnapshot", await self._transport.request(
            operation="createVolumeSnapshot",
            method="POST",
            path="/volumes/{}/snapshots".format(_p(volume)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_volume_snapshot(
        self,
        volume: str,
        snapshot: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a volume snapshot by vsn_ ID or name.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteVolumeSnapshot",
            method="DELETE",
            path="/volumes/{}/snapshots/{}".format(_p(volume), _p(snapshot)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_runner_pools(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRunnerPoolsResponse:
        """List ephemeral Firecracker CI runner pools in the environment.

        Needs ``compute:read``.
        """
        return cast("ListRunnerPoolsResponse", await self._transport.request(
            operation="listRunnerPools",
            method="GET",
            path="/runners/pools",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_runner_pool(
        self,
        body: CIRunnerPoolCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Create an ephemeral Firecracker CI runner pool and generate its HMAC webhook secret.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", await self._transport.request(
            operation="createRunnerPool",
            method="POST",
            path="/runners/pools",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_runner_pool(
        self,
        pool: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Get one CI runner pool by ID (rnp_...) or name.

        Needs ``compute:read``.
        """
        return cast("CIRunnerPool", await self._transport.request(
            operation="getRunnerPool",
            method="GET",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_runner_pool(
        self,
        pool: str,
        body: CIRunnerPoolUpdate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Update CI runner pool concurrency, labels, cache volume, or credentials.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", await self._transport.request(
            operation="updateRunnerPool",
            method="PATCH",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_runner_pool(
        self,
        pool: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete a CI runner pool and stop accepting webhook dispatches for it.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteRunnerPool",
            method="DELETE",
            path="/runners/pools/{}".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def rotate_runner_webhook_secret(
        self,
        pool: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerPool:
        """Rotate a CI runner pool's HMAC-SHA256 webhook signing secret.

        Needs ``compute:manage``.
        """
        return cast("CIRunnerPool", await self._transport.request(
            operation="rotateRunnerWebhookSecret",
            method="POST",
            path="/runners/pools/{}/actions/rotate-webhook-secret".format(_p(pool)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_runner_jobs(
        self,
        *,
        pool: Optional[str] = None,
        state: Optional[Literal["queued", "booting", "running", "succeeded", "failed", "cancelled", "timed_out", "rejected"]] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListRunnerJobsResponse:
        """List recent ephemeral Firecracker CI runner jobs.

        Needs ``compute:read``.
        """
        return cast("ListRunnerJobsResponse", await self._transport.request(
            operation="listRunnerJobs",
            method="GET",
            path="/runners/jobs",
            query={"pool": pool, "state": state, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def cancel_runner_job(
        self,
        job: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerJob:
        """Cancel an active CI runner job and immediately destroy its ephemeral Firecracker microVM.

        Needs ``compute:deploy``.
        """
        return cast("CIRunnerJob", await self._transport.request(
            operation="cancelRunnerJob",
            method="POST",
            path="/runners/jobs/{}/actions/cancel".format(_p(job)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_runner_savings(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CIRunnerSavings:
        """Current UTC month CI runner usage, normalized 4-vCPU minutes, and estimated GitHub Actions cost saved.

        Needs ``compute:read``.
        """
        return cast("CIRunnerSavings", await self._transport.request(
            operation="getRunnerSavings",
            method="GET",
            path="/runners/savings",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def replace_firewall_policy(
        self,
        policy: str,
        body: FirewallPolicyWrite,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> FirewallPolicy:
        """Replace firewall policy.

        Needs ``compute:manage``.
        """
        return cast("FirewallPolicy", await self._transport.request(
            operation="replaceFirewallPolicy",
            method="PUT",
            path="/firewall-policies/{}".format(_p(policy)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def delete_firewall_policy(
        self,
        policy: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Delete firewall policy.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="deleteFirewallPolicy",
            method="DELETE",
            path="/firewall-policies/{}".format(_p(policy)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def get_operation(
        self,
        operation: OperationId,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Get operation.

        Needs ``compute:read``.
        """
        return cast("Operation", await self._transport.request(
            operation="getOperation",
            method="GET",
            path="/operations/{}".format(_p(operation)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="operation",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def stream_logs(
        self,
        *,
        workload: str,
        since: Optional[str] = None,
        q: Optional[str] = None,
        follow: Optional[bool] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        last_event_id: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> httpx.Response:
        """Workload logs (stdout/stderr). SSE when `follow=true`, otherwise a bounded page.

        The response is streamed: read it, then close it.

        Needs ``compute:read``.
        """
        return cast("httpx.Response", await self._transport.request(
            operation="streamLogs",
            method="GET",
            path="/logs",
            query={"workload": workload, "since": since, "q": q, "follow": follow, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="raw",
            headers={"Last-Event-ID": last_event_id},
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_usage(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Usage:
        """Get usage.

        Needs ``compute:read``.
        """
        return cast("Usage", await self._transport.request(
            operation="getUsage",
            method="GET",
            path="/usage",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_alerts(
        self,
        *,
        state: Optional[Literal["open", "resolved"]] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertPage:
        """The environment's alerts, newest first, with its feed's head.

        An alert is opened when a budget passes 80% or 100% of the plan's, tracing pauses for the day, the
        disk passes 80% or 100% of the plan's, a service is held at the plan's capacity, a wake or a
        background run is refused at it, a custom domain needs attention, or a service runs packages with
        known vulnerabilities; it changes as its level or threshold moves (or a vulnerability alert's
        advisories do), and resolves with a reason. Take this snapshot, then follow GET /alert-events from its
        feed_cursor: nothing is missed.

        Needs ``compute:read``.
        """
        return cast("AlertPage", await self._transport.request(
            operation="listAlerts",
            method="GET",
            path="/alerts",
            query={"state": state, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_alert(
        self,
        alert: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Alert:
        """One alert, at its latest revision.

        Needs ``compute:read``.
        """
        return cast("Alert", await self._transport.request(
            operation="getAlert",
            method="GET",
            path="/alerts/{}".format(_p(alert)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_alert_events(
        self,
        *,
        after: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertEventPage:
        """The environment's alert events, oldest first, after a cursor.

        Each alert's every revision is an event (alert.opened, alert.changed, alert.resolved), in the order
        they were recorded; a feed.gap event says the day's events passed what the feed keeps: it records
        nothing more until its gap.resumes_at (the next UTC day), when a reader reads GET /alerts again. With
        no cursor, the feed starts at its head. Follow next_cursor: a cursor the feed no longer keeps answers
        410 cursor_expired. Events are kept 30 days; each carries its alert's revision, for a reader to order
        by.

        Needs ``compute:read``.
        """
        return cast("AlertEventPage", await self._transport.request(
            operation="listAlertEvents",
            method="GET",
            path="/alert-events",
            query={"after": after, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_alert_webhooks(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhookList:
        """The environment's alert webhooks, oldest first.

        A key with compute:read sees each URL's scheme and host; one with compute:manage, the whole URL.

        Needs ``compute:read``.
        """
        return cast("AlertWebhookList", await self._transport.request(
            operation="listAlertWebhooks",
            method="GET",
            path="/alerts/webhooks",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def add_alert_webhook(
        self,
        body: AlertWebhookCreate,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Add a webhook for the environment's alerts (up to 5, each URL once).

        It is made waiting for its verification and answered with its signing secret, shown this once (a retry
        of the request answers secret_already_issued). Verify it with POST /alerts/webhooks/{webhook}/verify:
        until its receiver echoes the challenge it receives nothing else. Events from its making are kept for
        it and delivered once it is active, within the day; one never verified is removed after a day. Every
        delivery is signed as Standard Webhooks sign (webhook-id, webhook-timestamp, webhook-signature),
        afresh at each attempt: verify the signature, and never allowlist the addresses deliveries come from,
        which every environment's share.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", await self._transport.request(
            operation="addAlertWebhook",
            method="POST",
            path="/alerts/webhooks",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def update_alert_webhook(
        self,
        webhook: str,
        body: AlertWebhookUpdate,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Change a webhook's URL or filter, or pause or resume it.

        A changed URL is verified again (POST .../verify) before it replaces the old one, which is served
        meanwhile; a webhook never verified takes it at once, and its own URL cancels a change waiting.
        Resuming sends what waits, from its oldest delivery still within the day. Send its revision as
        If-Match to change it only as you read it.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", await self._transport.request(
            operation="updateAlertWebhook",
            method="PATCH",
            path="/alerts/webhooks/{}".format(_p(webhook)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def remove_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Remove a webhook, its secrets and what waits for it.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="removeAlertWebhook",
            method="DELETE",
            path="/alerts/webhooks/{}".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def verify_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Send the webhook a signed challenge; echoed, its URL (or its changed one) is verified and it is
        active.

        The receiver is sent {"type": "webhook.challenge", "challenge": "...", "webhook": "whk_..."}, signed
        like every delivery, and answers 200, application/json, with {"challenge": "the same value"}. One not
        echoed answers 422 webhook_unverified, saying coarsely why, and records nothing. Challenges and tests
        take turns: one at a time and 6 a minute an environment (429 rate_limited past them). A webhook its
        owner paused stays paused once verified.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", await self._transport.request(
            operation="verifyAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/verify".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def rotate_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Stage a new signing secret, shown this once; both secrets sign each delivery until it is activated.

        Give the receiver the new secret, then activate it (POST .../activate-secret); seven days on it is
        activated on its own. A retry of the request answers secret_already_issued; rotating again replaces a
        secret staged.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", await self._transport.request(
            operation="rotateAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/rotate".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def activate_alert_webhook_secret(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhook:
        """Make the staged secret the webhook's own; the old one signs nothing more.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhook", await self._transport.request(
            operation="activateAlertWebhookSecret",
            method="POST",
            path="/alerts/webhooks/{}/activate-secret".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def test_alert_webhook(
        self,
        webhook: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> AlertWebhookTest:
        """Send a verified webhook a signed test event (webhook.test), outside the feed.

        Sent to its verified URL, under the challenges' turns and budget. A retry of the request is answered
        the first's outcome, and sends nothing.

        Needs ``compute:manage``.
        """
        return cast("AlertWebhookTest", await self._transport.request(
            operation="testAlertWebhook",
            method="POST",
            path="/alerts/webhooks/{}/test".format(_p(webhook)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_service_source(
        self,
        service: str,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SourceConfig:
        """How this service is deployed from git (Impulse remote or connected GitHub repo), its deploy branch and
        root.

        Needs ``compute:read``.
        """
        return cast("SourceConfig", await self._transport.request(
            operation="getServiceSource",
            method="GET",
            path="/services/{}/source".format(_p(service)),
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def set_service_source(
        self,
        service: str,
        body: SourceConfigWrite,
        *,
        if_match: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SourceConfig:
        """Choose the git source for this service (git_push remote or a connected GitHub repository).

        Needs ``compute:manage``.
        """
        return cast("SourceConfig", await self._transport.request(
            operation="setServiceSource",
            method="PUT",
            path="/services/{}/source".format(_p(service)),
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers={"If-Match": if_match},
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def create_github_install_link(
        self,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> CreateGithubInstallLinkResponse:
        """Get a one-time link that installs the Impulse GitHub App and binds the installation to this
        environment.

        Needs ``compute:manage``.
        """
        return cast("CreateGithubInstallLinkResponse", await self._transport.request(
            operation="createGithubInstallLink",
            method="POST",
            path="/github/install-link",
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_github_installations(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListGithubInstallationsResponse:
        """GitHub App installations bound to this environment.

        Needs ``compute:read``.
        """
        return cast("ListGithubInstallationsResponse", await self._transport.request(
            operation="listGithubInstallations",
            method="GET",
            path="/github/installations",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def unbind_github_installation(
        self,
        installation: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        """Unbind a GitHub App installation from this environment. Services connected through it deploy no more
        until a bound installation reads their repository again.

        `204`, and again for one not bound.

        Needs ``compute:manage``.
        """
        await self._transport.request(
            operation="unbindGithubInstallation",
            method="DELETE",
            path="/github/installations/{}".format(_p(installation)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="empty",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        )

    async def list_github_repositories(
        self,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListGithubRepositoriesResponse:
        """Repositories this environment's bindings grant (for the connect picker): those the installer who
        confirmed each binding reaches through it.

        Needs ``compute:read``.
        """
        return cast("ListGithubRepositoriesResponse", await self._transport.request(
            operation="listGithubRepositories",
            method="GET",
            path="/github/repositories",
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_preview_deployments(
        self,
        service: str,
        *,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> PreviewPage:
        """Preview deployments for open pull requests on the connected GitHub repository.

        The service's previews of its repository's open pull requests, by number: each judged, or with a
        preview made. Turned on with the source's previews.

        Needs ``compute:read``.
        """
        return cast("PreviewPage", await self._transport.request(
            operation="listPreviewDeployments",
            method="GET",
            path="/services/{}/previews".format(_p(service)),
            query={"cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def destroy_preview_deployment(
        self,
        service: str,
        pull_request: int,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Operation:
        """Destroy a preview before its pull request closes.

        Removes the preview until the pull request's next push, which makes it again. 404 when the pull
        request has no preview made.

        Needs ``compute:deploy``.
        """
        return cast("Operation", await self._transport.request(
            operation="destroyPreviewDeployment",
            method="DELETE",
            path="/services/{}/previews/{}".format(_p(service), _p(pull_request)),
            query=None,
            body=None,
            body_kind="none",
            mutation=True,
            result="operation",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_service_vulnerabilities(
        self,
        service: str,
        *,
        deployment: Optional[str] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> VulnerabilityPage:
        """The known vulnerabilities in the packages a service's deployment runs, newest first.

        Each build lists the packages of the image it made (its SBOM): the operating system's (Debian,
        Alpine), the npm packages installed or locked (package-lock, pnpm, yarn and Deno lockfiles), and the
        Go modules of Go executables. Each package is matched against published advisories (OSV, which carries
        GitHub's, Go's, Debian's and Alpine's) when the build ends and again whenever a new or changed
        advisory names it; each match is one item. With no deployment named, the deployment the service runs
        is read. An empty list is as good as its sbom.state (a partial SBOM's notes say what was not read;
        unavailable: nothing was) and its advisories_updated_at. A cursor pages within the deployment its
        first page read. A service whose vulnerabilities alert raises the vulnerability alert (GET /alerts).

        Needs ``compute:read``.
        """
        return cast("VulnerabilityPage", await self._transport.request(
            operation="listServiceVulnerabilities",
            method="GET",
            path="/services/{}/vulnerabilities".format(_p(service)),
            query={"deployment": deployment, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def search_traces(
        self,
        *,
        workload: Optional[str] = None,
        since: Optional[str] = None,
        min_duration_ms: Optional[int] = None,
        status: Optional[Literal["ok", "error"]] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> SearchTracesResponse:
        """Search the environment's traces of the last seven days, newest first.

        Traces' summaries, newest first by when Impulse first took one of their spans. Workloads send
        OpenTelemetry spans (OTLP over HTTP) to their host, as the variables Impulse sets at their start tell
        them; traces are kept seven days. A filter that matches few traces may answer a page shorter than
        `limit`, even an empty one, with a `next_cursor` to go on from where it stopped: the list ends at a
        page whose `next_cursor` is null.

        Needs ``compute:read``.
        """
        return cast("SearchTracesResponse", await self._transport.request(
            operation="searchTraces",
            method="GET",
            path="/traces",
            query={"workload": workload, "since": since, "min_duration_ms": min_duration_ms, "status": status, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_trace(
        self,
        trace_id: str,
        *,
        format: Optional[Literal["otlp"]] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Union[Trace, OtlpTracesData]:
        """One trace with its spans.

        The trace's summary and its spans, by start: at most 2,000 spans and 8 MiB of span data, past 131,072
        attribute values (each element of an array or a list counted) the rest of the spans without their
        attributes, events and links; `truncated` when spans were left out or cut as they were kept or as they
        are read here. With `format=otlp`, the spans as OpenTelemetry's JSON (a `TracesData`, every resource
        and scope as it was kept), for tools that read it; the header `Impulse-Trace-Truncated` then says
        whether spans were left out. Only this environment's spans are read: another environment's spans of
        the same trace ID are never among them.

        Needs ``compute:read``.
        """
        return cast("Union[Trace, OtlpTracesData]", await self._transport.request(
            operation="getTrace",
            method="GET",
            path="/traces/{}".format(_p(trace_id)),
            query={"format": format},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def get_tracing(
        self,
        *,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Tracing:
        """Whether the environment keeps its workloads' traces, at what sample ratio, where it exports them, and
        today's use.

        Needs ``compute:read``.
        """
        return cast("Tracing", await self._transport.request(
            operation="getTracing",
            method="GET",
            path="/observability/tracing",
            query=None,
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def set_tracing(
        self,
        body: TracingChange,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> Tracing:
        """Turn tracing on or off, set its sample ratio, or export its traces to a collector of the customer's
        own.

        Each member left out is as it is. Off stops keeping running workloads' spans at once. On, or a new
        ratio, reaches each workload as it next starts (a restart or a deployment): `state.awaiting_restart`
        counts the running instances that started while tracing was off. An export sends every span kept from
        then on to the collector, as it is kept (redacted, within the day's units), within a minute or so, at
        least once (a batch may be sent again after the export is set again mid-request, or the server
        restarts). Set, it is sent a test export of no spans with its headers, and refused (`invalid_params`
        at `export.endpoint`: `unreachable`, or `refused` with the collector's status; `too_large` at
        `export.headers`) unless the collector takes it; an environment's exports are tested at most 6 times
        in a clock minute, and a test while another is under way may be refused (`rate_limited`). A 413 halves
        a batch, and later batches are no larger until the export is set again. Set again (after a stop, or to
        change it), it sends again from where it stopped, up to an hour back; null removes it. A suspended
        environment can turn tracing off and remove its export, neither turn tracing on nor set an export.

        Needs ``compute:manage``.
        """
        return cast("Tracing", await self._transport.request(
            operation="setTracing",
            method="PUT",
            path="/observability/tracing",
            query=None,
            body=body,
            body_kind="json",
            mutation=True,
            result="json",
            headers=None,
            idempotency_key=idempotency_key,
            timeout=timeout,
            extra_headers=extra_headers,
        ))

    async def list_audit_events(
        self,
        *,
        since: Optional[str] = None,
        actor: Optional[str] = None,
        cursor: Optional[str] = None,
        limit: Optional[int] = None,
        timeout: Optional[float] = None,
        extra_headers: Optional[Mapping[str, str]] = None,
    ) -> ListAuditEventsResponse:
        """Every mutation in this environment, by key, actor, request ID and outcome (newest first).

        Needs ``compute:read``.
        """
        return cast("ListAuditEventsResponse", await self._transport.request(
            operation="listAuditEvents",
            method="GET",
            path="/audit-events",
            query={"since": since, "actor": actor, "cursor": cursor, "limit": limit},
            body=None,
            body_kind="none",
            mutation=False,
            result="json",
            headers=None,
            idempotency_key=None,
            timeout=timeout,
            extra_headers=extra_headers,
        ))
