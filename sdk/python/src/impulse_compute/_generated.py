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
    "SandboxGrant",
    "SandboxActAs",
    "SandboxCreate",
    "SandboxBindingRef",
    "SandboxCreateActAs",
    "SandboxExtend",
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
    "ListFirewallPoliciesResponse",
    "FirewallPolicy",
    "FirewallPolicyWrite",
    "Usage",
    "UsageUsed",
    "SourceConfig",
    "SourceConfigWrite",
    "SourceConfigWriteGitPush",
    "SourceConfigWriteGithub",
    "CreateGithubInstallLinkResponse",
    "ListGithubInstallationsResponse",
    "ListGithubInstallationsResponseItemsItem",
    "ListGithubRepositoriesResponse",
    "ListGithubRepositoriesResponseItemsItem",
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
    #: Schedules the environment's jobs may have, across them.
    schedules: NotRequired[int]
    #: A repository's stored size on the Impulse git remote.
    git_repo_mb: NotRequired[int]
    #: The largest single push to the Impulse git remote.
    git_push_mb: NotRequired[int]
    #: Pushes to the Impulse git remote the environment may make in any hour.
    git_pushes_per_hour: NotRequired[int]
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
    custom_domains: NotRequired[List[str]]
    firewall_policy: NotRequired[str]
    #: A function service's functions, as its active deployment serves them (empty before its first deployment
    #: is active); absent for other kinds.
    functions: NotRequired[List[FunctionInfo]]
    #: A function service's: what its functions do that its settings may not make plain (a function whose
    #: verify_jwt is on, with no Impulse Auth binding to verify its callers by, refuses every caller); absent
    #: for other kinds.
    warnings: NotRequired[List[str]]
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
    """Concurrency autoscaling. min_instances 0 = scale to zero. Workers scale manually (min = max) at GA."""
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
    #: still run, or are on their way, with the bindings each uses.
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
    #: read_write: the binding's credential as it is. read_only is not available yet (refused). Default:
    #: `read_write`
    access: NotRequired[Literal["read_only", "read_write"]]
    #: Postgres: limit to these schemas. Not available yet (refused).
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
    #: binding_rotation is a binding's new credential (or its deletion) rolling the service.
    trigger: NotRequired[Literal["api", "cli", "git_push", "github", "rollback", "schedule", "binding_rotation"]]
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
    #: from git counts as one), `source_timed_out` or `source_failed`.
    reason_code: NotRequired[Optional[str]]
    #: The message the deployment was created with (for a deployment from git without one, the commit's
    #: subject).
    message: NotRequired[Optional[str]]
    #: Why the deployment failed or was rolled back, in words (reason_code is the code).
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
    #: An RFC 3339 time.
    expires_at: str
    #: An RFC 3339 time.
    created_at: str
    #: An RFC 3339 time.
    last_active_at: NotRequired[str]
    #: Its grant as its VM booted with it (empty for a sandbox made without one).
    bindings: NotRequired[List[SandboxGrant]]
    #: What it acts as (null for a sandbox made without act_as). Never the token.
    act_as: NotRequired[Optional[SandboxActAs]]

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
    #: Built-in node | deno | base, or a custom template name. Default: `base`
    template: NotRequired[str]
    ttl: NotRequired[Duration]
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

class Usage(TypedDict):
    #: An RFC 3339 time.
    period_start: str
    #: An RFC 3339 time.
    period_end: str
    used: UsageUsed
    limits: Limits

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
    #: Bytes the environment's workloads sent.
    egress_bytes: NotRequired[int]
    #: The largest awake vCPU count this period, as concurrent_vcpu counts it.
    concurrent_vcpu_peak: NotRequired[float]
    #: Disk kept now, in GiB: the memory snapshots its instances keep on their hosts and the images of each
    #: service's active and previous deployments and of each job's current version.
    disk_gb: NotRequired[float]

