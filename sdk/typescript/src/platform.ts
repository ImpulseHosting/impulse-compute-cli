import { Compute } from "./compute.js";
import { ImpulseComputeError, PlatformConnectionError, PlatformError } from "./errors.js";
import type { PlatformProblem } from "./errors.js";
import type {
  ApiKey,
  AuthBanUserRequest,
  AuthCreateUserRequest,
  AuthListSessionsRequest,
  AuthListUsersRequest,
  AuthUnbanUserRequest,
  CacheConfig,
  CacheMetrics,
  CacheRestoreSnapshotRequest,
  CacheSnapshot,
  CdcStream,
  CloseCloudShellSessionResult,
  CloudShellSession,
  CreateApiKeyRequest,
  CreateApiKeyResult,
  CreateCdcStreamRequest,
  CreateCloudShellSessionRequest,
  CreateDnsZoneRequest,
  CreateEnvironmentRequest,
  CreateObjectsStsRuleRequest,
  CreatePlatformServiceRequest,
  CreateProjectRequest,
  CreateSecretExportRequest,
  CustomerSecretMetadata,
  CustomerSecretValue,
  DecidePromotionRequest,
  DeleteDnsRecordResult,
  DeleteDnsZoneResult,
  DeleteEnvironmentResult,
  DnsDeleteOptions,
  DnsQueryOptions,
  DnsRecord,
  DnsZone,
  EnvironmentDetail,
  EnvironmentPromotion,
  GetPlatformServiceOptions,
  ImpulseOptions,
  ListApiKeysOptions,
  MailDomain,
  MailDomainRequest,
  MailSendBatchRequest,
  MailSendBatchResult,
  MailSendRequest,
  MailSendResult,
  MailUsage,
  MessagingCreateHttpsKeyRequest,
  MessagingCreateSubscriptionRequest,
  MessagingCreateTopicRequest,
  MessagingDeleteSubscriptionRequest,
  MessagingDeleteTopicRequest,
  MessagingDelivery,
  MessagingGetUsageRequest,
  MessagingHealth,
  MessagingHttpsKey,
  MessagingListDeadLettersRequest,
  MessagingListDeliveriesRequest,
  MessagingListHttpsKeysRequest,
  MessagingListSubscriptionsRequest,
  MessagingListTopicsRequest,
  MessagingPublishRequest,
  MessagingPublishResult,
  MessagingRedriveDeadLettersRequest,
  MessagingRedriveResult,
  MessagingRevokeHttpsKeyRequest,
  MessagingSubscription,
  MessagingTopic,
  MessagingUpdateTopicRequest,
  MessagingUsage,
  ObjectsBucket,
  ObjectsBucketRequest,
  ObjectsCreateBucketRequest,
  ObjectsListObjectsRequest,
  ObjectsPrepareDownloadRequest,
  ObjectsPrepareUploadRequest,
  ObjectsStsRule,
  PlatformClientOptions,
  PlatformRequestOptions,
  PlatformService,
  PostgresAddIpRequest,
  PostgresBackupRequest,
  PostgresBranch,
  PostgresCdcConfigurePublicationRequest,
  PostgresCdcConfigurePublicationResult,
  PostgresCdcDropSlotRequest,
  PostgresCdcDropSlotResult,
  PostgresCdcLogicalEnableRequest,
  PostgresCdcLogicalEnableResult,
  PostgresCdcStatus,
  PostgresCreateBranchRequest,
  PostgresDeleteBranchRequest,
  PostgresIpAllowlistEntry,
  PostgresRemoveIpRequest,
  Project,
  ProjectEnvironment,
  PromoteEnvironmentRequest,
  PromoteEnvironmentResult,
  RealtimeChannel,
  RealtimeCreateNamespaceRequest,
  RealtimeDeleteNamespaceRequest,
  RealtimeGetPresenceRequest,
  RealtimeListChannelsRequest,
  RealtimeMintTestTokenRequest,
  RealtimeNamespace,
  RealtimePublishRequest,
  RevokeApiKeyOptions,
  SearchCreateIndexRequest,
  SearchDeleteIndexRequest,
  SearchIndex,
  SearchQueryRequest,
  SecretExport,
  SecretSink,
  SecretsDeleteRequest,
  SecretsListRequest,
  SecretsNamespace,
  SecretsPutRequest,
  SecretsRevealRequest,
  ServiceActionResult,
  ServiceCredential,
  UpdateApiKeyRequest,
  UpdateEnvironmentRequest,
  UpdateProjectRequest,
  UpsertDnsRecordRequest,
  WaitReadyOptions,
} from "./platform_types.js";
import { anySignal, backoff, env, sleep, uuid } from "./util.js";
import { VERSION } from "./version.js";

/** The Impulse Platform API's public origin. */
export const DEFAULT_PLATFORM_BASE_URL = "https://api.impulse.host";

const retryStatuses = new Set([429, 502, 503, 504]);
const maxRetryAfterMs = 60_000;

const guaranteedIdempotentPostPatterns = [
  /^\/v1\/api-keys$/,
  /^\/v1\/projects\/[^/]+\/secret-exports$/,
  /^\/v1\/projects\/[^/]+\/services\/[^/]+\/mail\/send$/,
];

/** Reports whether a POST path enforces server-side Idempotency-Key deduplication. */
export function isGuaranteedIdempotentPostPath(path: string): boolean {
  return guaranteedIdempotentPostPatterns.some((re) => re.test(path));
}

interface PlatformRequestSpec {
  operation: string;
  method: string;
  path: string;
  query?: Record<string, string | number | boolean | undefined | null>;
  body?: unknown;
  mutation: boolean;
  expectEmpty?: boolean;
}

/** Validates that Platform API base URLs use HTTPS or a local loopback host so Bearer tokens are never sent in cleartext. */
export function checkPlatformBaseUrl(raw: string): string {
  let parsed: URL;
  try {
    parsed = new URL(raw);
  } catch {
    throw new ImpulseComputeError(`invalid Platform base URL: ${raw}`);
  }
  if (!parsed.host) {
    throw new ImpulseComputeError(`invalid Platform base URL: ${raw}`);
  }
  if (parsed.protocol === "https:") {
    return raw.replace(/\/+$/, "");
  }
  if (parsed.protocol === "http:") {
    const host = parsed.hostname.toLowerCase();
    if (isLoopbackHost(host)) {
      return raw.replace(/\/+$/, "");
    }
    throw new ImpulseComputeError(
      `Platform base URL ${raw} uses plain http: Bearer tokens may only be sent over https (or to loopback)`,
    );
  }
  throw new ImpulseComputeError(`Platform base URL ${raw} must use https (or http on loopback)`);
}

function isLoopbackHost(host: string): boolean {
  if (host === "localhost" || host === "::1" || host === "[::1]") {
    return true;
  }
  const m = /^127\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(host);
  if (!m) {
    return false;
  }
  return Number(m[1]) <= 255 && Number(m[2]) <= 255 && Number(m[3]) <= 255;
}

