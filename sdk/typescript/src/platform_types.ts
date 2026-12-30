// Types for the Impulse Platform v1 REST API.
// Every path, query parameter, request body, and response shape matches impulse-platform/core/internal/httpapi.

/** How the Platform client reaches the API. */
export interface PlatformClientOptions {
  /** Platform API key (`IMPULSE_PLATFORM_API_KEY` when not given). */
  apiKey?: string;
  /** Platform API base URL (`IMPULSE_PLATFORM_API_URL` when not given, else `https://api.impulse.host`). */
  baseUrl?: string;
  /** Per-attempt timeout in milliseconds. Default: 60000. */
  timeoutMs?: number;
  /** Maximum retries on transient failures (429/502/503/504 or transport errors). Default: 2. */
  maxRetries?: number;
  /** Custom `fetch` implementation. */
  fetch?: typeof fetch;
  /** Extra headers sent with every call. */
  headers?: Record<string, string>;
}

/** Per-request overrides for Platform API calls. */
export interface PlatformRequestOptions {
  /**
   * Idempotency-Key sent on the request. Auto-generated only on guaranteed-idempotent POST paths
   * (`/v1/api-keys`, `/v1/projects/{id}/secret-exports`, and `/v1/projects/{id}/services/{sid}/mail/send`);
   * pass explicitly to enable retries on other POST requests.
   */
  idempotencyKey?: string;
  /** Extra headers for this call. */
  headers?: Record<string, string>;
  /** Per-attempt timeout in milliseconds for this call; 0 disables the timeout. */
  timeoutMs?: number;
  /** Cancels the call. */
  signal?: AbortSignal;
  /** Retry limit override for this call. */
  maxRetries?: number;
}

/** Options for constructing the unified `Impulse` client combining Platform and optional Compute. */
export interface ImpulseOptions {
  /** Platform API key (`IMPULSE_PLATFORM_API_KEY` when omitted). */
  platformApiKey?: string;
  /** Platform API base URL (`IMPULSE_PLATFORM_API_URL` when omitted, else `https://api.impulse.host`). */
  platformBaseUrl?: string;
  /**
   * Compute API key (`COMPUTE_API_KEY` when omitted). Pass `null` or `""` to leave `compute` disabled even when
   * `COMPUTE_API_KEY` is set in the environment.
   */
  computeApiKey?: string | null;
  /** Compute API base URL (`COMPUTE_API_URL` when omitted). */
  computeBaseUrl?: string;
  /** Shared per-attempt timeout in milliseconds. */
  timeoutMs?: number;
  /** Shared maximum retries for transient errors. */
  maxRetries?: number;
  /** Shared custom `fetch` implementation. */
  fetch?: typeof fetch;
  /** Headers sent with both Platform and Compute requests. */
  headers?: Record<string, string>;
  /** Headers sent only with Platform requests. */
  platformHeaders?: Record<string, string>;
  /** Headers sent only with Compute requests. */
  computeHeaders?: Record<string, string>;
}

// --- Projects ---------------------------------------------------------------

export interface Project {
  id: string;
  org_id: string;
  name: string;
  slug: string;
  status: string;
}

export interface CreateProjectRequest {
  name: string;
  slug?: string;
  org_id?: string;
}

export interface UpdateProjectRequest {
  name: string;
  slug?: string;
  org_id?: string;
}

// --- Environments & Promotions (Track 3E) -----------------------------------

export type EnvironmentKind = "production" | "staging" | "dev" | "preview" | "custom";
export type EnvironmentIsolation = "lightweight" | "dedicated";
export type EnvironmentStatus = "provisioning" | "ready" | "deleting" | "deleted" | "error" | (string & {});
export type PromotionStatus = "pending_approval" | "succeeded" | "rejected" | "failed" | (string & {});