class SourceConfig(TypedDict):
    type: Literal["none", "git_push", "github"]
    branch: str
    root: str
    builder: NotRequired[str]
    repository: NotRequired[Optional[str]]
    auto_deploy: NotRequired[Optional[bool]]
    #: For git_push, the Impulse remote (the CLI writes it into the repo).
    remote_url: NotRequired[Optional[str]]
    last_deployed_commit: NotRequired[Optional[str]]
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
    #: Default: `.`
    root: NotRequired[str]
    #: Default: `true`
    auto_deploy: NotRequired[bool]
    #: Default: `auto`
    builder: NotRequired[Literal["auto", "node", "deno", "dockerfile", "binary"]]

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

class ListAuditEventsResponse(TypedDict):
    items: List[AuditEvent]
    next_cursor: Optional[str]

class AuditEvent(TypedDict):
    """One change in the environment, or a known key's refusal. A request taken whose work goes on (outcome
    allowed) names its operation, and that operation's end is a second event: the same action, request ID and
    operation, by system, succeeded or failed with its reason. A command's end is sandbox.exec.end. A key's
    refusals of one action are one event a minute. Events are kept 90 days, and go with the environment's
    purge.

    Actions. By a key or a sandbox's access token: upload.create; service.create, service.update,
    service.delete, service.restart, service.source.set; deployment.create (a git push's too),
    deployment.activate; env.set, env.unset; github.install_link.create, github.installation.bind (confirmed
    in the installer's browser, through the key's link; refused, installation_not_yours),
    github.installation.unbind; sandbox.create, sandbox.destroy, sandbox.suspend, sandbox.resume,
    sandbox.extend, sandbox.act_as.replace, sandbox.act_as.drop, sandbox.exec, sandbox.exec.signal,
    sandbox.files.write, sandbox.files.delete, sandbox.files.mkdir, sandbox.files.rename, sandbox.port.expose,
    sandbox.port.unexpose, sandbox.port.rotate_token, sandbox.envd_token; template.build, template.delete;
    job.create, job.update, job.delete, job.version.create, job.run, job.run.cancel; schedule.create,
    schedule.update, schedule.delete; firewall_policy.create, firewall_policy.replace, firewall_policy.delete.
    Refused, also sandbox.exec.input and sandbox.exec.resize. By the platform: environment.provision,
    environment.change_policy, environment.suspend, environment.unsuspend, environment.terminate,
    environment.restore, environment.reconcile, key.create, key.revoke, binding.put, binding.delete. By
    support: env.set, env.unset, upload.create, service.create, service.delete, environment.create,
    deployment.create, deployment.activate, instance.create, instance.start, instance.stop, instance.suspend,
    instance.resume, instance.destroy. By the system: each operation's end, sandbox.exec.end,
    deployment.activated, deployment.rolled_back, sandbox.expire, deployment.create (a GitHub push's, on its
    delivery), github.installation.unbind (its installation deleted on GitHub).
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
    #: Why it failed, was refused or happened: permission, key_revoked, key_expired, nonzero_exit, ttl, …
    reason_code: Optional[str]

class Problem(TypedDict):
    type: str
    title: str
    status: int
    detail: NotRequired[str]
    instance: NotRequired[str]
    code: Literal["invalid_request", "invalid_params", "unsupported_media_type", "payload_too_large", "unauthenticated", "permission_denied", "source_denied", "resource_not_found", "name_conflict", "precondition_failed", "idempotency_conflict", "idempotency_key_required", "lifecycle_conflict", "environment_suspended", "capability_unavailable", "quota_exceeded", "rate_limited", "build_failed", "deploy_unhealthy", "rolled_back", "sandbox_expired", "exec_timeout", "act_as_refused", "secret_already_issued", "internal_error", "service_unavailable"]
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
        """Expose a guest port at https://{port}-{sandbox}.sbx.impulse.run, token-gated unless public.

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
        """Expose a guest port at https://{port}-{sandbox}.sbx.impulse.run, token-gated unless public.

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