/** Sends Impulse Platform v1 API calls: Bearer auth, HTTPS/loopback check, X-Request-Id, Idempotency-Key, retries and typed errors. */
export class PlatformTransport {
  readonly baseUrl: string;
  readonly timeoutMs: number;
  readonly maxRetries: number;
  readonly #apiKey: string;
  readonly #fetch: typeof fetch;
  readonly #headers: Record<string, string>;

  constructor(options: PlatformClientOptions = {}) {
    const apiKey = options.apiKey ?? env("IMPULSE_PLATFORM_API_KEY");
    if (!apiKey) {
      throw new ImpulseComputeError("no Platform API key: pass apiKey, or set IMPULSE_PLATFORM_API_KEY");
    }
    const rawBase = options.baseUrl ?? env("IMPULSE_PLATFORM_API_URL") ?? DEFAULT_PLATFORM_BASE_URL;
    this.baseUrl = checkPlatformBaseUrl(rawBase);
    this.#apiKey = apiKey;
    this.timeoutMs = options.timeoutMs ?? 60_000;
    this.maxRetries = Math.max(0, options.maxRetries ?? 2);
    this.#fetch = options.fetch ?? globalThis.fetch.bind(globalThis);
    this.#headers = { ...options.headers };
  }

  /** Builds a full request URL with non-null query parameters encoded. */
  url(path: string, query?: Record<string, string | number | boolean | undefined | null>): string {
    let url = this.baseUrl + path;
    if (query) {
      const qs = new URLSearchParams();
      for (const [k, v] of Object.entries(query)) {
        if (v !== undefined && v !== null) {
          qs.append(k, String(v));
        }
      }
      const encoded = qs.toString();
      if (encoded) {
        url += `?${encoded}`;
      }
    }
    return url;
  }

  /** Executes a Platform API request with automatic retries and typed error decoding. */
  async request<T>(spec: PlatformRequestSpec, options: PlatformRequestOptions = {}): Promise<T> {
    const url = this.url(spec.path, spec.query);
    const requestId = uuid();
    const headers = new Headers(this.#headers);
    headers.set("Authorization", `Bearer ${this.#apiKey}`);
    headers.set("X-Request-Id", requestId);
    headers.set("User-Agent", `impulse-platform-typescript/${VERSION}`);
    headers.set("Accept", "application/json");
    const method = spec.method.toUpperCase();
    const callerIdemKey = options.idempotencyKey?.trim() || undefined;
    const isPost = method === "POST";
    const autoIdempotentPost = isPost && isGuaranteedIdempotentPostPath(spec.path);
    let canRetry = true;
    if (isPost) {
      if (callerIdemKey) {
        headers.set("Idempotency-Key", callerIdemKey);
      } else if (autoIdempotentPost) {
        headers.set("Idempotency-Key", uuid());
      } else {
        canRetry = false;
      }
    } else if (callerIdemKey) {
      headers.set("Idempotency-Key", callerIdemKey);
    }
    let body: string | undefined;
    if (spec.body !== undefined) {
      body = JSON.stringify(spec.body);
      headers.set("Content-Type", "application/json");
    }
    for (const [k, v] of Object.entries(options.headers ?? {})) {
      headers.set(k, v);
    }

    const maxRetries = canRetry ? Math.max(0, options.maxRetries ?? this.maxRetries) : 0;
    const timeoutMs = options.timeoutMs ?? this.timeoutMs;
    const init: RequestInit = {
      method: spec.method,
      headers,
      body,
      redirect: "manual",
    };

    for (let attempt = 1; ; attempt++) {
      const t = deadline(timeoutMs, options.signal);
      let res: Response;
      try {
        res = await this.#fetch(url, { ...init, signal: t.signal });
      } catch (err) {
        t.clear();
        if (options.signal?.aborted) {
          throw options.signal.reason;
        }
        const failure = new PlatformConnectionError(
          t.timedOut() ? `${spec.operation}: no answer within ${timeoutMs} ms` : `${spec.operation}: ${errorMessage(err)}`,
          { cause: err, requestId, attempts: attempt, timedOut: t.timedOut() },
        );
        if (attempt > maxRetries) {
          throw failure;
        }
        await sleep(backoff(attempt), options.signal);
        continue;
      }

      if (res.ok) {
        let text: string;
        try {
          text = await res.text();
        } catch (err) {
          t.clear();
          if (options.signal?.aborted) {
            throw options.signal.reason;
          }
          const failure = new PlatformConnectionError(
            t.timedOut()
              ? `${spec.operation}: the answer did not arrive within ${timeoutMs} ms`
              : `${spec.operation}: the answer was cut: ${errorMessage(err)}`,
            { cause: err, requestId, attempts: attempt, timedOut: t.timedOut() },
          );
          if (attempt > maxRetries) {
            throw failure;
          }
          await sleep(backoff(attempt), options.signal);
          continue;
        }
        t.clear();
        if (spec.expectEmpty || res.status === 204 || text.trim() === "") {
          return undefined as T;
        }
        try {
          return JSON.parse(text) as T;
        } catch {
          throw unexpectedPlatformError(res, requestId, attempt, text);
        }
      }

      let error: PlatformError;
      try {
        error = await decodePlatformError(res, requestId, attempt);
      } finally {
        t.clear();
      }
      const wait = retryWait(res, error, attempt);
      if (attempt > maxRetries || wait === undefined) {
        throw error;
      }
      await sleep(wait, options.signal);
    }
  }
}

// --- Projects ---------------------------------------------------------------

export class ProjectsClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async list(options?: PlatformRequestOptions): Promise<Project[]> {
    const res = await this.#transport.request<{ projects?: Project[] | null }>(
      { operation: "projects.list", method: "GET", path: "/v1/projects", mutation: false },
      options,
    );
    return res.projects ?? [];
  }

  get(id: string, options?: PlatformRequestOptions): Promise<Project> {
    return this.#transport.request<Project>(
      { operation: "projects.get", method: "GET", path: `/v1/projects/${enc(id)}`, mutation: false },
      options,
    );
  }

  create(req: CreateProjectRequest, options?: PlatformRequestOptions): Promise<Project> {
    return this.#transport.request<Project>(
      { operation: "projects.create", method: "POST", path: "/v1/projects", body: req, mutation: true },
      options,
    );
  }

  update(id: string, req: UpdateProjectRequest, options?: PlatformRequestOptions): Promise<Project> {
    return this.#transport.request<Project>(
      { operation: "projects.update", method: "PATCH", path: `/v1/projects/${enc(id)}`, body: req, mutation: true },
      options,
    );
  }
}

// --- Environments & Promotions (Track 3E) -----------------------------------

