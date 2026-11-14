// Code generated from the Compute API's OpenAPI document. DO NOT EDIT.

import type { BinaryBody, RequestOptions, Transport } from "./transport.js";

export interface Environment {
  id: TypedId;
  name: string;
  region: string;
  state: "provisioning" | "active" | "suspended" | "terminating";
  plan: string;
  limits: Limits;
  /**
   * Current egress addresses (for allowlisting at third parties).
   */
  egress_ips?: string[];
  /**
   * Restrictions an operator has applied (for example after an abuse report), with the notice text and
   * expiry. Shown honestly; empty when none.
   */
  restrictions?: EnvironmentRestrictionsItem[];
  /**
   * The key this request came with, so its holder sees what it may do and until when. Null for a call that
   * came with no key of its own.
   */
  key?: EnvironmentKey | null;
}

export type TypedId = string;

export interface Limits {
  concurrent_vcpu?: number;
  concurrent_memory_mb?: number;
  services?: number;
  concurrent_sandboxes?: number;
  sandbox_hours_month?: number;
  build_minutes_month?: number;
  max_sandbox_ttl?: Duration;
  disk_gb?: number;
  idle_suspend_minimum?: Duration;
  /**
   * Sandboxes the environment may create in any minute.
   */
  sandbox_creates_per_minute?: number;
  /**
   * The largest single file upload or download to or from a sandbox.
   */
  max_file_transfer_mb?: number;
  /**
   * Sandboxes the environment may have at once, awake or asleep.
   */
  sandboxes?: number;
  /**
   * Custom sandbox templates the environment may keep.
   */
  templates?: number;
  /**
   * Schedules the environment's jobs may have, across them.
   */
  schedules?: number;
  /**
   * A repository's stored size on the Impulse git remote.
   */
  git_repo_mb?: number;
  /**
   * The largest single push to the Impulse git remote.
   */
  git_push_mb?: number;
  /**
   * Pushes to the Impulse git remote the environment may make in any hour.
   */
  git_pushes_per_hour?: number;
  /**
   * Whether services may stay always on (idle_suspend null).
   */
  always_on_allowed?: boolean;
}

export type Duration = string;

export interface EnvironmentRestrictionsItem {
  type: "egress_restrict" | "route_takedown" | "deploy_freeze" | "sandbox_purge" | "workload_suspend";
  target?: string | null;
  notice?: string | null;
  /**
   * An RFC 3339 time.
   */
  since: string;
  /**
   * An RFC 3339 time.
   */
  expires_at?: string | null;
}

/**
 * The key this request came with, so its holder sees what it may do and until when. Null for a call that came
 * with no key of its own.
 */
export interface EnvironmentKey {
  /**
   * The key's ID: the actor its audit events name.
   */
  id: string;
  name: string;
  permissions: ("compute:read" | "compute:deploy" | "compute:manage" | "compute:sandbox")[];
  /**
   * An RFC 3339 time.
   */
  expires_at: string | null;
}

export interface CreateUploadRequest {
  size_bytes: number;
  sha256: Sha256;
  /**
   * A source archive, or an executable for the binary builder. Informational: the builder reads the bytes.
   */
  content_type?: "application/gzip" | "application/x-tar" | "application/zip" | "application/octet-stream";
}

export type Sha256 = string;

export interface Upload {
  id: TypedId;
  /**
   * Presigned PUT for exactly size_bytes bytes (its length is signed). One deployment can take the upload;
   * its bytes must hash as sha256.
   */
  put_url: string;
  /**
   * Headers the PUT must send: Content-Length.
   */
  put_headers?: Record<string, string>;
  size_bytes?: number;
  sha256?: Sha256;
  state?: "pending" | "consumed";
  /**
   * An RFC 3339 time.
   */
  expires_at: string;
}

export interface ServicePage {
  items: Service[];
  next_cursor: string | null;
}

export interface Service {
  id: TypedId;
  name: string;
  kind: "http" | "worker" | "function";
  state: "pending" | "building" | "starting" | "running" | "suspended" | "stopping" | "stopped" | "failed";
  /**
   * Null for workers. At this URL, a cookie the service's answer sets is its own hostname's alone (any Domain
   * attribute is dropped), and a Clear-Site-Data header is dropped.
   */
  url?: string | null;
  current_deployment?: string | null;
  runtime?: Runtime;
  /**
   * HTTP services only.
   */
  health_check?: ServiceHealthCheck;
  scaling?: Scaling;
  rollout?: Rollout;
  running_instances?: number;
  idle_suspend?: string | null;
  bindings?: WorkloadBinding[];
  binding_rotation?: "roll" | "notify";
  custom_domains?: string[];
  firewall_policy?: string;
  /**
   * A function service's functions, as its active deployment serves them (empty before its first deployment
   * is active); absent for other kinds.
   */
  functions?: FunctionInfo[];
  /**
   * A function service's: what its functions do that its settings may not make plain (a function whose
   * verify_jwt is on, with no Impulse Auth binding to verify its callers by, refuses every caller); absent
   * for other kinds.
   */
  warnings?: string[];
  revision: string;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at?: string;
}

export interface Runtime {
  /**
   * 0.25, 0.5, 0.75 or a whole number of vCPUs up to 32. A fraction runs as one vCPU limited to that share of
   * a CPU's time.
   */
  vcpu?: number;
  memory_mb?: number;
  command?: string[];
  /**
   * Defaults to $PORT (8080).
   */
  port?: number;
}

/**
 * HTTP services only.
 */
export interface ServiceHealthCheck {
  /**
   * Absent: a TCP connect to the port.
   */
  path?: string;
  timeout_seconds?: number;
}

/**
 * Concurrency autoscaling. min_instances 0 = scale to zero. Workers scale manually (min = max) at GA.
 */
export interface Scaling {
  /**
   * Default: `1`
   */
  min_instances?: number;
  /**
   * Default: `1`
   */
  max_instances?: number;
  /**
   * In-flight requests per instance before scaling out. Default: `50`
   */
  target_concurrency?: number;
  scale_in_cooldown?: Duration;
}

export interface Rollout {
  /**
   * Default: `all_at_once`
   */
  strategy?: "all_at_once" | "canary";
  /**
   * Traffic percentages for a canary, e.g. [10, 50, 100].
   */
  steps?: number[];
  step_interval?: Duration;
  /**
   * Roll back if the canary's error rate (5xx responses and failed requests at the gateway) exceeds this,
   * through its steps and its rollback window.
   */
  max_error_rate?: number;
}

/**
 * A binding the workload uses. A binding deleted since is not listed. Its generation names the credential the
 * binding has now; generation_in_use, the oldest one an instance of the workload still running, or asleep to
 * resume, booted with (a stopped one, or one asleep that its next wake boots cold, takes the binding as it is
 * then). A generation pushed again with the same values (renumbered) brings nothing new: an instance booted
 * with the earlier number is not stale.
 */
export interface WorkloadBinding {
  binding: string;
  access: "read_write";
  /**
   * The bound service's credential generation the binding has now.
   */
  generation: string;
  /**
   * The oldest generation the workload's instances booted with; null when none runs.
   */
  generation_in_use: string | null;
  /**
   * An instance of the workload booted with the binding's values older than they are now.
   */
  stale: boolean;
  /**
   * The prefix of its bucket the workload's keys reach (a per-workload storage binding's opt-in alone).
   */
  prefix?: string;
  /**
   * The binding's variables the workload does not take from it: the workload's own variable of the name
   * replaces them (a deployed service's as its current deployment has its variables, which its instances'
   * next boots take; any other workload's as its variables are now), or an earlier binding that gives it
   * does.
   */
  shadowed: string[];
}

export interface FunctionInfo {
  /**
   * Served at /functions/v1/<name> and /<name>.
   */
  name: string;
  /**
   * A caller must present a token the service verifies; false: anyone may call it (supabase/config.toml's
   * verify_jwt).
   */
  verify_jwt: boolean;
}

export interface ServiceCreate {
  name: Name;
  /**
   * `http` serves $PORT; `worker` has no inbound port (consumers, pipelines); neither has a wall-clock limit.
   * `function` serves each function of a Supabase-shaped functions tree (supabase/functions/<name>/ or
   * functions/<name>/) at /functions/v1/<name> and /<name> on its hostname, built by the functions builder
   * from an upload: it takes no command, port or health_check (the platform runs its runtime and checks that
   * each function starts), at least 512 MB of memory, and the runtime's own limits (a request idle for 150 s,
   * a worker running for 400 s). A function whose verify_jwt is on (the default; supabase/config.toml can
   * turn it off) answers 401 to a caller whose token is not verified, before the service is woken. Default:
   * `http`
   */
  kind?: "http" | "worker" | "function";
  runtime?: Runtime;
  scaling?: Scaling;
  rollout?: Rollout;
  /**
   * Suspend after this idle duration (e.g. "5m") when min_instances is 0; null = always-on (plan permitting).
   */
  idle_suspend?: string | null;
  health_check?: ServiceCreateHealthCheck;
  /**
   * The environment's bindings (GET /bindings) the service uses, in order. Each one's variables join the
   * service's environment: a binding's variable replaces the environment-wide variable of the same name, and
   * the service's own variable replaces the binding's. Two bindings that give the same variable are refused.
   * Each binding counts against what one workload takes at a binding's most (32 variables, 32 KiB). A
   * binding's egress grants (the addresses and ports its service is reached at) join an allowlist firewall
   * policy's pairs, so under an allowlist each binding also counts at a binding's most grants (16) against
   * the names and address:port pairs one workload's policy takes (256); an open policy reaches them already,
   * and none reaches nothing. A change of the service's policy also counts its deployments that still run, or
   * are on their way, with the bindings each uses.
   */
  bindings?: BindingRef[];
  /**
   * How a binding's new credential (or its deletion) reaches the service. roll: a deployment of its own, a
   * copy of its current one (its image, variables and settings as deployed, without canary steps), its
   * instances booting with the new credential, once any deployment on its way has settled and a new one's
   * rollback window has passed; the instances still running the old one then go (drained first). A service
   * asleep is not woken: its next wake boots it cold with the new one. notify: nothing restarts, and the
   * service's bindings say which one it runs older values of until its next deployment. Default: `roll`
   */
  binding_rotation?: "roll" | "notify";
  /**
   * Default: `open`
   */
  firewall_policy?: string;
}

export type Name = string;

export interface ServiceCreateHealthCheck {
  path?: string;
  /**
   * Default: `5`
   */
  timeout_seconds?: number;
}

/**
 * One of the environment's bindings a workload uses, by its name. The workload gets the binding's variables,
 * the credential its service's control plane pushed in, and boots with their values as they are when it
 * boots. A binding deleted later gives nothing, and one pushed again under its name is not used until it is
 * named again.
 */
export interface BindingRef {
  binding: string;
  /**
   * read_write: the binding's credential as it is. read_only is not available yet (refused). Default:
   * `read_write`
   */
  access?: "read_only" | "read_write";
  /**
   * Postgres: limit to these schemas. Not available yet (refused).
   */
  schemas?: string[];
  /**
   * Not available (refused): name one prefix with prefix.
   */
  prefixes?: string[];
  /**
   * A per-workload storage binding alone (refused for any other): the prefix of its bucket the workload's
   * keys reach, path segments of letters, digits, '.', '_' and '-', each followed by '/', no segment '.' or
   * '..'. The workload gets it as S3_PREFIX. Empty or absent: the whole bucket. A change of it is a change of
   * the workload's configuration, which deploys as any other. A workload uses one per-workload storage
   * binding at most. Should a later push make the binding other than per-workload, a workload whose opt-in
   * names a prefix gets nothing from it (its credential would reach past the prefix) until the opt-in
   * changes.
   */
  prefix?: string;
}

export interface ServiceUpdate {
  runtime?: Runtime;
  scaling?: Scaling;
  rollout?: Rollout;
  idle_suspend?: string | null;
  health_check?: ServiceUpdateHealthCheck;
  /**
   * The bindings the service uses, all of them, in order (an empty list: none), taken as a service's create
   * takes them. A change redeploys the service: its instances boot with the bindings' values as they are
   * then.
   */
  bindings?: BindingRef[];
  /**
   * Changes how the next rotation reaches it; nothing redeploys.
   */
  binding_rotation?: "roll" | "notify";
  firewall_policy?: string;
}

export interface ServiceUpdateHealthCheck {
  path?: string;
  timeout_seconds?: number;
}