export interface ProjectEnvironment {
  id: string;
  org_id: string;
  project_id: string;
  slug: string;
  kind: EnvironmentKind;
  isolation: EnvironmentIsolation;
  status: EnvironmentStatus;
  source_environment_id?: string | null;
  run_service_id?: string | null;
  require_approval: boolean;
  expires_at?: string | null;
  git_branch?: string;
  pr_number?: number | null;
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface ProjectEnvironmentResource {
  id: string;
  environment_id: string;
  project_id: string;
  source_service_id: string;
  service_type: string;
  mode: string;
  external_ref?: string;
  status: string;
  error_msg?: string;
  created_at: string;
  updated_at: string;
}

export interface EnvironmentDetail {
  environment: ProjectEnvironment;
  resources: ProjectEnvironmentResource[];
}

export interface CreateEnvironmentRequest {
  slug: string;
  kind?: EnvironmentKind;
  isolation?: EnvironmentIsolation;
  source_environment?: string;
  branch_database?: boolean;
  require_approval?: boolean;
  ttl_hours?: number;
  expires_at?: string;
  git_branch?: string;
  pr_number?: number;
  metadata?: Record<string, unknown>;
}

export interface UpdateEnvironmentRequest {
  ttl_hours?: number;
  expires_at?: string;
  git_branch?: string;
  pr_number?: number;
  require_approval?: boolean;
  metadata?: Record<string, unknown>;
}

export interface DeleteEnvironmentResult {
  deleted: boolean;
  environment: ProjectEnvironment;
}

export interface EnvironmentPromotion {
  id: string;
  org_id: string;
  project_id: string;
  source_environment_id: string;
  target_environment_id: string;
  service_name?: string;
  artifact_ref?: string;
  manifest_sha256?: string;
  message?: string;
  status: PromotionStatus;
  requested_by_key: string;
  requested_by_actor?: string;
  decided_by_key?: string | null;
  decided_by_actor?: string | null;
  decided_at?: string | null;
  error_msg?: string;
  created_at: string;
  updated_at: string;
}

export interface PromoteEnvironmentRequest {
  source_environment: string;
  service?: string;
  deployment_id?: string;
  artifact_ref?: string;
  manifest_sha256?: string;
  dry_run?: boolean;
  message?: string;
}

export interface PromotionDiff {
  source_slug: string;
  target_slug: string;
  source_git_branch?: string;
  target_git_branch?: string;
  service?: string;
  artifact_ref?: string;
  manifest_sha256?: string;
  source_resource_count: number;
  target_resource_count: number;
  requires_approval: boolean;
}

export interface PromoteEnvironmentResult {
  dry_run?: boolean;
  promotion?: EnvironmentPromotion;
  source_environment?: ProjectEnvironment;
  target_environment?: ProjectEnvironment;
  diff?: PromotionDiff;
}

export interface DecidePromotionRequest {
  reason?: string;
  message?: string;
}

// --- Platform Services ------------------------------------------------------

export interface ServiceCapability {
  enabled: boolean;
  reason?: string;
}

export interface ServiceActionCapability {
  name: string;
  label: string;
  enabled: boolean;
  scopes?: string[];
  reason?: string;
}

export interface ServiceCapabilities {
  live: ServiceCapability;
  reveal_credential: ServiceCapability;
  rotate_credential: ServiceCapability;
  suspend: ServiceCapability;
  unsuspend: ServiceCapability;
  delete: ServiceCapability;
  actions?: ServiceActionCapability[];
}

export interface ServiceLiveInfo {
  health: string;
  endpoint?: string;
  detail?: Record<string, string>;
  error?: string;
}

export interface ServiceComputeAccess {
  allowlist: string;
  reason?: string;
  message?: string;
}

export interface PlatformService {
  id: string;
  project_id: string;
  type: string;
  plan: string;
  name: string;
  status: string;
  endpoint?: string;
  error?: string;
  capabilities: ServiceCapabilities;
  live?: ServiceLiveInfo;
  compute_access?: ServiceComputeAccess;
}

export interface CreatePlatformServiceRequest {
  type: string;
  plan: string;
  name: string;
  whmcs_service_id?: string;
}

export interface GetPlatformServiceOptions extends PlatformRequestOptions {
  /** Run a live driver Describe probe (`?live=1`). */
  live?: boolean;
}

export interface ServiceCredential {
  key: string;
  value: string;
}

export interface ServiceActionResult<T = Record<string, unknown>> {
  action: string;
  status: string;
  message?: string;
  result?: T;
}

export interface WaitReadyOptions {
  /** Maximum total wait in milliseconds. Default: 300000. */
  timeoutMs?: number;
  /** Initial polling interval in milliseconds (grows with backoff up to 5000ms). Default: 500. */
  pollIntervalMs?: number;
  /** Cancels polling. */
  signal?: AbortSignal;
}

// --- Postgres ---------------------------------------------------------------

export interface PostgresBackupRequest {
  label?: string;
  reason?: string;
}

export interface PostgresBranch {
  name?: string;
  parent_db?: string;
  status?: string;
  expires_at?: string | null;
  created_at?: string;
  [key: string]: unknown;
}

export interface PostgresCreateBranchRequest {
  name: string;
  parent_db?: string;
  ttl_hours?: number;
  terminate_connections?: boolean;
}

export interface PostgresDeleteBranchRequest {
  name?: string;
  branch_id?: string;
}

export interface PostgresIpAllowlistEntry {
  ip_address: string;
  ip_label?: string;
  created_at?: string | null;
}

export interface PostgresAddIpRequest {
  ip_address: string;
  ip_label?: string;
}

export interface PostgresRemoveIpRequest {
  ip_address: string;
}

export type PostgresCdcKind = "search" | "realtime";

export interface PostgresCdcSlot {
  slot_name: string;
  plugin: string;
  slot_type: string;
  database: string;
  active: boolean;
  lag_bytes: number;
  wal_status: string;
}

export interface PostgresCdcStatus {
  wal_level: string;
  wal_logical: boolean;
  max_slot_wal_keep_size: string;
  max_replication_slots: number;
  max_wal_senders: number;
  slots: PostgresCdcSlot[];
  publications: {
    search: string;
    realtime: string;
    [key: string]: string;
  };
}

export interface PostgresCdcLogicalEnableRequest {
  consent_restart: boolean;
  max_slot_wal_keep_size_mb?: number;
  max_replication_slots?: number;
  max_wal_senders?: number;
}

export interface PostgresCdcLogicalEnableResult {
  wal_level: string;
  max_slot_wal_keep_size: string;
  max_replication_slots: number;
  max_wal_senders: number;
  restarted: boolean;
}

export interface PostgresCdcConfigurePublicationRequest {
  kind: PostgresCdcKind;
  tables: string[];
  replica_identity_full?: boolean;
}

export interface PostgresCdcConfigurePublicationResult {
  configured: boolean;
  kind: string;
  publication: string;
  slot_name: string;
  tables: string[];
  table_count: number;
  replica_identity_full: boolean;
  wal_level: string;
  wal_logical: boolean;
  wal_notice: string | null;
}

export interface PostgresCdcDropSlotRequest {
  slot_name: string;
}

export interface PostgresCdcDropSlotResult {
  slot_name: string;
  dropped: boolean;
  already_absent: boolean;
  terminated_pid: number | null;
}

// --- Objects & STS Rules ----------------------------------------------------

export interface ObjectsBucket {
  name: string;
  primary?: boolean;
  created_at?: string;
  [key: string]: unknown;
}

export interface ObjectsCreateBucketRequest {
  name: string;
}

export interface ObjectsBucketRequest {
  bucket: string;
}

export interface ObjectsListObjectsRequest {
  bucket: string;
  prefix?: string;
  limit?: number;
  continuation_token?: string;
}

export interface ObjectsPrepareUploadRequest {
  bucket: string;
  object_key: string;
  expires_in?: number;
}

export interface ObjectsPrepareDownloadRequest {
  bucket: string;
  object_key: string;
  expires_in?: number;
}

export type ObjectsStsAccess = "read_only" | "write_only" | "read_write";

export interface ObjectsStsRule {
  id: string;
  org_id: string;
  project_id: string;
  objects_service_id: string;
  auth_service_id?: string | null;
  environment_id?: string | null;
  name: string;
  bucket: string;
  prefix_template: string;
  access: ObjectsStsAccess;
  allowed_roles: string[];
  max_ttl_seconds: number;
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface CreateObjectsStsRuleRequest {
  name: string;
  bucket: string;
  prefix_template: string;
  access: ObjectsStsAccess;
  auth_service_id?: string;
  environment_id?: string;
  allowed_roles?: string[];
  max_ttl_seconds?: number;
  enabled?: boolean;
}

// --- Auth -------------------------------------------------------------------

export interface AuthUser {
  id: string;
  email?: string;
  full_name?: string;
  name?: string;
  confirmed?: boolean;
  banned?: boolean;
  roles?: string[];
  created_at?: string;
  [key: string]: unknown;
}

export interface AuthListUsersRequest {
  page?: number;
  per_page?: number;
  search?: string;
}

export interface AuthCreateUserRequest {
  email: string;
  password?: string;
  full_name?: string;
  confirmed?: boolean;
}

export interface AuthBanUserRequest {
  user_id: string;
}

export interface AuthUnbanUserRequest {
  user_id: string;
}

export interface AuthListSessionsRequest {
  user_id?: string;
}

// --- Cache ------------------------------------------------------------------

export interface CacheConfig {
  plan_type: string;
  tls_enabled: boolean;
  maxmemory_mb: number;
  max_clients: number;
  eviction_policy: string;
}

export interface CacheMetrics {
  used_memory_bytes: number;
  maxmemory_bytes: number;
  key_count: number;
  connected_clients: number;
  evicted_keys: number;
  expired_keys: number;
  keyspace_hits: number;
  keyspace_misses: number;
  hit_rate: number;
  uptime_seconds: number;
  persistence_status: string;
}

export interface CacheSnapshot {
  id: string;
  type: string;
  status: string;
  storage: string;
  size_bytes: number | null;
  checksum_sha256: string | null;
  restorable: boolean;
  expires_at: string | null;
  created_at: string | null;
}

export interface CacheRestoreSnapshotRequest {
  snapshot_id: string;
  confirm?: boolean;
}

// --- Search -----------------------------------------------------------------

export interface SearchIndex {
  name: string;
  document_count?: number;
  created_at?: string;
  updated_at?: string;
  [key: string]: unknown;
}

export interface SearchCreateIndexRequest {
  name: string;
  searchable_attributes?: string[];
  filterable_attributes?: string[];
  tenant_filter?: string;
}

export interface SearchDeleteIndexRequest {
  name: string;
}

export interface SearchQueryRequest {
  index: string;
  query: string;
  limit?: number;
  offset?: number;
}

// --- Customer Secrets & Secret Sinks / Exports ------------------------------

export interface SecretsNamespace {
  name: string;
  label: string;
}

export interface CustomerSecretMetadata {
  key: string;
  path: string;
  comment: string;
  version: number;
  updated_at: string | null;
}

export interface CustomerSecretValue {
  namespace: string;
  path: string;
  key: string;
  value: string;
  comment: string;
  version: number;
}

export interface SecretsListRequest {
  namespace?: string;
  path?: string;
}

export interface SecretsPutRequest {
  namespace?: string;
  path: string;
  key: string;
  value: string;
  comment?: string;
}

export interface SecretsRevealRequest {
  namespace?: string;
  path: string;
  key: string;
}

export interface SecretsDeleteRequest {
  namespace?: string;
  path: string;
  key: string;
}

export interface SecretSinkField {
  name: string;
  label: string;
  required: boolean;
  max_length: number;
  pattern: string;
  description: string;
}

export interface SecretSinkSchema {
  fields: SecretSinkField[];
  supports_create: boolean;
  supports_update: boolean;
  environments: string[];
  max_value_bytes: number;
  max_path_length: number;
  max_field_length: number;
}

export interface SecretSink {
  target_service_id: string;
  name: string;
  status: string;
  eligible: boolean;
  schema?: SecretSinkSchema;
  unavailable_reason?: string;
}

export type SecretExportMode = "create" | "update";

export interface SecretExportDestination {
  namespace?: string;
  path: string;
  field: string;
}

export interface CreateSecretExportRequest {
  source_service_id: string;
  source_kind: string;
  source_resource_id?: string;
  target_service_id: string;
  destination: SecretExportDestination;
  mode: SecretExportMode;
  expected_version?: string;
}

export interface SecretExport {
  id: string;
  org_id: string;
  project_id: string;
  source_service_id: string;
  source_kind: string;
  source_resource_id?: string;
  source_generation: number;
  target_service_id: string;
  destination_namespace?: string;
  destination_path: string;
  destination_field: string;
  mode: SecretExportMode;
  expected_version?: string;
  target_version?: string;
  state: string;
  error_code?: string;
  attempt_count: number;
  request_id?: string;
  written_at?: string | null;
  created_at: string;
  updated_at: string;
}

// --- Realtime ---------------------------------------------------------------

export type RealtimeRecoveryMode = "off" | "stream" | "cache";

export interface RealtimeNamespace {
  name: string;
  presence: boolean;
  join_leave: boolean;
  history_size: number;
  history_ttl_seconds: number;
  recovery_mode: RealtimeRecoveryMode | (string & {});
  allow_client_publish: boolean;
  allow_client_subscribe: boolean;
  status: string;
}

export interface RealtimeCreateNamespaceRequest {
  name: string;
  presence?: boolean;
  join_leave?: boolean;
  history_size?: number;
  history_ttl_seconds?: number;
  recovery_mode?: RealtimeRecoveryMode;
  allow_client_publish?: boolean;
  allow_client_subscribe?: boolean;
}

export interface RealtimeDeleteNamespaceRequest {
  name: string;
}

export interface RealtimeChannel {
  name: string;
  num_clients: number;
}

export interface RealtimeListChannelsRequest {
  pattern?: string;
}

export interface RealtimeGetPresenceRequest {
  channel: string;
}

export interface RealtimePublishRequest {
  channel: string;
  data: Record<string, unknown>;
}

export interface RealtimeMintTestTokenRequest {
  subject?: string;
  channel?: string;
  ttl_seconds?: number;
}

// --- Mail -------------------------------------------------------------------

export interface MailUsage {
  quota_used: number;
  quota_month: number;
  domains_verified: number;
  sending_paused: boolean;
}

export interface MailDomain {
  domain: string;
  verified?: boolean;
  status?: string;
  dkim_selector?: string;
  dkim_public_key?: string;
  [key: string]: unknown;
}

export interface MailDomainRequest {
  domain: string;
}

export interface MailAttachment {
  filename: string;
  content: string;
  content_type?: string;
}

export interface MailSendRequest {
  from: string;
  to: string[];
  subject: string;
  text?: string;
  html?: string;
  cc?: string[];
  bcc?: string[];
  reply_to?: string;
  headers?: Record<string, string>;
  tags?: string[];
  attachments?: MailAttachment[];
}

export interface MailSendResult {
  id?: string;
  status?: string;
  [key: string]: unknown;
}

export interface MailSendBatchRequest {
  messages: MailSendRequest[];
}

export interface MailSendBatchResult {
  ids?: string[];
  results?: MailSendResult[];
  status?: string;
  [key: string]: unknown;
}

// --- DNS --------------------------------------------------------------------

export interface DnsRecordBinding {
  id: string;
  zone_id: string;
  project_id?: string | null;
  service_id?: string | null;
  service_type: string;
  hostname: string;
  record_type: string;
  record_value: string;
  ttl: number;
  priority?: number | null;
  locked: boolean;
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export interface DnsZone {
  id: string;
  org_id: string;
  name: string;
  authority: string;
  pool_id?: string | null;
  pool_label?: string;
  vanity_nameservers?: string[];
  r53_hosted_zone_id?: string;
  plesk_service_id?: number | null;
  plesk_server_id?: number | null;
  ns_status: string;
  ns_verified_at?: string | null;
  ns_checked_at?: string | null;
  ns_observed?: string[];
  bindings?: DnsRecordBinding[];
  created_by?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateDnsZoneRequest {
  name: string;
  org_id?: string;
  pool_id?: string;
}

export interface DeleteDnsZoneResult {
  deleted: boolean;
  zone_id: string;
}

export interface DnsRecord {
  id: string;
  type: string;
  host: string;
  value: string;
  ttl: number;
  priority?: number | null;
  note?: string;
  managed_by?: string;
  binding_id?: string;
  project_id?: string | null;
  service_id?: string | null;
  locked: boolean;
  read_only?: boolean;
}

export interface UpsertDnsRecordRequest {
  type: string;
  host: string;
  value: string;
  ttl?: number;
  priority?: number;
  note?: string;
  update_note?: boolean;
  replace_record_id?: string;
  force?: boolean;
}

export interface DeleteDnsRecordResult {
  deleted: boolean;
  record_id: string;
}

export interface DnsQueryOptions extends PlatformRequestOptions {
  orgId?: string;
}

export interface DnsDeleteOptions extends PlatformRequestOptions {
  orgId?: string;
  force?: boolean;
}

// --- API Keys ---------------------------------------------------------------

export type ApiKeyAudience = "platform" | "impulse-compute";

export interface ApiKey {
  key_id: string;
  org_id: string;
  project_id?: string | null;
  audience: ApiKeyAudience | (string & {});
  service_id?: string | null;
  environment_id?: string | null;
  scopes: string[];
  name?: string;
  created_at: string;
  expires_at?: string | null;
  revoked_at?: string | null;
  last_used_at?: string | null;
  panel?: boolean;
}

export interface ListApiKeysOptions extends PlatformRequestOptions {
  projectId?: string;
  serviceId?: string;
  environmentId?: string;
}

export interface CreateApiKeyRequest {
  name: string;
  scopes: string[];
  org_id?: string;
  project_id?: string;
  audience?: ApiKeyAudience;
  service_id?: string;
  environment_id?: string;
  expires_at?: string;
}

export interface CreateApiKeyResult {
  token: string;
  key: ApiKey;
}

export interface UpdateApiKeyRequest {
  scopes: string[];
  org_id?: string;
  reason?: string;
}

export interface RevokeApiKeyOptions extends PlatformRequestOptions {
  orgId?: string;
  reason?: string;
}

// --- CloudShell (Track 3D) --------------------------------------------------

export interface CreateCloudShellSessionRequest {
  rows?: number;
  cols?: number;
  origin?: string;
}

export interface CloudShellSession {
  session_id: string;
  sandbox_id: string;
  exec_id: string;
  ws_url: string;
  ticket: string;
  expires_at: string;
  idle_timeout_seconds: number;
}

export interface CloseCloudShellSessionResult {
  deleted: boolean;
  session_id: string;
}

// --- Messaging (Track 4) ----------------------------------------------------

export type MessagingUsageRange = "24h" | "7d" | "30d";

export type MessagingDeliveryState =
  | "pending"
  | "delivering"
  | "retry_scheduled"
  | "delivered"
  | "dead_lettered"
  | "cancelled";

export type MessagingKeyPermission =
  | "messaging:read"
  | "messaging:publish"
  | "messaging:manage"
  | "publish"
  | "topics:read"
  | "topics:write"
  | "subscriptions:read"
  | "subscriptions:write"
  | "deliveries:read"
  | "redrive"
  | "admin";

export interface MessagingHealth {
  health: string;
  service_status: string;
  plane_state?: string;
  plane_reachable: boolean;
  endpoint: string | null;
  plan: string;
  region: string;
}

export interface MessagingGetUsageRequest {
  range?: MessagingUsageRange;
}

export interface MessagingUsageMetrics {
  retained_storage_mb: number;
  retained_limit_mb: number;
  messages_published?: number;
  messages_delivered?: number;
  active_topics?: number;
  active_subscriptions?: number;
  retained_bytes?: number;
}

export interface MessagingUsageLimits {
  max_topics: number;
  max_subscriptions: number;
  max_https_keys: number;
  max_native_connections: number;
  max_publish_mps: number;
  max_retained_bytes: number;
}

export interface MessagingUsage {
  range: string;
  plan: string;
  region: string;
  usage: MessagingUsageMetrics;
  limits: MessagingUsageLimits;
}

export interface MessagingTopic {
  topic_id: string;
  name: string;
  description: string;
  retention_max_age_seconds: number;
  retention_max_bytes: number;
  created_at: string | null;
  updated_at: string | null;
}

export interface MessagingListTopicsRequest {
  limit?: number;
  cursor?: string;
}

export interface MessagingCreateTopicRequest {
  name: string;
  retention_max_age_seconds?: number;
  retention_max_bytes?: number;
  description?: string;
}

export interface MessagingUpdateTopicRequest {
  topic_id: string;
  retention_max_age_seconds?: number;
  retention_max_bytes?: number;
  description?: string;
}

export interface MessagingDeleteTopicRequest {
  topic_id: string;
}

export interface MessagingSubscription {
  subscription_id: string;
  topic_id: string;
  name: string;
  endpoint_url: string;
  status: string;
  created_at: string | null;
}

export interface MessagingListSubscriptionsRequest {
  topic_id: string;
  limit?: number;
  cursor?: string;
}

export interface MessagingCreateSubscriptionRequest {
  topic_id: string;
  name: string;
  endpoint_url: string;
  metadata_filter?: Record<string, string>;
  max_attempts?: number;
  timeout_seconds?: number;
  idempotency_key?: string;
}

export interface MessagingDeleteSubscriptionRequest {
  subscription_id: string;
}

export interface MessagingPublishRequest {
  topic_id: string;
  payload: unknown;
  content_type?: string;
  metadata?: Record<string, string>;
  idempotency_key?: string;
}

export interface MessagingPublishResult {
  topic_id: string;
  message_id: string;
  published_at: string | null;
}

export interface MessagingDelivery {
  delivery_id: string;
  topic_id: string;
  subscription_id: string;
  message_id: string;
  state: MessagingDeliveryState | (string & {});
  attempt_count: number;
  last_status_code: number | null;
  created_at: string | null;
  updated_at: string | null;
}

export interface MessagingListDeliveriesRequest {
  topic_id?: string;
  subscription_id?: string;
  state?: MessagingDeliveryState;
  limit?: number;
  cursor?: string;
}

export interface MessagingListDeadLettersRequest {
  topic_id?: string;
  subscription_id?: string;
  limit?: number;
  cursor?: string;
}

export interface MessagingRedriveDeadLettersRequest {
  subscription_id: string;
  delivery_ids?: string[];
  limit?: number;
  idempotency_key?: string;
}

export interface MessagingRedriveResult {
  subscription_id: string;
  redrive_id: string;
  status: string;
  queued_count: number;
}

export interface MessagingHttpsKey {
  key_id: string;
  label: string;
  prefix: string;
  permissions: string[];
  status: string;
  created_at: string | null;
  revoked_at: string | null;
}

export interface MessagingListHttpsKeysRequest {
  include_revoked?: boolean;
}

export interface MessagingCreateHttpsKeyRequest {
  label: string;
  permissions?: MessagingKeyPermission[];
  idempotency_key?: string;
}

export interface MessagingRevokeHttpsKeyRequest {
  key_id: string;
  idempotency_key?: string;
}

// --- CDC Streams (Track 4B.4) -----------------------------------------------

export type CdcSinkKind = "realtime" | "search";
export type CdcChannelScope = "tenant_wide" | "owner_column";

export interface CdcStreamConfig {
  allowed_columns?: string[];
  channel_scope?: CdcChannelScope;
  owner_column?: string;
  primary_key?: string;
  index_name?: string;
  [key: string]: unknown;
}

export interface CdcStream {
  id: string;
  org_id: string;
  project_id: string;
  source_service_id: string;
  target_service_id: string;
  sink_kind: CdcSinkKind | (string & {});
  publication_name: string;
  slot_name: string;
  tables: string[];
  config: CdcStreamConfig;
  status: string;
  last_lsn?: string;
  error?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateCdcStreamRequest {
  source_service_id: string;
  target_service_id: string;
  sink_kind: CdcSinkKind;
  publication_name?: string;
  slot_name: string;
  tables: string[];
  config?: CdcStreamConfig;
}