export class EnvironmentsClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async list(projectId: string, options?: PlatformRequestOptions): Promise<ProjectEnvironment[]> {
    const res = await this.#transport.request<{ environments?: ProjectEnvironment[] | null }>(
      { operation: "environments.list", method: "GET", path: `/v1/projects/${enc(projectId)}/environments`, mutation: false },
      options,
    );
    return res.environments ?? [];
  }

  get(projectId: string, envRef: string, options?: PlatformRequestOptions): Promise<EnvironmentDetail> {
    return this.#transport.request<EnvironmentDetail>(
      {
        operation: "environments.get",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(envRef)}`,
        mutation: false,
      },
      options,
    );
  }

  async create(projectId: string, req: CreateEnvironmentRequest, options?: PlatformRequestOptions): Promise<ProjectEnvironment> {
    const res = await this.#transport.request<{ environment: ProjectEnvironment }>(
      {
        operation: "environments.create",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/environments`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.environment;
  }

  async update(
    projectId: string,
    envRef: string,
    req: UpdateEnvironmentRequest,
    options?: PlatformRequestOptions,
  ): Promise<ProjectEnvironment> {
    const res = await this.#transport.request<{ environment: ProjectEnvironment }>(
      {
        operation: "environments.update",
        method: "PATCH",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(envRef)}`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.environment;
  }

  delete(projectId: string, envRef: string, options?: PlatformRequestOptions): Promise<DeleteEnvironmentResult> {
    return this.#transport.request<DeleteEnvironmentResult>(
      {
        operation: "environments.delete",
        method: "DELETE",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(envRef)}`,
        mutation: true,
      },
      options,
    );
  }

  promote(
    projectId: string,
    targetEnv: string,
    req: PromoteEnvironmentRequest,
    options?: PlatformRequestOptions,
  ): Promise<PromoteEnvironmentResult> {
    return this.#transport.request<PromoteEnvironmentResult>(
      {
        operation: "environments.promote",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(targetEnv)}/promote`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  async listPromotions(projectId: string, envRef: string, options?: PlatformRequestOptions): Promise<EnvironmentPromotion[]> {
    const res = await this.#transport.request<{ promotions?: EnvironmentPromotion[] | null }>(
      {
        operation: "environments.listPromotions",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(envRef)}/promotions`,
        mutation: false,
      },
      options,
    );
    return res.promotions ?? [];
  }

  async approvePromotion(
    projectId: string,
    targetEnv: string,
    promotionId: string,
    req: DecidePromotionRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<EnvironmentPromotion> {
    const res = await this.#transport.request<{ promotion: EnvironmentPromotion }>(
      {
        operation: "environments.approvePromotion",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(targetEnv)}/promotions/${enc(promotionId)}/approve`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.promotion;
  }

  async rejectPromotion(
    projectId: string,
    targetEnv: string,
    promotionId: string,
    req: DecidePromotionRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<EnvironmentPromotion> {
    const res = await this.#transport.request<{ promotion: EnvironmentPromotion }>(
      {
        operation: "environments.rejectPromotion",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/environments/${enc(targetEnv)}/promotions/${enc(promotionId)}/reject`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.promotion;
  }
}

// --- Platform Services ------------------------------------------------------