export interface Operation {
  id: OperationId;
  kind: string;
  state: "queued" | "running" | "blocked" | "succeeded" | "failed";
  terminal: boolean;
  reason_code?: string | null;
  resource_id?: string | null;
  /**
   * An RFC 3339 time.
   */
  accepted_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at: string;
  /**
   * An RFC 3339 time.
   */
  completed_at?: string | null;
}

export type OperationId = string;

export interface DeploymentPage {
  items: Deployment[];
  next_cursor: string | null;
}

export interface Deployment {
  id: DeploymentId;
  service: string;
  state: "queued" | "building" | "starting" | "healthy" | "canary" | "active" | "superseded" | "rolled_back" | "failed";
  /**
   * binding_rotation is a binding's new credential (or its deletion) rolling the service.
   */
  trigger?: "api" | "cli" | "git_push" | "github" | "rollback" | "schedule" | "binding_rotation";
  /**
   * The share of the service's requests a canary takes, in percent; null unless the deployment is a canary.
   */
  canary_weight?: number | null;
  git?: DeploymentGit | null;
  build?: string | null;
  /**
   * For an image source, the digest its reference resolved to: what the deployment runs.
   */
  image_digest?: string | null;
  /**
   * A deployment of a git commit that never built may also say why its tree was not made: `commit_not_found`,
   * `root_not_found` (the service's root is not a directory in the commit), `too_large` (past the plan's
   * upload size), `source_refused` (the repository's grant ended), `source_changed` (the service's source
   * changed first), `rate_limited` (the plan's pushes in an hour are spent: a deployment from git counts as
   * one), `source_timed_out` or `source_failed`.
   */
  reason_code?: string | null;
  /**
   * The message the deployment was created with (for a deployment from git without one, the commit's
   * subject).
   */
  message?: string | null;
  /**
   * Why the deployment failed or was rolled back, in words (reason_code is the code).
   */
  reason?: string | null;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  activated_at?: string | null;
  /**
   * A function service's deployment's functions, once its build has run (empty before); absent for other
   * kinds.
   */
  functions?: FunctionInfo[];
}

export type DeploymentId = string;

export interface DeploymentGit {
  commit_sha?: string;
  /**
   * The branch it came from (refs/heads/…); empty for a commit deployed by its ID.
   */
  ref?: string;
  /**
   * The commit's subject; empty until its tree is made.
   */
  message?: string;
  /**
   * The commit's author; empty until its tree is made.
   */
  author?: string;
  /**
   * owner/name for GitHub sources; null for the Impulse remote.
   */
  repository?: string | null;
}

export interface DeploymentCreate {
  source: Source;
  message?: string;
  /**
   * How the request says it was made, recorded as the deployment's trigger. The client's word, never used to
   * authorize anything. Default: `api`
   */
  trigger?: "api" | "cli";
}

/**
 * Exactly one of upload, git or image.
 */
export type Source = SourceUpload | SourceGit | SourceImage;

export interface SourceUpload {
  upload: TypedId;
  /**
   * `auto` picks the source's Dockerfile, else package.json (the Node template), else deno.json(c) or a Deno
   * entrypoint (the Deno template); an executable upload is `binary`, which runs a static Linux amd64
   * executable as nobody. `functions` builds a function service's functions tree, bundling each function with
   * its imports (nothing is fetched while it runs): a function service builds with it alone (auto means it
   * there), and no other service takes it. Default: `auto`
   */
  builder?: "auto" | "node" | "deno" | "dockerfile" | "binary" | "functions";
  /**
   * Default: `Dockerfile`
   */
  dockerfile_path?: string;
  /**
   * Default: `.`
   */
  root?: string;
}

export interface SourceGit {
  /**
   * Deploy a commit of the service's git source, without a push. On the Impulse git remote: its deploy branch
   * (its head, the last commit pushed to it that went live) or a full commit ID in that branch's history (one
   * it does not hold fails the deployment with `commit_not_found`). From a connected GitHub repository: a
   * branch (its head), or a full commit ID that the service's branch or the repository's default branch
   * reaches (a commit only a fork holds is refused). The ref is resolved to one commit when the deployment is
   * made (`git.commit_sha`); its tree at the service's root is then made in an isolated git machine and built
   * as an upload is. The service's source gives the root and the builder.
   */
  git: SourceGitGit;
}

/**
 * Deploy a commit of the service's git source, without a push. On the Impulse git remote: its deploy branch
 * (its head, the last commit pushed to it that went live) or a full commit ID in that branch's history (one
 * it does not hold fails the deployment with `commit_not_found`). From a connected GitHub repository: a
 * branch (its head), or a full commit ID that the service's branch or the repository's default branch reaches
 * (a commit only a fork holds is refused). The ref is resolved to one commit when the deployment is made
 * (`git.commit_sha`); its tree at the service's root is then made in an isolated git machine and built as an
 * upload is. The service's source gives the root and the builder.
 */
export interface SourceGitGit {
  /**
   * A branch name or full commit SHA; resolved to one exact SHA at request time.
   */
  ref: string;
}

export interface SourceImage {
  /**
   * An OCI image reference: `name:tag` or `name@sha256:…` (a name without a registry is on Docker Hub). A
   * tag is resolved to its digest when the deployment builds, and the deployment runs that digest
   * (`image_digest`); the image runs as its config says (entrypoint, user, environment). Images for
   * linux/amd64.
   */
  image: string;
  /**
   * The name of one of the service's secrets holding the credentials to pull the image, as
   * `username:password` (for example a registry user and an access token that can only pull). Like every
   * variable in its scope, the service sees it too. Without it the image is pulled anonymously.
   */
  registry_secret?: string;
}

export type BuildId = string;

export interface JobPage {
  items: Job[];
  next_cursor: string | null;
}

export interface Job {
  id: TypedId;
  name: string;
  /**
   * deleted only in the answer to a retry of its create
   */
  state: "active" | "deleting" | "deleted";
  runtime: JobRuntime;
  max_runtime?: string | null;
  max_attempts: number;
  firewall_policy: string;
  bindings?: WorkloadBinding[];
  /**
   * The version its runs start from; null until one is built.
   */
  current_version: string | null;
  /**
   * The version requested last, built or not.
   */
  latest_version?: JobVersion | null;
  /**
   * Send it as If-Match to change the job only as you read it.
   */
  revision: string;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at?: string;
}

export interface JobRuntime {
  vcpu?: number;
  memory_mb?: number;
  command?: string[];
}

export interface JobVersion {
  id: JobVersionId;
  job: string;
  state: "building" | "ready" | "failed";
  /**
   * Whether the job's runs start from it.
   */
  current: boolean;
  message?: string | null;
  reason_code?: string | null;
  reason?: string | null;
  /**
   * Its build's operation.
   */
  operation?: string | null;
  build?: string | null;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at?: string;
}

export type JobVersionId = string;

/**
 * A job and its first version, built from source: an upload or an image. An image's registry_secret names one
 * of the job's secrets (its own or the environment's).
 */
export interface JobCreate {
  name: Name;
  source: Source;
  /**
   * The first version's note.
   */
  message?: string;
  runtime?: JobRuntime;
  /**
   * How long an attempt of a run may take before it is stopped (timed_out). Optional, customer-set, at most
   * 720h; there is no plan wall-clock limit.
   */
  max_runtime?: Duration | null;
  /**
   * How many times a run is made when its workload exits non-zero. Default: `1`
   */
  max_attempts?: number;
  /**
   * The environment's bindings (GET /bindings) the job's runs use, in order, taken as a service's are (their
   * egress grants joining an allowlist's pairs, and counted against it, alike); a run's own variables replace
   * them too. A run takes the job's bindings as they are when it starts, and each of its attempts boots with
   * their values as they are then.
   */
  bindings?: BindingRef[];
  /**
   * Default: `open`
   */
  firewall_policy?: string;
}

export interface JobUpdate {
  runtime?: JobRuntime;
  max_runtime?: Duration | null;
  max_attempts?: number;
  /**
   * The bindings the job's runs use, all of them, in order (an empty list, none). Runs under way keep theirs.
   */
  bindings?: BindingRef[];
  firewall_policy?: string;
}

export interface JobVersionPage {
  items: JobVersion[];
  next_cursor: string | null;
}

/**
 * A version built from source: an upload or an image. An image's registry_secret names one of the job's
 * secrets (its own or the environment's).
 */
export interface JobVersionCreate {
  source: Source;
  message?: string;
}

export interface JobRunPage {
  items: JobRun[];
  next_cursor: string | null;
}

export interface JobRun {
  id: JobRunId;
  job: string;
  /**
   * The job's current version when the run started. Every attempt runs it.
   */
  version: JobVersionId;
  /**
   * `starting`: its attempt is on its way, or the run waits to make its next. `running`: its workload runs.
   * `timed_out`: an attempt ran past the job's max_runtime.
   */
  state: "starting" | "running" | "succeeded" | "failed" | "timed_out" | "cancelled";
  trigger: "api" | "schedule";
  /**
   * The schedule whose tick started it (kept after the schedule is deleted).
   */
  schedule?: string | null;
  args: string[];
  /**
   * The run's own variables.
   */
  env: Record<string, string>;
  /**
   * The attempt under way, or the last made: 1 to the job's max_attempts.
   */
  attempt: number;
  /**
   * Attempts the platform lost (a host lost, a VM gone) and made again without using one.
   */
  attempts_lost: number;
  /**
   * The last exit an attempt of the run had: 128 plus the signal's number for one a signal ended.
   */
  exit_code?: number | null;
  /**
   * Why the run ended as it did, or why its last attempt did.
   */
  reason_code?: string | null;
  reason?: string | null;
  operation: OperationId;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  started_at?: string | null;
  /**
   * An RFC 3339 time.
   */
  finished_at?: string | null;
  /**
   * An RFC 3339 time.
   */
  updated_at: string;
}

export type JobRunId = string;

export interface JobRunStart {
  /**
   * Arguments in the image's command's place (its entrypoint kept), or after the job's `command` when it has
   * one. Each is one argument, never joined into a shell line. With the job's command, at most 256 arguments
   * and 128 KiB as JSON encodes them.
   */
  args?: string[];
  /**
   * Variables of the run's own, over the environment's and the job's of the same name. They are plain: shown
   * on the run. Secrets belong in the environment's or the job's variables.
   */
  env?: Record<string, string>;
}

export interface SchedulePage {
  items: Schedule[];
  next_cursor: string | null;
}

export interface Schedule {
  id: ScheduleId;
  job: string;
  /**
   * deleted only in the answer to a retry of its create or a change
   */
  state: "active" | "deleted";
  /**
   * Its cron, its fields as written joined by single spaces.
   */
  cron: string;
  overlap: ScheduleOverlap;
  /**
   * Whether it ticks. One whose cron ticks no more is disabled.
   */
  enabled: boolean;
  /**
   * Its next tick; null while it is disabled. An RFC 3339 time.
   */
  next_run_at: string | null;
  /**
   * The last tick it handled (when it was due), whether it started a run or not. Ticks missed while the
   * service was unavailable count as one: the last of them. An RFC 3339 time.
   */
  last_tick_at: string | null;
  /**
   * The run its last tick that started one made.
   */
  last_run: string | null;
  /**
   * The last tick that started no run, and why.
   */
  last_skip: ScheduleSkip | null;
  /**
   * Send it as If-Match to change the schedule only as you read it.
   */
  revision: string;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at: string;
}

export type ScheduleId = string;

/**
 * What a tick does while a run the schedule started has not ended: `forbid` skips the tick, `allow` starts
 * another run beside it, `replace` cancels it (its reason `replaced`) and starts its own. Default: `forbid`
 */
export type ScheduleOverlap = "forbid" | "allow" | "replace";

export interface ScheduleSkip {
  /**
   * The tick: when it was due (after an outage, the last of the ticks it stands for). An RFC 3339 time.
   */
  tick_at: string;
  /**
   * `overlap` (a run it started had not ended, overlap `forbid`), `missed` (its tick came more than an hour
   * before it could start a run), `environment_suspended`, `environment_terminated`, `environment_purged` or
   * `cron_unreadable`; a job's schedule's also `no_version`, `quota_exceeded`, `env_too_large`, `job_deleted`
   * or `out_of_policy`; a function's schedule's also `service_deleted` or `function_not_found` (its service's
   * active deployment serves no function of that name).
   */
  reason_code: string;
  reason: string | null;
}