export class PlatformServicesClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async list(projectId: string, options?: PlatformRequestOptions): Promise<PlatformService[]> {
    const res = await this.#transport.request<{ services?: PlatformService[] | null }>(
      { operation: "services.list", method: "GET", path: `/v1/projects/${enc(projectId)}/services`, mutation: false },
      options,
    );
    return res.services ?? [];
  }

  get(projectId: string, serviceId: string, options: GetPlatformServiceOptions = {}): Promise<PlatformService> {
    const { live, ...reqOpts } = options;
    return this.#transport.request<PlatformService>(
      {
        operation: "services.get",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}`,
        query: live ? { live: "1" } : undefined,
        mutation: false,
      },
      reqOpts,
    );
  }

  create(projectId: string, req: CreatePlatformServiceRequest, options?: PlatformRequestOptions): Promise<PlatformService> {
    return this.#transport.request<PlatformService>(
      {
        operation: "services.create",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  delete(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<PlatformService> {
    return this.#transport.request<PlatformService>(
      {
        operation: "services.delete",
        method: "DELETE",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}`,
        mutation: true,
      },
      options,
    );
  }

  rotate(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<PlatformService> {
    return this.#transport.request<PlatformService>(
      {
        operation: "services.rotate",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/rotate`,
        mutation: true,
      },
      options,
    );
  }

  suspend(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<PlatformService> {
    return this.#transport.request<PlatformService>(
      {
        operation: "services.suspend",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/suspend`,
        mutation: true,
      },
      options,
    );
  }

  unsuspend(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<PlatformService> {
    return this.#transport.request<PlatformService>(
      {
        operation: "services.unsuspend",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/unsuspend`,
        mutation: true,
      },
      options,
    );
  }

  credential(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceCredential> {
    return this.#transport.request<ServiceCredential>(
      {
        operation: "services.credential",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/credential`,
        mutation: false,
      },
      options,
    );
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#transport.request<ServiceActionResult<T>>(
      {
        operation: `services.action:${action}`,
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/actions/${enc(action)}`,
        body: body ?? {},
        mutation: true,
      },
      options,
    );
  }

  /** Polls `services.get` until the service reaches `ready`, or throws if it enters `error`/`deleted` or times out. */
  async waitReady(projectId: string, serviceId: string, options: WaitReadyOptions = {}): Promise<PlatformService> {
    const timeoutMs = options.timeoutMs ?? 300_000;
    let interval = options.pollIntervalMs ?? 500;
    const began = Date.now();
    for (;;) {
      const svc = await this.get(projectId, serviceId, { signal: options.signal });
      if (svc.status === "ready") {
        return svc;
      }
      if (svc.status === "error" || svc.status === "deleted") {
        throw new PlatformError({
          status: 409,
          code: `service_${svc.status}`,
          title: `service ${svc.id} entered terminal state ${svc.status}`,
          detail: svc.error || `service ${svc.id} (${svc.type}) entered terminal state ${svc.status}`,
        });
      }
      const left = timeoutMs - (Date.now() - began);
      if (left <= 0) {
        throw new PlatformError({
          status: 504,
          code: "service_wait_timeout",
          title: `service ${svc.id} was still ${svc.status} after ${Math.round(timeoutMs / 1000)} s`,
          retryable: true,
        });
      }
      await sleep(Math.min(interval, left), options.signal);
      interval = Math.min(interval * 1.5, 5_000);
    }
  }
}

// --- 8-Service Helpers ------------------------------------------------------

export class PostgresClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  listBackups(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "list_backups", {}, options);
  }

  backupNow(
    projectId: string,
    serviceId: string,
    req: PostgresBackupRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "backup_now", { ...req }, options);
  }

  listBranches(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ branches?: PostgresBranch[]; count?: number }>> {
    return this.#services.action(projectId, serviceId, "list_branches", {}, options);
  }

  createBranch(
    projectId: string,
    serviceId: string,
    req: PostgresCreateBranchRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<PostgresBranch>> {
    return this.#services.action(projectId, serviceId, "create_branch", { ...req }, options);
  }

  deleteBranch(
    projectId: string,
    serviceId: string,
    branch: string | PostgresDeleteBranchRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof branch === "string" ? { name: branch } : { ...branch };
    return this.#services.action(projectId, serviceId, "delete_branch", body, options);
  }

  listAllowlist(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ entries?: PostgresIpAllowlistEntry[]; count?: number }>> {
    return this.#services.action(projectId, serviceId, "list_ip_allowlist", {}, options);
  }

  addIp(
    projectId: string,
    serviceId: string,
    req: PostgresAddIpRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "add_ip", { ...req }, options);
  }

  removeIp(
    projectId: string,
    serviceId: string,
    ip: string | PostgresRemoveIpRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof ip === "string" ? { ip_address: ip } : { ...ip };
    return this.#services.action(projectId, serviceId, "remove_ip", body, options);
  }

  cdcStatus(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<PostgresCdcStatus>> {
    return this.#services.action<PostgresCdcStatus>(projectId, serviceId, "cdc_status", {}, options);
  }

  cdcLogicalEnable(
    projectId: string,
    serviceId: string,
    req: PostgresCdcLogicalEnableRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<PostgresCdcLogicalEnableResult>> {
    return this.#services.action<PostgresCdcLogicalEnableResult>(projectId, serviceId, "cdc_logical_enable", { ...req }, options);
  }

  cdcConfigurePublication(
    projectId: string,
    serviceId: string,
    req: PostgresCdcConfigurePublicationRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<PostgresCdcConfigurePublicationResult>> {
    return this.#services.action<PostgresCdcConfigurePublicationResult>(
      projectId,
      serviceId,
      "cdc_configure_publication",
      { ...req },
      options,
    );
  }

  cdcDropSlot(
    projectId: string,
    serviceId: string,
    slot: string | PostgresCdcDropSlotRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<PostgresCdcDropSlotResult>> {
    const body = typeof slot === "string" ? { slot_name: slot } : { ...slot };
    return this.#services.action<PostgresCdcDropSlotResult>(projectId, serviceId, "cdc_drop_slot", body, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class ObjectsClient {
  readonly #transport: PlatformTransport;
  readonly #services: PlatformServicesClient;

  constructor(transport: PlatformTransport, services: PlatformServicesClient) {
    this.#transport = transport;
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  listBuckets(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ buckets?: ObjectsBucket[]; count?: number }>> {
    return this.#services.action(projectId, serviceId, "list_buckets", {}, options);
  }

  createBucket(
    projectId: string,
    serviceId: string,
    name: string | ObjectsCreateBucketRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof name === "string" ? { name } : { ...name };
    return this.#services.action(projectId, serviceId, "create_bucket", body, options);
  }

  deleteBucket(
    projectId: string,
    serviceId: string,
    bucket: string | ObjectsBucketRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof bucket === "string" ? { bucket } : { ...bucket };
    return this.#services.action(projectId, serviceId, "delete_bucket", body, options);
  }

  listObjects(
    projectId: string,
    serviceId: string,
    req: ObjectsListObjectsRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "list_objects", { ...req }, options);
  }

  prepareUpload(
    projectId: string,
    serviceId: string,
    req: ObjectsPrepareUploadRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "prepare_object_upload", { ...req }, options);
  }

  prepareDownload(
    projectId: string,
    serviceId: string,
    req: ObjectsPrepareDownloadRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "prepare_object_download", { ...req }, options);
  }

  async listStsRules(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ObjectsStsRule[]> {
    const res = await this.#transport.request<{ rules?: ObjectsStsRule[] | null }>(
      {
        operation: "objects.listStsRules",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/sts-rules`,
        mutation: false,
      },
      options,
    );
    return res.rules ?? [];
  }

  async createStsRule(
    projectId: string,
    serviceId: string,
    req: CreateObjectsStsRuleRequest,
    options?: PlatformRequestOptions,
  ): Promise<ObjectsStsRule> {
    const res = await this.#transport.request<{ rule: ObjectsStsRule }>(
      {
        operation: "objects.createStsRule",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/sts-rules`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.rule;
  }

  deleteStsRule(projectId: string, serviceId: string, ruleId: string, options?: PlatformRequestOptions): Promise<void> {
    return this.#transport.request<void>(
      {
        operation: "objects.deleteStsRule",
        method: "DELETE",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/sts-rules/${enc(ruleId)}`,
        mutation: true,
        expectEmpty: true,
      },
      options,
    );
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class AuthClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  getUsage(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "get_usage", {}, options);
  }

  listUsers(
    projectId: string,
    serviceId: string,
    req: AuthListUsersRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "list_users", { ...req }, options);
  }

  createUser(
    projectId: string,
    serviceId: string,
    req: AuthCreateUserRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "create_user", { ...req }, options);
  }

  banUser(
    projectId: string,
    serviceId: string,
    user: string | AuthBanUserRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof user === "string" ? { user_id: user } : { user_id: user.user_id };
    return this.#services.action(projectId, serviceId, "ban_user", body, options);
  }

  unbanUser(
    projectId: string,
    serviceId: string,
    userId: string | AuthUnbanUserRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof userId === "string" ? { user_id: userId } : { ...userId };
    return this.#services.action(projectId, serviceId, "unban_user", body, options);
  }

  listSessions(
    projectId: string,
    serviceId: string,
    req: AuthListSessionsRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "list_sessions", { ...req }, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class CacheClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  getConfig(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult<CacheConfig>> {
    return this.#services.action<CacheConfig>(projectId, serviceId, "get_config", {}, options);
  }

  getMetrics(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult<CacheMetrics>> {
    return this.#services.action<CacheMetrics>(projectId, serviceId, "get_metrics", {}, options);
  }

  flush(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult<{ flushed: boolean }>> {
    return this.#services.action<{ flushed: boolean }>(projectId, serviceId, "flush_cache", { confirm: true }, options);
  }

  listSnapshots(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ snapshots: CacheSnapshot[]; count: number }>> {
    return this.#services.action(projectId, serviceId, "list_snapshots", {}, options);
  }

  createSnapshot(
    projectId: string,
    serviceId: string,
    body: Record<string, unknown> = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<CacheSnapshot>> {
    return this.#services.action<CacheSnapshot>(projectId, serviceId, "create_snapshot", body, options);
  }

  restoreSnapshot(
    projectId: string,
    serviceId: string,
    snapshot: string | CacheRestoreSnapshotRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<CacheSnapshot>> {
    const body =
      typeof snapshot === "string"
        ? { snapshot_id: snapshot, confirm: true }
        : { snapshot_id: snapshot.snapshot_id, confirm: snapshot.confirm ?? true };
    return this.#services.action<CacheSnapshot>(projectId, serviceId, "restore_snapshot", body, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class SearchClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  listIndexes(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ indexes?: SearchIndex[]; count?: number }>> {
    return this.#services.action(projectId, serviceId, "list_indexes", {}, options);
  }

  createIndex(
    projectId: string,
    serviceId: string,
    req: SearchCreateIndexRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "create_index", { ...req }, options);
  }

  deleteIndex(
    projectId: string,
    serviceId: string,
    name: string | SearchDeleteIndexRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof name === "string" ? { name } : { ...name };
    return this.#services.action(projectId, serviceId, "delete_index", body, options);
  }

  query(
    projectId: string,
    serviceId: string,
    req: SearchQueryRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "query", { ...req }, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class SecretsClient {
  readonly #transport: PlatformTransport;
  readonly #services: PlatformServicesClient;

  constructor(transport: PlatformTransport, services: PlatformServicesClient) {
    this.#transport = transport;
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  listNamespaces(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ namespaces: SecretsNamespace[]; count: number }>> {
    return this.#services.action(projectId, serviceId, "list_namespaces", {}, options);
  }

  listSecrets(
    projectId: string,
    serviceId: string,
    req: SecretsListRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<
    ServiceActionResult<{
      namespace: string;
      path: string;
      secrets: CustomerSecretMetadata[];
      count: number;
      truncated: boolean;
    }>
  > {
    return this.#services.action(projectId, serviceId, "list_secrets", { ...req }, options);
  }

  putSecret(
    projectId: string,
    serviceId: string,
    req: SecretsPutRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ namespace: string; path: string; key: string; version: number }>> {
    return this.#services.action(projectId, serviceId, "put_secret", { ...req }, options);
  }

  revealSecret(
    projectId: string,
    serviceId: string,
    req: SecretsRevealRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<CustomerSecretValue>> {
    return this.#services.action<CustomerSecretValue>(projectId, serviceId, "reveal_secret", { ...req }, options);
  }

  deleteSecret(
    projectId: string,
    serviceId: string,
    req: SecretsDeleteRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ namespace: string; path: string; key: string; deleted: boolean }>> {
    return this.#services.action(projectId, serviceId, "delete_secret", { ...req }, options);
  }

  async listSinks(projectId: string, options?: PlatformRequestOptions): Promise<SecretSink[]> {
    const res = await this.#transport.request<{ sinks?: SecretSink[] | null }>(
      {
        operation: "secrets.listSinks",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/secret-sinks`,
        mutation: false,
      },
      options,
    );
    return res.sinks ?? [];
  }

  /** Lists cross-product secret exports via `GET /v1/projects/{id}/secret-exports`. */
  async listExports(projectId: string, options?: PlatformRequestOptions): Promise<SecretExport[]> {
    const res = await this.#transport.request<{ exports?: SecretExport[] | null }>(
      {
        operation: "secrets.listExports",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/secret-exports`,
        mutation: false,
      },
      options,
    );
    return res.exports ?? [];
  }

  async createExport(
    projectId: string,
    req: CreateSecretExportRequest,
    options?: PlatformRequestOptions,
  ): Promise<SecretExport> {
    const res = await this.#transport.request<{ export: SecretExport }>(
      {
        operation: "secrets.createExport",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/secret-exports`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.export;
  }

  async getExport(projectId: string, exportId: string, options?: PlatformRequestOptions): Promise<SecretExport> {
    const res = await this.#transport.request<{ export: SecretExport }>(
      {
        operation: "secrets.getExport",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/secret-exports/${enc(exportId)}`,
        mutation: false,
      },
      options,
    );
    return res.export;
  }

  async retryExport(projectId: string, exportId: string, options?: PlatformRequestOptions): Promise<SecretExport> {
    const res = await this.#transport.request<{ export: SecretExport }>(
      {
        operation: "secrets.retryExport",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/secret-exports/${enc(exportId)}/retry`,
        mutation: true,
      },
      options,
    );
    return res.export;
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class RealtimeClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "service_health", {}, options);
  }

  getUsage(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "get_usage", {}, options);
  }

  listNamespaces(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ namespaces: RealtimeNamespace[]; count: number }>> {
    return this.#services.action(projectId, serviceId, "list_namespaces", {}, options);
  }

  createNamespace(
    projectId: string,
    serviceId: string,
    req: RealtimeCreateNamespaceRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    return this.#services.action(projectId, serviceId, "create_namespace", { ...req }, options);
  }

  deleteNamespace(
    projectId: string,
    serviceId: string,
    name: string | RealtimeDeleteNamespaceRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ name: string; deleted: boolean }>> {
    const body = typeof name === "string" ? { name } : { ...name };
    return this.#services.action(projectId, serviceId, "delete_namespace", body, options);
  }

  listChannels(
    projectId: string,
    serviceId: string,
    req: RealtimeListChannelsRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ channels: RealtimeChannel[]; count: number }>> {
    return this.#services.action(projectId, serviceId, "list_channels", { ...req }, options);
  }

  getPresence(
    projectId: string,
    serviceId: string,
    channel: string | RealtimeGetPresenceRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ channel: string; clients: { client_id: string; user_id: string }[]; count: number }>> {
    const body = typeof channel === "string" ? { channel } : { ...channel };
    return this.#services.action(projectId, serviceId, "get_presence", body, options);
  }

  publish(
    projectId: string,
    serviceId: string,
    req: RealtimePublishRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ channel: string; published: boolean; offset: number | null; epoch: string }>> {
    return this.#services.action(projectId, serviceId, "publish_message", { ...req }, options);
  }

  mintTestToken(
    projectId: string,
    serviceId: string,
    req: RealtimeMintTestTokenRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ token: string; subject: string; channel: string; expires_at: string | null }>> {
    return this.#services.action(projectId, serviceId, "mint_test_token", { ...req }, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class MailClient {
  readonly #transport: PlatformTransport;
  readonly #services: PlatformServicesClient;

  constructor(transport: PlatformTransport, services: PlatformServicesClient) {
    this.#transport = transport;
    this.#services = services;
  }

  getUsage(projectId: string, serviceId: string, options?: PlatformRequestOptions): Promise<ServiceActionResult<MailUsage>> {
    return this.#services.action<MailUsage>(projectId, serviceId, "get_usage", {}, options);
  }

  listDomains(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ domains: MailDomain[] }>> {
    return this.#services.action(projectId, serviceId, "list_domains", {}, options);
  }

  addDomain(
    projectId: string,
    serviceId: string,
    domain: string | MailDomainRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ domain: string; dkim_selector: string; dkim_public_key: string }>> {
    const body = typeof domain === "string" ? { domain } : { ...domain };
    return this.#services.action(projectId, serviceId, "add_domain", body, options);
  }

  removeDomain(
    projectId: string,
    serviceId: string,
    domain: string | MailDomainRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult> {
    const body = typeof domain === "string" ? { domain } : { ...domain };
    return this.#services.action(projectId, serviceId, "remove_domain", body, options);
  }

  send(
    projectId: string,
    serviceId: string,
    req: MailSendRequest,
    options?: PlatformRequestOptions,
  ): Promise<MailSendResult> {
    return this.#transport.request<MailSendResult>(
      {
        operation: "mail.send",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/mail/send`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  sendBatch(
    projectId: string,
    serviceId: string,
    req: MailSendBatchRequest,
    options?: PlatformRequestOptions,
  ): Promise<MailSendBatchResult> {
    return this.#transport.request<MailSendBatchResult>(
      {
        operation: "mail.sendBatch",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/services/${enc(serviceId)}/mail/send/batch`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

export class MessagingClient {
  readonly #services: PlatformServicesClient;

  constructor(services: PlatformServicesClient) {
    this.#services = services;
  }

  health(
    projectId: string,
    serviceId: string,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<MessagingHealth>> {
    return this.#services.action<MessagingHealth>(projectId, serviceId, "service_health", {}, options);
  }

  getUsage(
    projectId: string,
    serviceId: string,
    req: MessagingGetUsageRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<MessagingUsage>> {
    return this.#services.action<MessagingUsage>(projectId, serviceId, "get_usage", { ...req }, options);
  }

  listTopics(
    projectId: string,
    serviceId: string,
    req: MessagingListTopicsRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ topics: MessagingTopic[]; next_cursor: string | null }>> {
    return this.#services.action(projectId, serviceId, "list_topics", { ...req }, options);
  }

  createTopic(
    projectId: string,
    serviceId: string,
    req: MessagingCreateTopicRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ topic: MessagingTopic }>> {
    return this.#services.action(projectId, serviceId, "create_topic", { ...req }, options);
  }

  updateTopic(
    projectId: string,
    serviceId: string,
    req: MessagingUpdateTopicRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ topic: MessagingTopic }>> {
    return this.#services.action(projectId, serviceId, "update_topic", { ...req }, options);
  }

  deleteTopic(
    projectId: string,
    serviceId: string,
    topic: string | MessagingDeleteTopicRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ topic_id: string; deleted: boolean; operation_id: string | null }>> {
    const body = typeof topic === "string" ? { topic_id: topic } : { ...topic };
    return this.#services.action(projectId, serviceId, "delete_topic", body, options);
  }

  listSubscriptions(
    projectId: string,
    serviceId: string,
    topic: string | MessagingListSubscriptionsRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ topic_id: string; subscriptions: MessagingSubscription[]; next_cursor: string | null }>> {
    const body = typeof topic === "string" ? { topic_id: topic } : { ...topic };
    return this.#services.action(projectId, serviceId, "list_subscriptions", body, options);
  }

  createSubscription(
    projectId: string,
    serviceId: string,
    req: MessagingCreateSubscriptionRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ subscription: MessagingSubscription; signing_secret?: string }>> {
    return this.#services.action(projectId, serviceId, "create_subscription", { ...req }, options);
  }

  deleteSubscription(
    projectId: string,
    serviceId: string,
    subscription: string | MessagingDeleteSubscriptionRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ subscription_id: string; deleted: boolean }>> {
    const body = typeof subscription === "string" ? { subscription_id: subscription } : { ...subscription };
    return this.#services.action(projectId, serviceId, "delete_subscription", body, options);
  }

  publish(
    projectId: string,
    serviceId: string,
    req: MessagingPublishRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<MessagingPublishResult>> {
    return this.#services.action<MessagingPublishResult>(projectId, serviceId, "publish_message", { ...req }, options);
  }

  listDeliveries(
    projectId: string,
    serviceId: string,
    req: MessagingListDeliveriesRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ deliveries: MessagingDelivery[]; next_cursor: string | null }>> {
    return this.#services.action(projectId, serviceId, "list_deliveries", { ...req }, options);
  }

  listDeadLetters(
    projectId: string,
    serviceId: string,
    req: MessagingListDeadLettersRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ dead_letters: MessagingDelivery[]; next_cursor: string | null }>> {
    return this.#services.action(projectId, serviceId, "list_dead_letters", { ...req }, options);
  }

  redriveDeadLetters(
    projectId: string,
    serviceId: string,
    req: string | MessagingRedriveDeadLettersRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<MessagingRedriveResult>> {
    const body = typeof req === "string" ? { subscription_id: req } : { ...req };
    return this.#services.action<MessagingRedriveResult>(projectId, serviceId, "redrive_dead_letters", body, options);
  }

  listHttpsKeys(
    projectId: string,
    serviceId: string,
    req: MessagingListHttpsKeysRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ keys: MessagingHttpsKey[] }>> {
    return this.#services.action(projectId, serviceId, "list_https_keys", { ...req }, options);
  }

  createHttpsKey(
    projectId: string,
    serviceId: string,
    req: MessagingCreateHttpsKeyRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ key: MessagingHttpsKey; key_secret?: string }>> {
    return this.#services.action(projectId, serviceId, "create_https_key", { ...req }, options);
  }

  revokeHttpsKey(
    projectId: string,
    serviceId: string,
    key: string | MessagingRevokeHttpsKeyRequest,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<{ key_id: string; revoked: boolean }>> {
    const body = typeof key === "string" ? { key_id: key } : { ...key };
    return this.#services.action(projectId, serviceId, "revoke_https_key", body, options);
  }

  action<T = Record<string, unknown>>(
    projectId: string,
    serviceId: string,
    action: string,
    body?: Record<string, unknown>,
    options?: PlatformRequestOptions,
  ): Promise<ServiceActionResult<T>> {
    return this.#services.action<T>(projectId, serviceId, action, body, options);
  }
}

// --- CDC Streams (Track 4B.4) -----------------------------------------------

export class CdcStreamsClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async list(projectId: string, options?: PlatformRequestOptions): Promise<CdcStream[]> {
    const res = await this.#transport.request<{ streams?: CdcStream[] | null }>(
      {
        operation: "cdcStreams.list",
        method: "GET",
        path: `/v1/projects/${enc(projectId)}/cdc-streams`,
        mutation: false,
      },
      options,
    );
    return res.streams ?? [];
  }

  create(projectId: string, req: CreateCdcStreamRequest, options?: PlatformRequestOptions): Promise<CdcStream> {
    return this.#transport.request<CdcStream>(
      {
        operation: "cdcStreams.create",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/cdc-streams`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  delete(projectId: string, streamId: string, options?: PlatformRequestOptions): Promise<void> {
    return this.#transport.request<void>(
      {
        operation: "cdcStreams.delete",
        method: "DELETE",
        path: `/v1/projects/${enc(projectId)}/cdc-streams/${enc(streamId)}`,
        mutation: true,
        expectEmpty: true,
      },
      options,
    );
  }
}

// --- DNS --------------------------------------------------------------------

export class DnsClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async listZones(options: DnsQueryOptions = {}): Promise<DnsZone[]> {
    const { orgId, ...reqOpts } = options;
    const res = await this.#transport.request<{ zones?: DnsZone[] | null }>(
      {
        operation: "dns.listZones",
        method: "GET",
        path: "/v1/dns/zones",
        query: orgId ? { org_id: orgId } : undefined,
        mutation: false,
      },
      reqOpts,
    );
    return res.zones ?? [];
  }

  getZone(zoneId: string, options: DnsQueryOptions = {}): Promise<DnsZone> {
    const { orgId, ...reqOpts } = options;
    return this.#transport.request<DnsZone>(
      {
        operation: "dns.getZone",
        method: "GET",
        path: `/v1/dns/zones/${enc(zoneId)}`,
        query: orgId ? { org_id: orgId } : undefined,
        mutation: false,
      },
      reqOpts,
    );
  }

  createZone(req: CreateDnsZoneRequest, options?: PlatformRequestOptions): Promise<DnsZone> {
    return this.#transport.request<DnsZone>(
      {
        operation: "dns.createZone",
        method: "POST",
        path: "/v1/dns/zones",
        body: req,
        mutation: true,
      },
      options,
    );
  }

  deleteZone(zoneId: string, options: DnsDeleteOptions = {}): Promise<DeleteDnsZoneResult> {
    const { orgId, force, ...reqOpts } = options;
    return this.#transport.request<DeleteDnsZoneResult>(
      {
        operation: "dns.deleteZone",
        method: "DELETE",
        path: `/v1/dns/zones/${enc(zoneId)}`,
        query: {
          org_id: orgId,
          force: force ? "true" : undefined,
        },
        mutation: true,
      },
      reqOpts,
    );
  }

  async listRecords(zoneId: string, options: DnsQueryOptions = {}): Promise<DnsRecord[]> {
    const { orgId, ...reqOpts } = options;
    const res = await this.#transport.request<{ records?: DnsRecord[] | null }>(
      {
        operation: "dns.listRecords",
        method: "GET",
        path: `/v1/dns/zones/${enc(zoneId)}/records`,
        query: orgId ? { org_id: orgId } : undefined,
        mutation: false,
      },
      reqOpts,
    );
    return res.records ?? [];
  }

  upsertRecord(zoneId: string, req: UpsertDnsRecordRequest, options: DnsQueryOptions = {}): Promise<DnsRecord> {
    const { orgId, ...reqOpts } = options;
    return this.#transport.request<DnsRecord>(
      {
        operation: "dns.upsertRecord",
        method: "POST",
        path: `/v1/dns/zones/${enc(zoneId)}/records`,
        query: orgId ? { org_id: orgId } : undefined,
        body: req,
        mutation: true,
      },
      reqOpts,
    );
  }

  deleteRecord(zoneId: string, recordId: string, options: DnsDeleteOptions = {}): Promise<DeleteDnsRecordResult> {
    const { orgId, force, ...reqOpts } = options;
    return this.#transport.request<DeleteDnsRecordResult>(
      {
        operation: "dns.deleteRecord",
        method: "DELETE",
        path: `/v1/dns/zones/${enc(zoneId)}/records/${enc(recordId)}`,
        query: {
          org_id: orgId,
          force: force ? "true" : undefined,
        },
        mutation: true,
      },
      reqOpts,
    );
  }
}

// --- API Keys ---------------------------------------------------------------

export class ApiKeysClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  async list(options: ListApiKeysOptions = {}): Promise<ApiKey[]> {
    const { projectId, serviceId, environmentId, ...reqOpts } = options;
    const res = await this.#transport.request<{ keys?: ApiKey[] | null }>(
      {
        operation: "apiKeys.list",
        method: "GET",
        path: "/v1/api-keys",
        query: {
          project_id: projectId,
          service_id: serviceId,
          environment_id: environmentId,
        },
        mutation: false,
      },
      reqOpts,
    );
    return res.keys ?? [];
  }

  create(req: CreateApiKeyRequest, options?: PlatformRequestOptions): Promise<CreateApiKeyResult> {
    return this.#transport.request<CreateApiKeyResult>(
      {
        operation: "apiKeys.create",
        method: "POST",
        path: "/v1/api-keys",
        body: req,
        mutation: true,
      },
      options,
    );
  }

  async update(keyId: string, req: UpdateApiKeyRequest, options?: PlatformRequestOptions): Promise<ApiKey> {
    const res = await this.#transport.request<{ key: ApiKey }>(
      {
        operation: "apiKeys.update",
        method: "PATCH",
        path: `/v1/api-keys/${enc(keyId)}`,
        body: req,
        mutation: true,
      },
      options,
    );
    return res.key;
  }

  revoke(keyId: string, options: RevokeApiKeyOptions = {}): Promise<void> {
    const { orgId, reason, ...reqOpts } = options;
    return this.#transport.request<void>(
      {
        operation: "apiKeys.revoke",
        method: "DELETE",
        path: `/v1/api-keys/${enc(keyId)}`,
        query: {
          org_id: orgId,
          reason,
        },
        mutation: true,
        expectEmpty: true,
      },
      reqOpts,
    );
  }
}

// --- CloudShell (Track 3D) --------------------------------------------------

export class CloudShellClient {
  readonly #transport: PlatformTransport;

  constructor(transport: PlatformTransport) {
    this.#transport = transport;
  }

  createSession(
    projectId: string,
    req: CreateCloudShellSessionRequest = {},
    options?: PlatformRequestOptions,
  ): Promise<CloudShellSession> {
    return this.#transport.request<CloudShellSession>(
      {
        operation: "cloudShell.createSession",
        method: "POST",
        path: `/v1/projects/${enc(projectId)}/cloudshell/sessions`,
        body: req,
        mutation: true,
      },
      options,
    );
  }

  closeSession(
    projectId: string,
    sessionId: string,
    options?: PlatformRequestOptions,
  ): Promise<CloseCloudShellSessionResult> {
    return this.#transport.request<CloseCloudShellSessionResult>(
      {
        operation: "cloudShell.closeSession",
        method: "DELETE",
        path: `/v1/projects/${enc(projectId)}/cloudshell/sessions/${enc(sessionId)}`,
        mutation: true,
      },
      options,
    );
  }
}

// --- Platform & Unified Impulse Clients -------------------------------------

/** The Impulse Platform v1 API client. */
export class Platform {
  readonly transport: PlatformTransport;
  readonly projects: ProjectsClient;
  readonly environments: EnvironmentsClient;
  readonly services: PlatformServicesClient;
  readonly postgres: PostgresClient;
  readonly objects: ObjectsClient;
  readonly auth: AuthClient;
  readonly cache: CacheClient;
  readonly search: SearchClient;
  readonly secrets: SecretsClient;
  readonly realtime: RealtimeClient;
  readonly messaging: MessagingClient;
  readonly cdcStreams: CdcStreamsClient;
  readonly mail: MailClient;
  readonly dns: DnsClient;
  readonly apiKeys: ApiKeysClient;
  readonly cloudShell: CloudShellClient;