export interface ScheduleCreate {
  cron: Cron;
  overlap?: ScheduleOverlap;
  /**
   * Default: `true`
   */
  enabled?: boolean;
}

/**
 * Five fields separated by spaces, in UTC: the minute (0-59), the hour (0-23), the day of the month (1-31),
 * the month (1-12, or JAN to DEC) and the day of the week (0-6 from Sunday, or SUN to SAT). Each field is a
 * comma-separated list of `*`, a value, or a range `a-b`, any of them with a step (`*\/15`, `0-30/10`; `5/10`
 * runs from 5 to the field's end). The days are read as cron reads them: a day field that starts with `*`
 * restricts no day, and when neither day field starts with `*`, a day that matches either is a day it ticks
 * (`0 0 *\/2 * 1` is the odd days that are Mondays; `0 0 13 * 5` is the 13th and every Friday). Nothing else
 * is taken: no seconds, no `@` names, no time zone, no `?`, `L`, `W` or `#`. A cron that ticks at no time in
 * the next five years is refused.
 */
export type Cron = string;

export interface ScheduleUpdate {
  cron?: Cron;
  overlap?: ScheduleOverlap;
  enabled?: boolean;
}

export interface FunctionSchedulePage {
  items: FunctionSchedule[];
  next_cursor: string | null;
}

export interface FunctionSchedule {
  id: ScheduleId;
  service: string;
  function: FunctionName;
  /**
   * deleted only in the answer to a retry of its create or a change
   */
  state: "active" | "deleted";
  /**
   * Its cron, its fields as written joined by single spaces.
   */
  cron: string;
  overlap: FunctionScheduleOverlap;
  /**
   * Whether it ticks. One whose cron ticks no more is disabled.
   */
  enabled: boolean;
  body: FunctionScheduleBody;
  /**
   * Its next tick; null while it is disabled. An RFC 3339 time.
   */
  next_run_at: string | null;
  /**
   * The last tick it handled (when it was due), whether it made a run or not. Ticks missed while the service
   * was unavailable count as one: the last of them. An RFC 3339 time.
   */
  last_tick_at: string | null;
  /**
   * The function run its last tick that made one made.
   */
  last_run: string | null;
  /**
   * The last tick that made no run, and why.
   */
  last_skip: ScheduleSkip | null;
  /**
   * Send it as If-Match to change the schedule only as you read it.
   */
  revision: string;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  updated_at: string;
}

/**
 * A function of the service, by its name (`main` and `functions` are never one).
 */
export type FunctionName = string;

/**
 * What a tick does while a run the schedule made has not ended: `forbid` skips the tick, `allow` makes
 * another run beside it, `replace` stops waiting for it (its state `replaced`: one not yet called is never
 * called, one whose call is open runs on) and makes its own. Default: `forbid`
 */
export type FunctionScheduleOverlap = "forbid" | "allow" | "replace";

/**
 * The body each call sends: any JSON value, at most 8 KiB, sent as given with `Content-Type:
 * application/json` (shown here as the same value, without its whitespace). None (`null`) sends `{}`.
 */
export type FunctionScheduleBody = unknown;

export interface FunctionScheduleCreate {
  function: FunctionName;
  cron: Cron;
  overlap?: FunctionScheduleOverlap;
  /**
   * Default: `true`
   */
  enabled?: boolean;
  body?: FunctionScheduleBody;
}

export interface FunctionScheduleUpdate {
  function?: FunctionName;
  cron?: Cron;
  overlap?: FunctionScheduleOverlap;
  enabled?: boolean;
  body?: FunctionScheduleBody;
}

export interface FunctionRunPage {
  items: FunctionRun[];
  next_cursor: string | null;
}

export interface FunctionRun {
  id: FunctionRunId;
  schedule: ScheduleId;
  service: string;
  function: FunctionName;
  /**
   * `pending` (made by its tick), `calling` (its call made, or being made), then `succeeded` (a 2xx answer),
   * `failed`, `lost` (never called again: the platform lost track of its call, or did not make it within an
   * hour of its tick) or `replaced` (a later tick of its schedule stopped waiting for it). A run is called at
   * most once.
   */
  state: "pending" | "calling" | "succeeded" | "failed" | "lost" | "replaced";
  /**
   * The tick it stands for. An RFC 3339 time.
   */
  tick_at: string;
  /**
   * The deployment whose instance it called; null when no call was made.
   */
  deployment: string | null;
  /**
   * The answer's HTTP status; null when none came. Its body is not kept.
   */
  status: number | null;
  /**
   * The time from its call's start to its answer's end, or to its failure.
   */
  duration_ms: number | null;
  /**
   * Why it failed, or was lost or replaced: `error_status` (the function answered other than 2xx), `timeout`,
   * `no_answer`, `answer_cut`, `bad_answer` (headers past 64 KiB, or no final status), `connect_failed`,
   * `no_instance`, `capacity` (the plan's awake capacity was taken), `function_not_found`, `service_deleted`,
   * `unavailable`, `late`, `interrupted` or `replaced`.
   */
  reason_code: string | null;
  reason: string | null;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  started_at: string | null;
  /**
   * An RFC 3339 time.
   */
  finished_at: string | null;
}

export type FunctionRunId = string;

export interface SandboxPage {
  items: Sandbox[];
  next_cursor: string | null;
}

export interface Sandbox {
  id: TypedId;
  /**
   * Its ID when it was created without a name.
   */
  name: string;
  template: string;
  state: "starting" | "running" | "suspended" | "destroying" | "destroyed" | "failed";
  /**
   * The user its commands and files act as unless a request names another.
   */
  user?: string;
  vcpu?: number;
  memory_mb?: number;
  /**
   * How long it may go without activity (a command running, or a call acting on it) before it is suspended;
   * null: never.
   */
  idle_suspend?: string | null;
  firewall_policy?: string;
  labels?: Record<string, string>;
  /**
   * An RFC 3339 time.
   */
  expires_at: string;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  last_active_at?: string;
  /**
   * Its grant as its VM booted with it (empty for a sandbox made without one).
   */
  bindings?: SandboxGrant[];
  /**
   * What it acts as (null for a sandbox made without act_as). Never the token.
   */
  act_as?: SandboxActAs | null;
}

export interface SandboxGrant {
  binding: string;
  prefix: string;
  access: "read_only" | "read_write";
  /**
   * The bound service's credential generation the sandbox's VM booted with.
   */
  generation: string;
}

/**
 * What it acts as (null for a sandbox made without act_as). Never the token.
 */
export interface SandboxActAs {
  /**
   * The auth binding it acts through, by its name when the sandbox was made.
   */
  auth_binding: string;
  /**
   * The user it acts as.
   */
  user_id: string;
  /**
   * When the token it is served ends (null once dropped). An RFC 3339 time.
   */
  expires_at: string | null;
}

export interface SandboxCreate {
  name?: Name;
  /**
   * Built-in node | deno | base, or a custom template name. Default: `base`
   */
  template?: string;
  ttl?: Duration;
  /**
   * Default: `10m`
   */
  idle_suspend?: string | null;
  vcpu?: number;
  memory_mb?: number;
  env?: Record<string, string>;
  /**
   * Names of environment secrets to inject.
   */
  secrets?: string[];
  /**
   * A scoped sandbox's grant: one per-workload storage binding of the environment, the prefix of its bucket
   * the sandbox's keys reach, and their access. A grant needs a key with compute:manage as well as
   * compute:sandbox (403 permission_denied otherwise), as a service's or a job's bindings do. The sandbox's
   * VM holds no standing key: its host serves it short-lived keys of that scope alone (an hour each, replaced
   * well before they end) at the AWS SDKs' container-credentials address, and the SDKs refresh them
   * themselves. Its firewall policy lets it reach the binding's Objects server by name at 443 (an allowlist
   * gains the server's name and its subdomains); under an allowlist, a binding whose Objects server is not on
   * 443 by name is refused. Once the binding is deleted, the sandbox holds no keys and an allowlist no longer
   * reaches the server. A binding of another kind, more than one grant, and a firewall policy that lets
   * nothing out are refused. The binding counts at its most against what the sandbox takes, as a service's
   * bindings do: variables with no room left for it are refused (422), as is an allowlist with no room left
   * for its grants and the server's names (409 quota_exceeded). Should the Objects server not answer for the
   * sandbox's first key, the create answers 503 and nothing is started (a retry, even with the same
   * Idempotency-Key, makes another); should it refuse, or no key be had for the binding, 409
   * capability_unavailable, again nothing started (a retry is answered the same).
   */
  bindings?: SandboxBindingRef[];
  /**
   * Act as one of an Impulse Auth service's users: the access token the service issued that user (yours to
   * hand in; the platform never mints or refreshes one) and the environment's auth binding of the service.
   * The service checks the token before the sandbox is made: it must be the user's own (a token issued to an
   * application acting for the user is refused), end at least a minute from now and within the hour, and end
   * no later than the sandbox does (give the sandbox a ttl that reaches it). A token refused answers 422
   * act_as_refused with the reason; the service not answering, 503 (retry). The sandbox's host serves the
   * token at the address in IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in
   * IMPULSE_ACT_AS_AUTHORIZATION, until it ends: a GET answers access_token, expires_at and user_id. The
   * token is never in the sandbox's variables, files or view. Replace it before it ends with
   * replaceSandboxActAs; stop serving it with dropSandboxActAs. The token is the user's whole credential:
   * anything running in the sandbox can read it and use it with the Auth service as the user, which includes
   * changing the user's password unless the project requires reauthentication for a password change, so
   * require it in projects that use act_as. The sandbox's firewall policy does not open the Auth service:
   * allow it if the sandbox calls the service. Dropping the token or the sandbox's end stops it being served;
   * a copy a process made stays valid until the token's own end.
   */
  act_as?: SandboxCreateActAs | null;
  /**
   * A firewall policy of the environment, or a built-in: open, none or allowlist. A sandbox keeps the policy
   * it is made with for its life, and follows each replace of it. It defaults to allowlist, the empty
   * allowlist, which is never replaced: a sandbox made without a policy resolves and reaches nothing, ever.
   * To reach the network, make the sandbox with a policy that allows what it needs. Default: `allowlist`
   */
  firewall_policy?: string;
  labels?: Record<string, string>;
}

/**
 * A scoped sandbox's grant of one of the environment's per-workload storage bindings, by its name.
 */
export interface SandboxBindingRef {
  binding: string;
  /**
   * The prefix of the binding's bucket the sandbox's keys reach: path segments of letters, digits, '.', '_'
   * and '-', each followed by '/', no segment '.' or '..'. The sandbox gets it as S3_PREFIX.
   */
  prefix: string;
  /**
   * read_only: its keys read and list the objects under the prefix, and write nothing; read_write: they also
   * write and delete there. Default: `read_only`
   */
  access?: "read_only" | "read_write";
  /**
   * Not available (refused).
   */
  schemas?: string[];
  /**
   * Not available (refused): name one prefix with prefix.
   */
  prefixes?: string[];
}

/**
 * Act as one of an Impulse Auth service's users: the access token the service issued that user (yours to hand
 * in; the platform never mints or refreshes one) and the environment's auth binding of the service. The
 * service checks the token before the sandbox is made: it must be the user's own (a token issued to an
 * application acting for the user is refused), end at least a minute from now and within the hour, and end no
 * later than the sandbox does (give the sandbox a ttl that reaches it). A token refused answers 422
 * act_as_refused with the reason; the service not answering, 503 (retry). The sandbox's host serves the token
 * at the address in IMPULSE_ACT_AS_TOKEN_URI, to a request carrying the value in
 * IMPULSE_ACT_AS_AUTHORIZATION, until it ends: a GET answers access_token, expires_at and user_id. The token
 * is never in the sandbox's variables, files or view. Replace it before it ends with replaceSandboxActAs;
 * stop serving it with dropSandboxActAs. The token is the user's whole credential: anything running in the
 * sandbox can read it and use it with the Auth service as the user, which includes changing the user's
 * password unless the project requires reauthentication for a password change, so require it in projects that
 * use act_as. The sandbox's firewall policy does not open the Auth service: allow it if the sandbox calls the
 * service. Dropping the token or the sandbox's end stops it being served; a copy a process made stays valid
 * until the token's own end.
 */
export interface SandboxCreateActAs {
  /**
   * The name of an Impulse Auth binding of the environment.
   */
  auth_binding: string;
  user_access_token: string;
}

export interface SandboxExtend {
  ttl: Duration;
}