  constructor(options: PlatformClientOptions = {}) {
    this.transport = new PlatformTransport(options);
    this.projects = new ProjectsClient(this.transport);
    this.environments = new EnvironmentsClient(this.transport);
    this.services = new PlatformServicesClient(this.transport);
    this.postgres = new PostgresClient(this.services);
    this.objects = new ObjectsClient(this.transport, this.services);
    this.auth = new AuthClient(this.services);
    this.cache = new CacheClient(this.services);
    this.search = new SearchClient(this.services);
    this.secrets = new SecretsClient(this.transport, this.services);
    this.realtime = new RealtimeClient(this.services);
    this.messaging = new MessagingClient(this.services);
    this.cdcStreams = new CdcStreamsClient(this.transport);
    this.mail = new MailClient(this.transport, this.services);
    this.dns = new DnsClient(this.transport);
    this.apiKeys = new ApiKeysClient(this.transport);
    this.cloudShell = new CloudShellClient(this.transport);
  }
}

export { Platform as ImpulsePlatform };

/** Unified Impulse client combining the Platform control plane (`platform`) with an optional Compute client (`compute`). */
export class Impulse {
  readonly platform: Platform;
  readonly compute?: Compute;

  constructor(options: ImpulseOptions = {}) {
    this.platform = new Platform({
      apiKey: options.platformApiKey,
      baseUrl: options.platformBaseUrl,
      timeoutMs: options.timeoutMs,
      maxRetries: options.maxRetries,
      fetch: options.fetch,
      headers: { ...options.headers, ...options.platformHeaders },
    });

    const computeKey = options.computeApiKey !== undefined ? options.computeApiKey : env("COMPUTE_API_KEY");
    if (computeKey) {
      this.compute = new Compute({
        apiKey: computeKey,
        baseUrl: options.computeBaseUrl,
        timeoutMs: options.timeoutMs,
        maxRetries: options.maxRetries,
        fetch: options.fetch,
        headers: { ...options.headers, ...options.computeHeaders },
      });
    }
  }
}

// --- Internal helpers -------------------------------------------------------

function enc(segment: string): string {
  return encodeURIComponent(segment);
}

function statusCodeName(status: number): string {
  switch (status) {
    case 400:
      return "bad_request";
    case 401:
      return "unauthenticated";
    case 403:
      return "forbidden";
    case 404:
      return "not_found";
    case 409:
      return "conflict";
    case 422:
      return "unprocessable_entity";
    case 429:
      return "rate_limited";
    case 501:
      return "not_implemented";
    case 502:
      return "bad_gateway";
    case 503:
      return "service_unavailable";
    case 504:
      return "gateway_timeout";
    default:
      return `http_${status}`;
  }
}

async function decodePlatformError(res: Response, requestId: string, attempts: number): Promise<PlatformError> {
  let text = "";
  try {
    text = await res.text();
  } catch {
    // Cut body: status still carries what happened.
  }
  const rid = res.headers.get("X-Request-Id") ?? requestId;
  if (/json/i.test(res.headers.get("Content-Type") ?? "") || text.trim().startsWith("{")) {
    try {
      const parsed = JSON.parse(text) as unknown;
      if (isRecord(parsed)) {
        const p = parsed as PlatformProblem;
        const msg = firstNonEmpty(
          typeof p.detail === "string" ? p.detail : undefined,
          typeof p.error === "string" ? p.error : undefined,
          typeof p.message === "string" ? p.message : undefined,
          typeof p.title === "string" ? p.title : undefined,
        );
        const code = typeof p.code === "string" && p.code.trim() !== "" ? p.code : statusCodeName(res.status);
        if (msg || typeof p.code === "string") {
          const title = typeof p.title === "string" && p.title ? p.title : code.replace(/_/g, " ");
          const retryable = typeof p.retryable === "boolean" ? p.retryable : retryStatuses.has(res.status);
          const retryAfter = typeof p.retry_after === "number" && Number.isFinite(p.retry_after) ? p.retry_after : undefined;
          return new PlatformError({
            status: res.status,
            code,
            title,
            detail: msg,
            requestId: typeof p.request_id === "string" && p.request_id ? p.request_id : rid,
            retryable,
            retryAfter,
            problem: p,
            attempts,
          });
        }
      }
    } catch {
      // Not valid JSON.
    }
  }
  return unexpectedPlatformError(res, rid, attempts, text);
}