export interface SandboxActAsReplace {
  /**
   * The auth binding the sandbox acts through.
   */
  auth_binding: string;
  /**
   * A fresh access token for the same user.
   */
  user_access_token: string;
}

export interface ExecCreate {
  /**
   * The program and its arguments (looked up on PATH), at most 128 KiB together.
   */
  command: string[];
  /**
   * The working directory: absolute, or relative to the user's home (the default).
   */
  cwd?: string;
  env?: Record<string, string>;
  /**
   * A user of the sandbox's image, by name or ID; the sandbox's default user if absent.
   */
  user?: string;
  /**
   * Keep stdin open for writeExecInput and attachExec. Default: `false`
   */
  stdin?: boolean;
  /**
   * Run on a terminal: one output stream, tty, and input typed at it. Default: `false`
   */
  tty?: boolean;
  tty_size?: TerminalSize;
  /**
   * Return once the command ends, with its output (a timeout_seconds of at most 3600). Default: `false`
   */
  wait?: boolean;
  /**
   * Default: `300`
   */
  timeout_seconds?: number;
}

export interface TerminalSize {
  /**
   * Default: `24`
   */
  rows: number;
  /**
   * Default: `80`
   */
  cols: number;
}

export interface ExecSession {
  id: ExecId;
  /**
   * `failed`: the sandbox refused the command, or never received it. `lost`: the sandbox no longer holds a
   * command whose end was not seen.
   */
  state: "starting" | "running" | "exited" | "timed_out" | "killed" | "failed" | "lost";
  exit_code?: number | null;
  /**
   * The signal that ended it (KILL for a timeout).
   */
  signal?: string | null;
  user?: string;
  tty?: boolean;
  stdin?: boolean;
  /**
   * Output, for a start that waited only: up to 1 MiB, as UTF-8 (invalid bytes replaced), each secret value
   * the sandbox was given shown as `[redacted]`, as `startExec` says. Read binary output from the stream.
   */
  stdout?: string | null;
  stderr?: string | null;
  /**
   * More output than was returned, or some missed.
   */
  truncated?: boolean;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * An RFC 3339 time.
   */
  started_at?: string | null;
  /**
   * An RFC 3339 time.
   */
  finished_at?: string | null;
}

export type ExecId = string;

export interface ExecInput {
  /**
   * 1 byte to 512 KiB, base64-encoded.
   */
  data?: string;
  /**
   * Close standard input once data is written. Default: `false`
   */
  close?: boolean;
}

export interface ExecInputResult {
  /**
   * How much of data the command took (for a retry, its first attempt's).
   */
  accepted: number;
  /**
   * How much of standard input the command has taken in all.
   */
  written: number;
  closed: boolean;
}

export interface ExecSignal {
  signal: "TERM" | "KILL" | "INT" | "HUP" | "QUIT" | "USR1" | "USR2";
}

export interface ListFilesResponse {
  /**
   * The directory's absolute path.
   */
  path: string;
  entries: FileEntry[];
  unlisted: number;
  partial: boolean;
}

export interface FileEntry {
  name: string;
  /**
   * Its absolute path.
   */
  path: string;
  type: "file" | "dir" | "symlink" | "other";
  size_bytes: number;
  /**
   * Permission bits, with setuid, setgid and sticky (0644 is 420).
   */
  mode: number;
  uid: number;
  gid: number;
  /**
   * The owner's name, or its numeric ID when it has none.
   */
  owner: string;
  group: string;
  /**
   * An RFC 3339 time.
   */
  modified_at: string;
  symlink_target: string | null;
}

export interface MakeDirectoryRequest {
  /**
   * Absolute, or relative to the user's home.
   */
  path: string;
  /**
   * The user it acts as (the sandbox's default user when absent).
   */
  user?: string;
  /**
   * Default: `true`
   */
  parents?: boolean;
}

export interface MakeDirectoryResult {
  created: boolean;
}

export interface RenameFileRequest {
  from: string;
  to: string;
  user?: string;
  /**
   * Default: `true`
   */
  overwrite?: boolean;
}

export interface ListPortsResponse {
  items: ExposedPort[];
}

export interface ExposedPort {
  port: number;
  url: string;
  public: boolean;
  /**
   * An RFC 3339 time.
   */
  created_at: string;
  /**
   * When a private port's token expires, if it was given an expiry; the gateways refuse it from then on and
   * cut what it let in. Gateways go by their own clocks, kept in step to within a second or so. An RFC 3339
   * time.
   */
  token_expires_at?: string;
  /**
   * A private port's access token, in the answer that minted it and never again. Send it in the
   * Impulse-Preview-Token request header.
   */
  access_token?: string;
}

export interface ExposePortRequest {
  port: number;
  /**
   * Default: `false`
   */
  public?: boolean;
  /**
   * When the token this request mints expires, from now: 10s up to the sandbox's remaining life. Not for a
   * public port, nor for a port already private, whose token is kept (rotate it instead).
   */
  token_ttl?: Duration;
}

export interface RotatePortTokenRequest {
  /**
   * When the new token expires, from now. 10s up to the sandbox's remaining life.
   */
  token_ttl?: Duration;
}

export interface ListTemplatesResponse {
  items: Template[];
  next_cursor: string | null;
}

export interface Template {
  /**
   * A custom template's ID: the resource_id of its build operations.
   */
  id?: TypedId;
  name: string;
  kind: "builtin" | "custom";
  /**
   * `ready` once a build gave it an image (a rebuild on its way keeps it ready); `building` while it has none
   * and a build is on its way; `failed` when it has none and its last build failed.
   */
  state: "building" | "ready" | "failed";
  description?: string;
  /**
   * The user a sandbox's commands and files act as by default.
   */
  user: string;
  /**
   * An RFC 3339 time.
   */
  created_at?: string;
  /**
   * An RFC 3339 time.
   */
  updated_at?: string;
  /**
   * A custom template's latest build.
   */
  build?: TemplateBuild;
}

/**
 * A custom template's latest build.
 */
export interface TemplateBuild {
  id: TypedId;
  state: "queued" | "building" | "stopping" | "collected" | "exported" | "succeeded" | "failed";
  reason_code?: string | null;
  message?: string | null;
  /**
   * An RFC 3339 time.
   */
  finished_at?: string | null;
}

export interface CreateTemplateRequest {
  name: Name;
  /**
   * An upload built with its Dockerfile (builder `dockerfile`, the default here), or an image, whose
   * `registry_secret` names one of the environment's secrets. A git source is refused.
   */
  source: Source;
  /**
   * The user a sandbox's commands and files act as by default, by name or ID (an image's USER is not read).
   * Default: `root`
   */
  user?: string;
  description?: string;
}

export interface ListEnvVarsResponse {
  items: EnvVar[];
}

export interface EnvVar {
  name: string;
  scope: string;
  secret: boolean;
  /**
   * Null for secrets — values are write-only.
   */
  value?: string | null;
  /**
   * A cloaked secret's hosts and headers, and the placeholder its workloads hold.
   */
  cloak?: EnvVarCloak | null;
  /**
   * An RFC 3339 time.
   */
  updated_at?: string;
}

/**
 * A cloaked secret's hosts and headers, and the placeholder its workloads hold.
 */
export interface EnvVarCloak {
  hosts: string[];
  headers: string[];
  placeholder: string;
}

export interface SetEnvVarRequest {
  /**
   * At most 32 KiB as UTF-8, without NUL.
   */
  value: string;
  /**
   * Default: `false`
   */
  secret?: boolean;
  /**
   * Cloaked secret (requires secret=true). The workload sees only a placeholder; the host egress proxy puts
   * the real value into the request headers named here, and only on TLS requests to these hosts, verified for
   * their names. The workload then trusts an Impulse certificate authority for these hosts alone. A response
   * is read for the value (its headers, trailers and body; as sent, as JSON writes it, percent-encoded, and
   * in base64), which is put back to the placeholder; its body comes uncompressed, whole (a range request is
   * answered whole) and without the digests a host makes of it, and one the proxy cannot read is refused
   * (502). A host that echoes the value in another form would show it to the workload, so name only hosts
   * that do not, and cloak a random key, never a password a person chose. The value is 8 to 8192 bytes of
   * header text, with no space or tab at either end, and does not end within an escape (%, % and a hex digit,
   * a backslash, or a \u escape cut short). An environment's cloaked secrets are at most 32, naming at most
   * 32 hosts (4 KiB of names), and 48 KiB together, each counted with its hosts and headers. Omitted, a
   * secret keeps the cloak it has (its new value held to the same rules); null sets it without one.
   */
  cloak?: SetEnvVarRequestCloak | null;
  /**
   * Default: `next_deploy`
   */
  apply?: "next_deploy" | "restart";
}

/**
 * Cloaked secret (requires secret=true). The workload sees only a placeholder; the host egress proxy puts the
 * real value into the request headers named here, and only on TLS requests to these hosts, verified for their
 * names. The workload then trusts an Impulse certificate authority for these hosts alone. A response is read
 * for the value (its headers, trailers and body; as sent, as JSON writes it, percent-encoded, and in base64),
 * which is put back to the placeholder; its body comes uncompressed, whole (a range request is answered
 * whole) and without the digests a host makes of it, and one the proxy cannot read is refused (502). A host
 * that echoes the value in another form would show it to the workload, so name only hosts that do not, and
 * cloak a random key, never a password a person chose. The value is 8 to 8192 bytes of header text, with no
 * space or tab at either end, and does not end within an escape (%, % and a hex digit, a backslash, or a \u
 * escape cut short). An environment's cloaked secrets are at most 32, naming at most 32 hosts (4 KiB of
 * names), and 48 KiB together, each counted with its hosts and headers. Omitted, a secret keeps the cloak it
 * has (its new value held to the same rules); null sets it without one.
 */
export interface SetEnvVarRequestCloak {
  /**
   * Exact host names, never an address, a wildcard or a public suffix.
   */
  hosts: string[];
  /**
   * The request headers the value goes in. Default Authorization.
   */
  headers?: string[];
}

export interface ListBindingsResponse {
  items: Binding[];
}

export interface Binding {
  name: string;
  service_type: string;
  env_names: string[];
  /**
   * The variables that are not secrets; every other one is a secret, never shown.
   */
  plain_names: string[];
  /**
   * static: the variables are the credential. proxied: a database the workload reaches through its host's
   * proxy at 169.254.42.42:5432, which signs in to the server for it; the workload's variables (DATABASE_URL
   * and the PG* ones) name the proxy and hold no password, which never reaches the workload. Keep the URL as
   * given: the leg to the proxy stays inside the host (sslmode=disable). A client that asks for TLS without
   * verifying it (sslmode=require) gets it; one that verifies the proxy's certificate (verify-ca,
   * verify-full) does not connect, and neither does one that insists on making the sign-in itself
   * (channel_binding=require). per_workload: object storage the workload holds no standing key for. Its host
   * serves it short-lived keys of its own, limited to the bucket (or to the prefix its opt-in names), at the
   * address the AWS SDKs ask for container credentials (AWS_CONTAINER_CREDENTIALS_RELATIVE_URI, with
   * AWS_CONTAINER_AUTHORIZATION_TOKEN), and its AWS SDK fetches and refreshes them by itself: an S3 client
   * built with no keys of its own works as it is. AWS_ENDPOINT_URL_S3 names the server. A workload that sets
   * AWS_ACCESS_KEY_ID itself uses that key instead. With a prefix, a listing must name it, HeadBucket is
   * refused, and a missing object may answer 403 rather than 404; a URL a key presigns lasts no longer than
   * the key.
   */
  credential_mode: "static" | "proxied" | "per_workload";
  /**
   * The bound service's credential generation the binding has now.
   */
  generation: string;
  /**
   * An RFC 3339 time.
   */
  updated_at: string;
}

export interface ListFirewallPoliciesResponse {
  items: FirewallPolicy[];
}

/**
 * A firewall policy as FirewallPolicyWrite describes it, with its revision, whether it is built in, what
 * every policy blocks, and its warnings.
 */
export interface FirewallPolicy {
  name: Name;
  mode: "open" | "allowlist" | "none";
  allow: string[];
  /**
   * Moves on with each replace that changes the policy; PUT takes it in If-Match. A built-in is at 0.
   */
  revision: string;
  /**
   * open, none and allowlist (the empty allowlist: every name refused at once, nothing out) are built in:
   * never replaced or deleted.
   */
  builtin: boolean;
  always_blocked: string[];
  /**
   * What an entry may allow beyond what it reads as (a wildcard under a wildcard-DNS service).
   */
  warnings?: string[];
}