function unexpectedPlatformError(res: Response, requestId: string, attempts: number, text: string): PlatformError {
  const snippet = text.replace(/\s+/g, " ").trim().slice(0, 200);
  return new PlatformError({
    status: res.status,
    code: "unexpected_response",
    title: `an answer that is not the API's (${res.status} ${res.statusText})`.trim(),
    detail: snippet ? `an answer that is not the API's (${res.status}): ${snippet}` : undefined,
    requestId: res.headers.get("X-Request-Id") ?? requestId,
    retryable: retryStatuses.has(res.status),
    attempts,
  });
}

function retryWait(res: Response, error: PlatformError, attempt: number): number | undefined {
  const marked = error.problem?.retryable;
  if (marked === false || (!marked && !retryStatuses.has(res.status))) {
    return undefined;
  }
  let after: number | undefined;
  const h = res.headers.get("Retry-After");
  if (h !== null && h.trim() !== "") {
    const n = Number(h);
    if (Number.isFinite(n) && n >= 0) {
      after = n * 1000;
    } else if (!Number.isNaN(Date.parse(h))) {
      after = Math.max(0, Date.parse(h) - Date.now());
    }
  }
  if (after === undefined && error.retryAfter !== undefined) {
    after = error.retryAfter * 1000;
  }
  if (after === undefined) {
    return backoff(attempt);
  }
  return after <= maxRetryAfterMs ? after : undefined;
}

function isRecord(v: unknown): v is Record<string, unknown> {
  return typeof v === "object" && v !== null && !Array.isArray(v);
}

function firstNonEmpty(...values: (string | undefined)[]): string | undefined {
  for (const v of values) {
    if (v !== undefined && v.trim() !== "") {
      return v;
    }
  }
  return undefined;
}

function errorMessage(err: unknown): string {
  if (err instanceof Error) {
    const cause = (err as { cause?: unknown }).cause;
    return cause instanceof Error && cause.message ? `${err.message} (${cause.message})` : err.message;
  }
  return String(err);
}

function deadline(ms: number, outer: AbortSignal | undefined) {
  const timer = new AbortController();
  let timedOut = false;
  const id =
    ms > 0 && Number.isFinite(ms)
      ? setTimeout(() => {
          timedOut = true;
          timer.abort(new DOMException(`no answer within ${ms} ms`, "TimeoutError"));
        }, ms)
      : undefined;
  return {
    signal: anySignal([outer, timer.signal]) as AbortSignal,
    timedOut: () => timedOut,
    clear() {
      clearTimeout(id);
    },
  };
}