/**
 * An egress firewall policy: open (the internet), none (nothing out, not even DNS) or an allowlist, which
 * lets a workload resolve and reach only the names it lists, at 80 and 443, and the IPv4 addresses and ports
 * it lists. Whatever the policy, private, shared, loopback, link-local and metadata addresses, multicast,
 * outbound port 25 and IPv6 are blocked (always_blocked). Allowing a name trusts that name's DNS: a workload
 * that controls an allowed name's DNS can point it at any public address and reach that address at the name's
 * ports. A headless browser reaches an allowlisted name over HTTPS only with encrypted client hello turned
 * off (Chrome: --disable-features=EncryptedClientHello).
 */
export interface FirewallPolicyWrite {
  /**
   * Not open, none or allowlist: the built-in policies have those names.
   */
  name: Name;
  mode: "open" | "allowlist" | "none";
  /**
   * An allowlist's entries (open and none have none): a host name, allowed at 443 (api.openai.com); a host
   * name at 80 or 443 (example.org:80); *. and a name of two labels or more, for every name under it, never
   * the name itself (*.example.com); or a public IPv4 address and TCP port (203.0.113.10:5432), for traffic
   * that is not HTTP or HTTPS. A name at any other port is refused. Names are taken in lowercase, and an
   * entry given twice is kept once. A wildcard under a wildcard-DNS service (nip.io, sslip.io and the like)
   * is accepted with a warning: it lets the workload reach any public address.
   */
  allow?: string[];
}

export interface Usage {
  /**
   * An RFC 3339 time.
   */
  period_start: string;
  /**
   * An RFC 3339 time.
   */
  period_end: string;
  used: UsageUsed;
  limits: Limits;
}

export interface UsageUsed {
  /**
   * Awake vCPU-seconds: each instance's awake time times its vCPUs (builders excluded).
   */
  vcpu_seconds?: number;
  /**
   * Awake memory in GiB times seconds.
   */
  memory_gb_seconds?: number;
  /**
   * Sandboxes' awake seconds.
   */
  sandbox_seconds?: number;
  /**
   * Job runs' awake seconds, each attempt's.
   */
  job_seconds?: number;
  /**
   * Build time, each build from its start to its end.
   */
  build_seconds?: number;
  /**
   * Bytes the environment's workloads sent.
   */
  egress_bytes?: number;
  /**
   * The largest awake vCPU count this period, as concurrent_vcpu counts it.
   */
  concurrent_vcpu_peak?: number;
  /**
   * Disk kept now, in GiB: the memory snapshots its instances keep on their hosts and the images of each
   * service's active and previous deployments and of each job's current version.
   */
  disk_gb?: number;
}

export interface SourceConfig {
  type: "none" | "git_push" | "github";
  branch: string;
  root: string;
  builder?: string;
  repository?: string | null;
  auto_deploy?: boolean | null;
  /**
   * For git_push, the Impulse remote (the CLI writes it into the repo).
   */
  remote_url?: string | null;
  last_deployed_commit?: string | null;
  revision: string;
}

export type SourceConfigWrite = SourceConfigWriteGitPush | SourceConfigWriteGithub;

export interface SourceConfigWriteGitPush {
  type: "git_push";
  /**
   * Default: `main`
   */
  branch?: string;
  /**
   * Default: `.`
   */
  root?: string;
  /**
   * Default: `auto`
   */
  builder?: "auto" | "node" | "deno" | "dockerfile" | "binary";
}

export interface SourceConfigWriteGithub {
  type: "github";
  /**
   * owner/name, one this environment's bindings grant.
   */
  repository: string;
  /**
   * The branch whose pushes deploy: the repository's default branch when not given.
   */
  branch?: string;
  /**
   * Default: `.`
   */
  root?: string;
  /**
   * Default: `true`
   */
  auto_deploy?: boolean;
  /**
   * Default: `auto`
   */
  builder?: "auto" | "node" | "deno" | "dockerfile" | "binary";
}

export interface CreateGithubInstallLinkResponse {
  url: string;
  /**
   * An RFC 3339 time.
   */
  expires_at: string;
}

export interface ListGithubInstallationsResponse {
  items: ListGithubInstallationsResponseItemsItem[];
}

export interface ListGithubInstallationsResponseItemsItem {
  installation_id: number;
  account: string;
  repository_selection: "all" | "selected";
  suspended?: boolean;
}

export interface ListGithubRepositoriesResponse {
  items: ListGithubRepositoriesResponseItemsItem[];
  next_cursor: string | null;
}

export interface ListGithubRepositoriesResponseItemsItem {
  full_name: string;
  default_branch: string;
  private?: boolean;
}

export interface ListAuditEventsResponse {
  items: AuditEvent[];
  next_cursor: string | null;
}

/**
 * One change in the environment, or a known key's refusal. A request taken whose work goes on (outcome
 * allowed) names its operation, and that operation's end is a second event: the same action, request ID and
 * operation, by system, succeeded or failed with its reason. A command's end is sandbox.exec.end. A key's
 * refusals of one action are one event a minute. Events are kept 90 days, and go with the environment's
 * purge.
 *
 * Actions. By a key or a sandbox's access token: upload.create; service.create, service.update,
 * service.delete, service.restart, service.source.set; deployment.create (a git push's too),
 * deployment.activate; env.set, env.unset; github.install_link.create, github.installation.bind (confirmed in
 * the installer's browser, through the key's link; refused, installation_not_yours),
 * github.installation.unbind; sandbox.create, sandbox.destroy, sandbox.suspend, sandbox.resume,
 * sandbox.extend, sandbox.act_as.replace, sandbox.act_as.drop, sandbox.exec, sandbox.exec.signal,
 * sandbox.files.write, sandbox.files.delete, sandbox.files.mkdir, sandbox.files.rename, sandbox.port.expose,
 * sandbox.port.unexpose, sandbox.port.rotate_token, sandbox.envd_token; template.build, template.delete;
 * job.create, job.update, job.delete, job.version.create, job.run, job.run.cancel; schedule.create,
 * schedule.update, schedule.delete; firewall_policy.create, firewall_policy.replace, firewall_policy.delete.
 * Refused, also sandbox.exec.input and sandbox.exec.resize. By the platform: environment.provision,
 * environment.change_policy, environment.suspend, environment.unsuspend, environment.terminate,
 * environment.restore, environment.reconcile, key.create, key.revoke, binding.put, binding.delete. By
 * support: env.set, env.unset, upload.create, service.create, service.delete, environment.create,
 * deployment.create, deployment.activate, instance.create, instance.start, instance.stop, instance.suspend,
 * instance.resume, instance.destroy. By the system: each operation's end, sandbox.exec.end,
 * deployment.activated, deployment.rolled_back, sandbox.expire, deployment.create (a GitHub push's, on its
 * delivery), github.installation.unbind (its installation deleted on GitHub).
 */
export interface AuditEvent {
  /**
   * The event (aud_…).
   */
  id: string;
  /**
   * When the event was recorded. An RFC 3339 time.
   */
  occurred_at: string;
  action: string;
  /**
   * The resource; a variable as scope/NAME; null for the environment itself.
   */
  resource_id: string | null;
  /**
   * Who: a key's ID and name; a sandbox's ID (access token); platform, and the kind and ID the provider gave;
   * support; system.
   */
  actor: string;
  actor_type: "key" | "sandbox_token" | "platform" | "support" | "system";
  outcome: "allowed" | "denied" | "failed" | "succeeded";
  request_id: string;
  /**
   * The operation an allowed event began and its end closes.
   */
  operation_id: string | null;
  /**
   * Why it failed, was refused or happened: permission, key_revoked, key_expired, nonzero_exit, ttl, …
   */
  reason_code: string | null;
}

export interface Problem {
  type: string;
  title: string;
  status: number;
  detail?: string;
  instance?: string;
  code: "invalid_request" | "invalid_params" | "unsupported_media_type" | "payload_too_large" | "unauthenticated" | "permission_denied" | "source_denied" | "resource_not_found" | "name_conflict" | "precondition_failed" | "idempotency_conflict" | "idempotency_key_required" | "lifecycle_conflict" | "environment_suspended" | "capability_unavailable" | "quota_exceeded" | "rate_limited" | "build_failed" | "deploy_unhealthy" | "rolled_back" | "sandbox_expired" | "exec_timeout" | "act_as_refused" | "secret_already_issued" | "internal_error" | "service_unavailable";
  request_id?: string;
  retryable?: boolean;
  retry_after?: number | null;
  resource_id?: string | null;
  operation_id?: string | null;
  limit?: ProblemLimit | null;
  invalid_params?: ProblemInvalidParamsItem[];
}

export interface ProblemLimit {
  name?: string;
  value?: number;
}

export interface ProblemInvalidParamsItem {
  name: string;
  code: string;
  guidance?: string;
}

/** The Compute API's operations, one method each: what the SDK's helpers are built on. */
export class Api {
  constructor(private readonly transport: Transport) {}

  /**
   * The calling key's environment, plan limits and current usage.
   *
   * Needs `compute:read`.
   */
  getEnvironment(options?: RequestOptions): Promise<Environment> {
    return this.transport.request({ operation: "getEnvironment", method: "GET", path: `/environment`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Environment>;
  }

  /**
   * Reserve a source upload and receive a single-use presigned PUT URL.
   *
   * Needs `compute:deploy`.
   */
  createUpload(body: CreateUploadRequest, options?: RequestOptions): Promise<Upload> {
    return this.transport.request({ operation: "createUpload", method: "POST", path: `/uploads`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Upload>;
  }

  /**
   * List services.
   *
   * Needs `compute:read`.
   */
  listServices(query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<ServicePage> {
    return this.transport.request({ operation: "listServices", method: "GET", path: `/services`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ServicePage>;
  }

  /**
   * Create a service (an HTTP workload or a function service). Deploy separately.
   *
   * Needs `compute:manage`.
   */
  createService(body: ServiceCreate, options?: RequestOptions): Promise<Service> {
    return this.transport.request({ operation: "createService", method: "POST", path: `/services`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Service>;
  }

  /**
   * Get service.
   *
   * Needs `compute:read`.
   */
  getService(service: string, options?: RequestOptions): Promise<Service> {
    return this.transport.request({ operation: "getService", method: "GET", path: `/services/${encodeURIComponent(String(service))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Service>;
  }

  /**
   * Update scaling, idle behaviour, health check, bindings or firewall policy. Name and kind are immutable.
   *
   * Needs `compute:manage`.
   */
  updateService(service: string, body: ServiceUpdate, options?: RequestOptions & { ifMatch?: string }): Promise<Operation> {
    return this.transport.request({ operation: "updateService", method: "PATCH", path: `/services/${encodeURIComponent(String(service))}`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "operation", headers: { "If-Match": options?.ifMatch } }, options) as Promise<Operation>;
  }

  /**
   * Delete service.
   *
   * Needs `compute:manage`.
   */
  deleteService(service: string, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "deleteService", method: "DELETE", path: `/services/${encodeURIComponent(String(service))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Restart service.
   *
   * Needs `compute:deploy`.
   */
  restartService(service: string, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "restartService", method: "POST", path: `/services/${encodeURIComponent(String(service))}/actions/restart`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * List deployments.
   *
   * Needs `compute:read`.
   */
  listDeployments(service: string, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<DeploymentPage> {
    return this.transport.request({ operation: "listDeployments", method: "GET", path: `/services/${encodeURIComponent(String(service))}/deployments`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<DeploymentPage>;
  }

  /**
   * Build (if needed) and roll out a new deployment, with health-gated automatic rollback.
   *
   * Needs `compute:deploy`.
   */
  createDeployment(service: string, body: DeploymentCreate, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "createDeployment", method: "POST", path: `/services/${encodeURIComponent(String(service))}/deployments`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Get deployment.
   *
   * Needs `compute:read`.
   */
  getDeployment(service: string, deployment: DeploymentId, options?: RequestOptions): Promise<Deployment> {
    return this.transport.request({ operation: "getDeployment", method: "GET", path: `/services/${encodeURIComponent(String(service))}/deployments/${encodeURIComponent(String(deployment))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Deployment>;
  }

  /**
   * Roll back (or forward) to an existing deployment.
   *
   * Its instances take the service's firewall policy as it is now. Refused with 409 quota_exceeded when that
   * policy is an allowlist without room for the deployment's bindings' egress grants, each binding counted at
   * its most.
   *
   * Needs `compute:deploy`.
   */
  activateDeployment(service: string, deployment: DeploymentId, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "activateDeployment", method: "POST", path: `/services/${encodeURIComponent(String(service))}/deployments/${encodeURIComponent(String(deployment))}/actions/activate`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Stream build logs.
   *
   * Needs `compute:read`.
   */
  streamBuildLogs(build: BuildId, query?: { follow?: boolean; cursor?: string; limit?: number }, options?: RequestOptions & { lastEventId?: string }): Promise<Response> {
    return this.transport.request({ operation: "streamBuildLogs", method: "GET", path: `/builds/${encodeURIComponent(String(build))}/logs`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "raw", headers: { "Last-Event-ID": options?.lastEventId } }, options) as Promise<Response>;
  }

  /**
   * List jobs.
   *
   * Needs `compute:read`.
   */
  listJobs(query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<JobPage> {
    return this.transport.request({ operation: "listJobs", method: "GET", path: `/jobs`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<JobPage>;
  }

  /**
   * Create a job, and build its first version from its source.
   *
   * Needs `compute:manage`.
   */
  createJob(body: JobCreate, options?: RequestOptions): Promise<Job> {
    return this.transport.request({ operation: "createJob", method: "POST", path: `/jobs`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Job>;
  }

  /**
   * Get job.
   *
   * Needs `compute:read`.
   */
  getJob(job: string, options?: RequestOptions): Promise<Job> {
    return this.transport.request({ operation: "getJob", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Job>;
  }

  /**
   * Change a job's runtime, limits or firewall policy; its next run takes them. Name and versions are changed
   * elsewhere.
   *
   * Needs `compute:manage`.
   */
  updateJob(job: string, body: JobUpdate, options?: RequestOptions & { ifMatch?: string }): Promise<Job> {
    return this.transport.request({ operation: "updateJob", method: "PATCH", path: `/jobs/${encodeURIComponent(String(job))}`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: { "If-Match": options?.ifMatch } }, options) as Promise<Job>;
  }

  /**
   * Delete job.
   *
   * Needs `compute:manage`.
   */
  deleteJob(job: string, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "deleteJob", method: "DELETE", path: `/jobs/${encodeURIComponent(String(job))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * List a job's versions, newest first.
   *
   * Needs `compute:read`.
   */
  listJobVersions(job: string, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<JobVersionPage> {
    return this.transport.request({ operation: "listJobVersions", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/versions`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<JobVersionPage>;
  }

  /**
   * Build a new version of the job from a source; once built, its runs start from it.
   *
   * Needs `compute:deploy`.
   */
  createJobVersion(job: string, body: JobVersionCreate, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "createJobVersion", method: "POST", path: `/jobs/${encodeURIComponent(String(job))}/versions`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Get a version of the job.
   *
   * Needs `compute:read`.
   */
  getJobVersion(job: string, version: JobVersionId, options?: RequestOptions): Promise<JobVersion> {
    return this.transport.request({ operation: "getJobVersion", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/versions/${encodeURIComponent(String(version))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<JobVersion>;
  }

  /**
   * List a job's runs, newest first (each kept 30 days after it ends).
   *
   * Needs `compute:read`.
   */
  listJobRuns(job: string, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<JobRunPage> {
    return this.transport.request({ operation: "listJobRuns", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/runs`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<JobRunPage>;
  }

  /**
   * Start a run of the job's current version.
   *
   * The run's first attempt is admitted against the environment's awake capacity as it starts: over it, the
   * start is refused (`429 quota_exceeded`) and nothing waits for room. The operation's resource is the run;
   * it settles when the run ends. A job should be safe to run again: a run whose attempt the platform loses
   * is made again.
   *
   * Needs `compute:deploy`.
   */
  startJobRun(job: string, body?: JobRunStart, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "startJobRun", method: "POST", path: `/jobs/${encodeURIComponent(String(job))}/runs`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Get a run of the job.
   *
   * Needs `compute:read`.
   */
  getJobRun(job: string, run: JobRunId, options?: RequestOptions): Promise<JobRun> {
    return this.transport.request({ operation: "getJobRun", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/runs/${encodeURIComponent(String(run))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<JobRun>;
  }

  /**
   * Cancel a run. Its attempt's workload is stopped and the run ends cancelled; a run that has ended is left
   * as it is.
   *
   * Needs `compute:deploy`.
   */
  cancelJobRun(job: string, run: JobRunId, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "cancelJobRun", method: "POST", path: `/jobs/${encodeURIComponent(String(job))}/runs/${encodeURIComponent(String(run))}/actions/cancel`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * List the job's schedules, newest first.
   *
   * Needs `compute:read`.
   */
  listSchedules(job: string, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<SchedulePage> {
    return this.transport.request({ operation: "listSchedules", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/schedules`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<SchedulePage>;
  }

  /**
   * Create a schedule that starts a run of the job at each tick of its cron.
   *
   * A tick starts a run of the job's current version, as a run's start does (its arguments and variables its
   * job's and its environment's), or is skipped, with the reason kept on the schedule: while a run the
   * schedule started has not ended and its overlap is `forbid`; while the environment is suspended; before
   * the job has a version; over the plan's awake capacity (nothing waits for room). A tick fires within a few
   * seconds of its minute. Ticks missed while the service was unavailable are fired as one when it is back,
   * if the last of them is less than an hour late. The environment's plan bounds its schedules across its
   * jobs (`schedules`).
   *
   * Needs `compute:manage`.
   */
  createSchedule(job: string, body: ScheduleCreate, options?: RequestOptions): Promise<Schedule> {
    return this.transport.request({ operation: "createSchedule", method: "POST", path: `/jobs/${encodeURIComponent(String(job))}/schedules`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Schedule>;
  }

  /**
   * Get a schedule of the job.
   *
   * Needs `compute:read`.
   */
  getSchedule(job: string, schedule: ScheduleId, options?: RequestOptions): Promise<Schedule> {
    return this.transport.request({ operation: "getSchedule", method: "GET", path: `/jobs/${encodeURIComponent(String(job))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Schedule>;
  }

  /**
   * Change a schedule's cron, overlap or whether it ticks.
   *
   * A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. Its runs under
   * way are left as they are. Send its `revision` as `If-Match` to change it only as you read it.
   *
   * Needs `compute:manage`.
   */
  updateSchedule(job: string, schedule: ScheduleId, body: ScheduleUpdate, options?: RequestOptions & { ifMatch?: string }): Promise<Schedule> {
    return this.transport.request({ operation: "updateSchedule", method: "PATCH", path: `/jobs/${encodeURIComponent(String(job))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: { "If-Match": options?.ifMatch } }, options) as Promise<Schedule>;
  }

  /**
   * Delete a schedule. It ticks no more; the runs it started go on to their end.
   *
   * `204`, and again for one deleted already.
   *
   * Needs `compute:manage`.
   */
  deleteSchedule(job: string, schedule: ScheduleId, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "deleteSchedule", method: "DELETE", path: `/jobs/${encodeURIComponent(String(job))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * List the function service's schedules, newest first.
   *
   * Needs `compute:read`.
   */
  listFunctionSchedules(service: string, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<FunctionSchedulePage> {
    return this.transport.request({ operation: "listFunctionSchedules", method: "GET", path: `/services/${encodeURIComponent(String(service))}/schedules`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<FunctionSchedulePage>;
  }

  /**
   * Create a schedule that calls one of the function service's functions at each tick of its cron.
   *
   * A tick makes a run of the function: a call of `POST /{function}` with the schedule's body (`{}` when it
   * has none) and `Content-Type: application/json`, made by the platform, at most once. The call carries
   * `X-Impulse-Schedule` (the schedule's ID), which only the platform sets, and no credential: no
   * `Authorization` and no `apikey`, whether or not the function verifies its callers. A function that reads
   * its caller's `Authorization` finds none; use the service-role key its auth binding gives. A tick is
   * skipped, with the reason kept on the schedule: while a run it made has not ended and its overlap is
   * `forbid` (with `allow`, while ten have not); while the environment is suspended; while the service's
   * active deployment serves no function of that name. A tick fires within a few seconds of its minute; ticks
   * missed while the platform was unavailable are fired as one when it is back, if the last of them is less
   * than an hour late. An environment has a few calls open at once at most: a run waits its turn, and one not
   * called within an hour of its tick is lost. Only a function service takes schedules (`409`
   * `capability_unavailable` otherwise), and only a function its active deployment serves (any valid name
   * before its first deployment). The environment's plan bounds its schedules across its jobs and its
   * functions (`schedules`). A retry with the same `Idempotency-Key` whose body differs only in whitespace is
   * the same request.
   *
   * Needs `compute:manage`.
   */
  createFunctionSchedule(service: string, body: FunctionScheduleCreate, options?: RequestOptions): Promise<FunctionSchedule> {
    return this.transport.request({ operation: "createFunctionSchedule", method: "POST", path: `/services/${encodeURIComponent(String(service))}/schedules`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<FunctionSchedule>;
  }

  /**
   * Get a schedule of the function service.
   *
   * Needs `compute:read`.
   */
  getFunctionSchedule(service: string, schedule: ScheduleId, options?: RequestOptions): Promise<FunctionSchedule> {
    return this.transport.request({ operation: "getFunctionSchedule", method: "GET", path: `/services/${encodeURIComponent(String(service))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<FunctionSchedule>;
  }

  /**
   * Change a function's schedule's function, cron, overlap, body or whether it ticks.
   *
   * A new cron, or the schedule enabled, sets its next tick from now; disabled, it has none. A new function
   * must be one the service's active deployment serves. A new body is what its next calls send (`null`:
   * none). Its runs under way are left as they are. Send its `revision` as `If-Match` to change it only as
   * you read it.
   *
   * Needs `compute:manage`.
   */
  updateFunctionSchedule(service: string, schedule: ScheduleId, body: FunctionScheduleUpdate, options?: RequestOptions & { ifMatch?: string }): Promise<FunctionSchedule> {
    return this.transport.request({ operation: "updateFunctionSchedule", method: "PATCH", path: `/services/${encodeURIComponent(String(service))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: { "If-Match": options?.ifMatch } }, options) as Promise<FunctionSchedule>;
  }

  /**
   * Delete a function's schedule. It ticks no more; the runs it made go on to their end.
   *
   * `204`, and again for one deleted already. Deleting the service deletes its schedules.
   *
   * Needs `compute:manage`.
   */
  deleteFunctionSchedule(service: string, schedule: ScheduleId, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "deleteFunctionSchedule", method: "DELETE", path: `/services/${encodeURIComponent(String(service))}/schedules/${encodeURIComponent(String(schedule))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * List the schedule's function runs, newest first.
   *
   * A run is kept for 30 days after it ends, and stays readable here when its schedule is deleted.
   *
   * Needs `compute:read`.
   */
  listFunctionRuns(service: string, schedule: ScheduleId, query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<FunctionRunPage> {
    return this.transport.request({ operation: "listFunctionRuns", method: "GET", path: `/services/${encodeURIComponent(String(service))}/schedules/${encodeURIComponent(String(schedule))}/runs`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<FunctionRunPage>;
  }

  /**
   * Get a run of the schedule.
   *
   * Needs `compute:read`.
   */
  getFunctionRun(service: string, schedule: ScheduleId, run: FunctionRunId, options?: RequestOptions): Promise<FunctionRun> {
    return this.transport.request({ operation: "getFunctionRun", method: "GET", path: `/services/${encodeURIComponent(String(service))}/schedules/${encodeURIComponent(String(schedule))}/runs/${encodeURIComponent(String(run))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<FunctionRun>;
  }

  /**
   * List sandboxes.
   *
   * Needs `compute:read`.
   */
  listSandboxes(query?: { cursor?: string; limit?: number; label?: string }, options?: RequestOptions): Promise<SandboxPage> {
    return this.transport.request({ operation: "listSandboxes", method: "GET", path: `/sandboxes`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<SandboxPage>;
  }

  /**
   * Create a sandbox from a template (a snapshot restore, not a cold boot). Returns when ready.
   *
   * Needs `compute:sandbox`.
   */
  createSandbox(body: SandboxCreate, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "createSandbox", method: "POST", path: `/sandboxes`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Get sandbox.
   *
   * Needs `compute:read`.
   */
  getSandbox(sandbox: string, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "getSandbox", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Destroy sandbox.
   *
   * Needs `compute:sandbox`.
   */
  destroySandbox(sandbox: string, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "destroySandbox", method: "DELETE", path: `/sandboxes/${encodeURIComponent(String(sandbox))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Snapshot memory + disk and release the sandbox's RAM. State is retained on its host until TTL.
   *
   * Needs `compute:sandbox`.
   */
  suspendSandbox(sandbox: string, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "suspendSandbox", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/actions/suspend`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Resume sandbox.
   *
   * Needs `compute:sandbox`.
   */
  resumeSandbox(sandbox: string, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "resumeSandbox", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/actions/resume`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Make the sandbox expire its TTL from now, within its plan's maximum lifetime from its creation.
   *
   * Needs `compute:sandbox`.
   */
  extendSandbox(sandbox: string, body: SandboxExtend, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "extendSandbox", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/actions/extend`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Give a sandbox made with act_as another access token for its user.
   *
   * The token is checked as a create's is (422 act_as_refused when it is refused, 503 when the Auth service
   * does not answer), and must be for the auth binding and the user the sandbox was made with. The sandbox's
   * host then serves it in place of the one before, within seconds; a copy of that one a process made stays
   * valid until its own end. The token it is served already, handed in again, changes nothing. A sandbox
   * holds at most 16 tokens that have not ended: another is refused (429 rate_limited) until one ends. A
   * sandbox made without act_as takes none (409 lifecycle_conflict): what a sandbox acts as is fixed when it
   * is made. When replacements cross, the last to be accepted is served.
   *
   * Needs `compute:sandbox`.
   */
  replaceSandboxActAs(sandbox: string, body: SandboxActAsReplace, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "replaceSandboxActAs", method: "PUT", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/act_as`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Stop serving a sandbox's act_as token.
   *
   * Within seconds the sandbox's host serves no token. The sandbox keeps its auth binding and user, so
   * replaceSandboxActAs can give it a token again. A copy a process made stays valid until the token's own
   * end.
   *
   * Needs `compute:sandbox`.
   */
  dropSandboxActAs(sandbox: string, options?: RequestOptions): Promise<Sandbox> {
    return this.transport.request({ operation: "dropSandboxActAs", method: "DELETE", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/act_as`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "json", headers: undefined }, options) as Promise<Sandbox>;
  }

  /**
   * Start a command in the sandbox (it runs in the sandbox's guest, never on its host).
   *
   * Runs as the sandbox's default user unless `user` names another, in the user's home unless `cwd` names a
   * directory. A suspended sandbox is resumed first, admitted as a resume (`429` at the plan's caps). With
   * `wait: true`, the call returns once the command ends (its `timeout_seconds` bounds it), with up to 1 MiB
   * of each stream; that output is then read, so a retry of the start returns the exec without it. Wherever a
   * command's output is returned (here, `streamExecOutput` and `attachExec`, each to a key with
   * `compute:sandbox` only), each secret value the sandbox was given (but one of fewer than 4 bytes, not
   * counting its trailing line ends) shows as `[redacted]`, wherever records cut it; a value whose start was
   * returned before its end was written shows only its end as `[redacted]` (a start that waits holds its
   * output until the command ends), and one that ends more than half of the read that returned its start past
   * the start of the record it begins in (by records or by bytes: a read holds at most 2,048 records or 512
   * KiB, and one cut short by bytes more than 448 KiB), or cut by missed output (a `gap`, output the sandbox
   * no longer holds before where a stream resumes, or the timeout of a start that waits), may show in part.
   * While one of the sandbox's secrets cannot be read, its commands' output is not returned: a start that
   * waits answers `503`, before anything runs, as an output stream and an attach do; so it does, to retry,
   * while what the environment's open output holds to redact it is at its bound. A start that waits takes a
   * `timeout_seconds` of at most 3600, and counts while it waits against the output streams and attaches an
   * environment may have open (`429` past them). Otherwise it returns the exec; read it with
   * `streamExecOutput` (SSE) or `attachExec` (WebSocket). A retry with the same `Idempotency-Key` returns the
   * exec the first request started, or the problem it got.
   *
   * Needs `compute:sandbox`.
   */
  startExec(sandbox: string, body: ExecCreate, options?: RequestOptions): Promise<ExecSession> {
    return this.transport.request({ operation: "startExec", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<ExecSession>;
  }

  /**
   * Get exec. A suspended sandbox's exec is answered as it was when the sandbox slept.
   *
   * Needs `compute:read`.
   */
  getExec(sandbox: string, exec: ExecId, options?: RequestOptions): Promise<ExecSession> {
    return this.transport.request({ operation: "getExec", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec/${encodeURIComponent(String(exec))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ExecSession>;
  }

  /**
   * Output-only SSE stream; resumable with Last-Event-ID.
   *
   * Events: `stdout`, `stderr` or `tty` with the record's sequence number as its ID and its bytes
   * base64-encoded, each secret value the sandbox was given shown as `[redacted]`, as `startExec` says; `gap`
   * (`{"after_seq":n,"next_seq":m}`) when records were missed; and a last `exit` with the ExecSession. A
   * stream cut short (the sandbox suspended or destroyed under it, or its guest not reached) ends with an
   * `error` event, `{"code":…,"message":…}`. A stream lasts while its key does: once the key is revoked
   * or expires it ends with an `error` event, `unauthenticated`. Each record is read once: resume after the
   * last ID seen. A suspended sandbox is resumed first. Output streams and attaches open at once in an
   * environment are bounded (`429`).
   *
   * Needs `compute:sandbox`.
   */
  streamExecOutput(sandbox: string, exec: ExecId, options?: RequestOptions & { lastEventId?: string }): Promise<Response> {
    return this.transport.request({ operation: "streamExecOutput", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec/${encodeURIComponent(String(exec))}/output`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "raw", headers: { "Last-Event-ID": options?.lastEventId } }, options) as Promise<Response>;
  }

  /**
   * Write to an exec's standard input (or its terminal), and optionally close it.
   *
   * Applied once and in order, whoever writes: one write at a time, so a write may wait (up to 30 s) for
   * another, and then answers `503` to send it again. `accepted` is how much of `data` the command took (less
   * when it stopped reading its input for a while); write the rest again. A retry answers what its first
   * attempt came to.
   *
   * Needs `compute:sandbox`.
   */
  writeExecInput(sandbox: string, exec: ExecId, body: ExecInput, options?: RequestOptions): Promise<ExecInputResult> {
    return this.transport.request({ operation: "writeExecInput", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec/${encodeURIComponent(String(exec))}/input`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<ExecInputResult>;
  }

  /**
   * Send a signal to an exec's process group.
   *
   * Sent once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it while it
   * is on its way.
   *
   * Needs `compute:sandbox`.
   */
  signalExec(sandbox: string, exec: ExecId, body: ExecSignal, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "signalExec", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec/${encodeURIComponent(String(exec))}/signal`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Resize an exec's terminal.
   *
   * Applied once per `Idempotency-Key`; a retry answers what the first attempt came to, waiting for it while
   * it is on its way.
   *
   * Needs `compute:sandbox`.
   */
  resizeExec(sandbox: string, exec: ExecId, body: TerminalSize, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "resizeExec", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/exec/${encodeURIComponent(String(exec))}/resize`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Read a file.
   *
   * The file's bytes, with its length when the guest knows it (a file that says it is empty yet has bytes, as
   * `/proc` files do, is streamed to its end). A file over the plan's `max_file_transfer_mb` is refused (`429
   * quota_exceeded`) before a byte is sent. The bytes are what one open of the file reads: once they are on
   * their way, a file replaced meanwhile (an editor's save, a move, an upload), a read that fails, or a file
   * that shrinks cuts the response off, so a client sees a broken transfer rather than a short file or a mix
   * of two; retry it. A file appended to meanwhile downloads whole, up to its size when the download began. A
   * suspended sandbox is resumed first. Downloads, uploads, listings and deletes open at once in an
   * environment are bounded (`429`), and on the service (`503`). A refusal by the sandbox answers `422
   * invalid_params` naming `path` with the sandbox's reason: `not_found`, `permission_denied`,
   * `not_a_directory` or `is_a_directory`.
   *
   * Needs `compute:sandbox`.
   */
  readFile(sandbox: string, query: { path: string; user?: string }, options?: RequestOptions): Promise<Response> {
    return this.transport.request({ operation: "readFile", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/files`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "raw", headers: undefined }, options) as Promise<Response>;
  }

  /**
   * Write a file.
   *
   * The body is written under a temporary name beside the file, then renamed over it, so a reader never sees
   * half a file. Missing directories are made. A replaced file keeps its permission bits exactly: read, write
   * and execute for its owner, group and others, not setuid, setgid or sticky (the new file belongs to the
   * user who wrote it). A symlink at the path is replaced, as `mv` would, not followed. A directory, anything
   * other than a regular file, or a path too long for a temporary name beside it, is refused. A body over the
   * plan's `max_file_transfer_mb` is refused (`413`), before any of it is read when its length is given; one
   * that stops arriving for 30 s is given up. With a `Content-Digest` (`sha-256`), a body that does not match
   * it changes nothing (`422`). The temporary file is written as the file the upload made and no other: if
   * something in the sandbox moves or replaces it while it is written, the upload is refused (`409`). A
   * sandbox whose guest software predates these guards refuses uploads (`409`). Applied once per
   * `Idempotency-Key`: a retry is answered as its first attempt came to, or, when that attempt changed
   * nothing, uploads anew. A client that sends its body without waiting for `100 Continue` has it read before
   * a retry is answered from the record.
   *
   * Needs `compute:sandbox`.
   */
  writeFile(sandbox: string, query: { path: string; user?: string }, body: BinaryBody, options?: RequestOptions & { contentDigest?: string }): Promise<void> {
    return this.transport.request({ operation: "writeFile", method: "PUT", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/files`, query: query, body: body, bodyKind: "binary", mutation: true, result: "empty", headers: { "Content-Digest": options?.contentDigest } }, options) as Promise<void>;
  }

  /**
   * Delete a file or directory.
   *
   * A symlink is removed itself, not what it names; a directory only with `recursive`, and never `/`. A
   * recursive delete runs in the sandbox to its end; one not finished within two minutes answers `503`, and
   * until it ends, another recursive delete of the tree, however named (its retry included), answers `503`
   * with `Retry-After`. Applied once per `Idempotency-Key`.
   *
   * Needs `compute:sandbox`.
   */
  deleteFile(sandbox: string, query: { path: string; user?: string; recursive?: boolean }, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "deleteFile", method: "DELETE", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/files`, query: query, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * List a directory.
   *
   * Every entry of the directory (following the path if it is a symlink), sorted by name. Names that are not
   * UTF-8 are counted in `unlisted`, not listed; a directory of more than 100,000 names is listed in part
   * (`partial`). A page that fails once the listing is on its way cuts the response off.
   *
   * Needs `compute:sandbox`.
   */
  listFiles(sandbox: string, query: { path: string; user?: string }, options?: RequestOptions): Promise<ListFilesResponse> {
    return this.transport.request({ operation: "listFiles", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/ls`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListFilesResponse>;
  }

  /**
   * Describe a file (a symlink itself, with its target).
   *
   * Needs `compute:sandbox`.
   */
  statFile(sandbox: string, query: { path: string; user?: string }, options?: RequestOptions): Promise<FileEntry> {
    return this.transport.request({ operation: "statFile", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/stat`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<FileEntry>;
  }

  /**
   * Make a directory.
   *
   * With its missing parents unless `parents` is false. Applied once per `Idempotency-Key`.
   *
   * Needs `compute:sandbox`.
   */
  makeDirectory(sandbox: string, body: MakeDirectoryRequest, options?: RequestOptions): Promise<MakeDirectoryResult> {
    return this.transport.request({ operation: "makeDirectory", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/mkdir`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<MakeDirectoryResult>;
  }

  /**
   * Rename or move a file or directory.
   *
   * The destination is replaced unless `overwrite` is false (then `409 name_conflict` if it exists). A path
   * not found is named in `invalid_params` (`to` when the source is there, else `from`). Applied once per
   * `Idempotency-Key`.
   *
   * Needs `compute:sandbox`.
   */
  renameFile(sandbox: string, body: RenameFileRequest, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "renameFile", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/rename`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * List a sandbox's exposed ports.
   *
   * Needs `compute:read`.
   */
  listPorts(sandbox: string, options?: RequestOptions): Promise<ListPortsResponse> {
    return this.transport.request({ operation: "listPorts", method: "GET", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/ports`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListPortsResponse>;
  }

  /**
   * Expose a guest port at https://{port}-{sandbox}.sbx.impulse.run, token-gated unless public.
   *
   * Exposes one of the sandbox's guest ports through the region's gateways, or changes whether an exposed one
   * is public. A private port answers only requests that carry its access token in the Impulse-Preview-Token
   * header (APIs, your backend); the token never goes in a URL, and the preview domain never sets a cookie. A
   * browser or an iframe needs a public port: its URL is unguessable, anyone who has it may open it, and it
   * dies with the sandbox. Making a port public drops its token; making it private again mints a new one; an
   * exposed port asked for as it is stays as it is. A token lives as long as its port stays exposed (so at
   * most as long as the sandbox), unless token_ttl gives it an expiry: at most the sandbox's remaining life,
   * named only when this request mints the token. A request let in stays held to what let it in: once the
   * port is made private, its token is replaced or its token expires, a request already on its way (a
   * WebSocket, a stream) is cut. The access token is in this answer only, when this request minted it: a
   * retry with the same Idempotency-Key answers 409 secret_already_issued, and rotating the token mints a new
   * one in its place. A cookie a sandbox's answer sets is its own preview hostname's alone (any Domain
   * attribute is dropped), and a Clear-Site-Data header is dropped. A sandbox exposes at most 8 ports. A
   * suspended sandbox wakes for a request that may reach it.
   *
   * Needs `compute:sandbox`.
   */
  exposePort(sandbox: string, body: ExposePortRequest, options?: RequestOptions): Promise<ExposedPort> {
    return this.transport.request({ operation: "exposePort", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/ports`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<ExposedPort>;
  }

  /**
   * Unexpose a port.
   *
   * Its URL stops taking requests at once, and a connection already open through it (a WebSocket, a request
   * in flight) is cut moments later.
   *
   * Needs `compute:sandbox`.
   */
  unexposePort(sandbox: string, port: number, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "unexposePort", method: "DELETE", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/ports/${encodeURIComponent(String(port))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Give a private port a new access token in place of its old one.
   *
   * The port stays exposed and private throughout: no request without a token gets through. Each gateway
   * switches tokens as it gets the change, normally well under a second after this answer: from then on it
   * takes the new token, refuses the old one, and cuts a request let in with the old one that is still on its
   * way (a WebSocket, a stream). Until then a gateway still takes the old token and answers the new one 401,
   * so a client that uses the new token at once should retry a 401 for a moment before rotating again. The
   * new token is in this answer only: a retry with the same Idempotency-Key answers 409
   * secret_already_issued, and another rotation mints another. token_ttl gives the new token an expiry, at
   * most the sandbox's remaining life; without it the token lives as long as the port stays exposed. A public
   * port has no token to rotate (409), and a suspended environment's tokens are not rotated (unexposing the
   * port revokes its token there).
   *
   * Needs `compute:sandbox`.
   */
  rotatePortToken(sandbox: string, port: number, body?: RotatePortTokenRequest, options?: RequestOptions): Promise<ExposedPort> {
    return this.transport.request({ operation: "rotatePortToken", method: "POST", path: `/sandboxes/${encodeURIComponent(String(sandbox))}/ports/${encodeURIComponent(String(port))}/actions/rotate-token`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<ExposedPort>;
  }

  /**
   * List templates.
   *
   * Needs `compute:read`.
   */
  listTemplates(options?: RequestOptions): Promise<ListTemplatesResponse> {
    return this.transport.request({ operation: "listTemplates", method: "GET", path: `/templates`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListTemplatesResponse>;
  }

  /**
   * Build a custom sandbox template from a Dockerfile source upload or an image.
   *
   * Builds the environment's template `name` with the builder, as a deployment is built: its build minutes,
   * its builds at once and its limits are the environment's. A name the environment has rebuilds that
   * template: the image it has, with its user and description, keeps serving creates until the new one is
   * built (when the rebuild's take its place), and stays if the build fails; one build at a time (`409`). A
   * built-in template's name is refused, unless the environment has its own template of the name, made before
   * the built-in was: that one is rebuilt. The operation (kind `template.build`) ends with the build.
   *
   * Needs `compute:manage`.
   */
  createTemplate(body: CreateTemplateRequest, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "createTemplate", method: "POST", path: `/templates`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Get a template, built-in or custom.
   *
   * Needs `compute:read`.
   */
  getTemplate(template: string, options?: RequestOptions): Promise<Template> {
    return this.transport.request({ operation: "getTemplate", method: "GET", path: `/templates/${encodeURIComponent(String(template))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Template>;
  }

  /**
   * Delete a custom template.
   *
   * New sandboxes can no longer be made from it; sandboxes made from it keep running from the image they were
   * made from. A build of it on its way fails. `204`, and again for one already gone; a built-in template is
   * `409`.
   *
   * Needs `compute:manage`.
   */
  deleteTemplate(template: string, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "deleteTemplate", method: "DELETE", path: `/templates/${encodeURIComponent(String(template))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Env vars and secrets (secret values are never returned).
   *
   * Needs `compute:read`.
   */
  listEnvVars(query?: { scope?: string }, options?: RequestOptions): Promise<ListEnvVarsResponse> {
    return this.transport.request({ operation: "listEnvVars", method: "GET", path: `/env`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListEnvVarsResponse>;
  }

  /**
   * Set an env var or secret. Running workloads pick it up on next deploy or restart (or immediately with
   * `apply`).
   *
   * Needs `compute:manage`.
   */
  setEnvVar(name: string, query: { scope?: string }, body: SetEnvVarRequest, options?: RequestOptions): Promise<EnvVar> {
    return this.transport.request({ operation: "setEnvVar", method: "PUT", path: `/env/${encodeURIComponent(String(name))}`, query: query, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<EnvVar>;
  }

  /**
   * Unset env var.
   *
   * Needs `compute:manage`.
   */
  unsetEnvVar(name: string, query?: { scope?: string }, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "unsetEnvVar", method: "DELETE", path: `/env/${encodeURIComponent(String(name))}`, query: query, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Project services pushed in by the control plane (names, variable names and which are plain; values never
   * returned).
   *
   * Needs `compute:read`.
   */
  listBindings(options?: RequestOptions): Promise<ListBindingsResponse> {
    return this.transport.request({ operation: "listBindings", method: "GET", path: `/bindings`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListBindingsResponse>;
  }

  /**
   * List firewall policies.
   *
   * Needs `compute:read`.
   */
  listFirewallPolicies(options?: RequestOptions): Promise<ListFirewallPoliciesResponse> {
    return this.transport.request({ operation: "listFirewallPolicies", method: "GET", path: `/firewall-policies`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListFirewallPoliciesResponse>;
  }

  /**
   * Create firewall policy.
   *
   * Needs `compute:manage`.
   */
  createFirewallPolicy(body: FirewallPolicyWrite, options?: RequestOptions): Promise<FirewallPolicy> {
    return this.transport.request({ operation: "createFirewallPolicy", method: "POST", path: `/firewall-policies`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: undefined }, options) as Promise<FirewallPolicy>;
  }

  /**
   * Replace firewall policy.
   *
   * Needs `compute:manage`.
   */
  replaceFirewallPolicy(policy: string, body: FirewallPolicyWrite, options?: RequestOptions & { ifMatch?: string }): Promise<FirewallPolicy> {
    return this.transport.request({ operation: "replaceFirewallPolicy", method: "PUT", path: `/firewall-policies/${encodeURIComponent(String(policy))}`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: { "If-Match": options?.ifMatch } }, options) as Promise<FirewallPolicy>;
  }

  /**
   * Delete firewall policy.
   *
   * Needs `compute:manage`.
   */
  deleteFirewallPolicy(policy: string, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "deleteFirewallPolicy", method: "DELETE", path: `/firewall-policies/${encodeURIComponent(String(policy))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Get operation.
   *
   * Needs `compute:read`.
   */
  getOperation(operation: OperationId, options?: RequestOptions): Promise<Operation> {
    return this.transport.request({ operation: "getOperation", method: "GET", path: `/operations/${encodeURIComponent(String(operation))}`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "operation", headers: undefined }, options) as Promise<Operation>;
  }

  /**
   * Workload logs (stdout/stderr). SSE when `follow=true`, otherwise a bounded page.
   *
   * Needs `compute:read`.
   */
  streamLogs(query: { workload: string; since?: string; q?: string; follow?: boolean; cursor?: string; limit?: number }, options?: RequestOptions & { lastEventId?: string }): Promise<Response> {
    return this.transport.request({ operation: "streamLogs", method: "GET", path: `/logs`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "raw", headers: { "Last-Event-ID": options?.lastEventId } }, options) as Promise<Response>;
  }

  /**
   * Get usage.
   *
   * Needs `compute:read`.
   */
  getUsage(options?: RequestOptions): Promise<Usage> {
    return this.transport.request({ operation: "getUsage", method: "GET", path: `/usage`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<Usage>;
  }

  /**
   * How this service is deployed from git (Impulse remote or connected GitHub repo), its deploy branch and
   * root.
   *
   * Needs `compute:read`.
   */
  getServiceSource(service: string, options?: RequestOptions): Promise<SourceConfig> {
    return this.transport.request({ operation: "getServiceSource", method: "GET", path: `/services/${encodeURIComponent(String(service))}/source`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<SourceConfig>;
  }

  /**
   * Choose the git source for this service (git_push remote or a connected GitHub repository).
   *
   * Needs `compute:manage`.
   */
  setServiceSource(service: string, body: SourceConfigWrite, options?: RequestOptions & { ifMatch?: string }): Promise<SourceConfig> {
    return this.transport.request({ operation: "setServiceSource", method: "PUT", path: `/services/${encodeURIComponent(String(service))}/source`, query: undefined, body: body, bodyKind: "json", mutation: true, result: "json", headers: { "If-Match": options?.ifMatch } }, options) as Promise<SourceConfig>;
  }

  /**
   * Get a one-time link that installs the Impulse GitHub App and binds the installation to this environment.
   *
   * Needs `compute:manage`.
   */
  createGithubInstallLink(options?: RequestOptions): Promise<CreateGithubInstallLinkResponse> {
    return this.transport.request({ operation: "createGithubInstallLink", method: "POST", path: `/github/install-link`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "json", headers: undefined }, options) as Promise<CreateGithubInstallLinkResponse>;
  }

  /**
   * GitHub App installations bound to this environment.
   *
   * Needs `compute:read`.
   */
  listGithubInstallations(options?: RequestOptions): Promise<ListGithubInstallationsResponse> {
    return this.transport.request({ operation: "listGithubInstallations", method: "GET", path: `/github/installations`, query: undefined, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListGithubInstallationsResponse>;
  }

  /**
   * Unbind a GitHub App installation from this environment. Services connected through it deploy no more
   * until a bound installation reads their repository again.
   *
   * `204`, and again for one not bound.
   *
   * Needs `compute:manage`.
   */
  unbindGithubInstallation(installation: string, options?: RequestOptions): Promise<void> {
    return this.transport.request({ operation: "unbindGithubInstallation", method: "DELETE", path: `/github/installations/${encodeURIComponent(String(installation))}`, query: undefined, body: undefined, bodyKind: "none", mutation: true, result: "empty", headers: undefined }, options) as Promise<void>;
  }

  /**
   * Repositories this environment's bindings grant (for the connect picker): those the installer who
   * confirmed each binding reaches through it.
   *
   * Needs `compute:read`.
   */
  listGithubRepositories(query?: { cursor?: string; limit?: number }, options?: RequestOptions): Promise<ListGithubRepositoriesResponse> {
    return this.transport.request({ operation: "listGithubRepositories", method: "GET", path: `/github/repositories`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListGithubRepositoriesResponse>;
  }

  /**
   * Every mutation in this environment, by key, actor, request ID and outcome (newest first).
   *
   * Needs `compute:read`.
   */
  listAuditEvents(query?: { since?: string; actor?: string; cursor?: string; limit?: number }, options?: RequestOptions): Promise<ListAuditEventsResponse> {
    return this.transport.request({ operation: "listAuditEvents", method: "GET", path: `/audit-events`, query: query, body: undefined, bodyKind: "none", mutation: false, result: "json", headers: undefined }, options) as Promise<ListAuditEventsResponse>;
  }
}
