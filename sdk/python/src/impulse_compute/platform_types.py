"""TypedDict definitions for the Impulse Platform v1 REST API.

Every field matches impulse-platform/core/internal/httpapi verbatim and mirrors the TypeScript SDK's platform_types.ts.
"""

from __future__ import annotations

from typing import Any, Dict, List, Literal, Mapping, Optional, Sequence

from typing_extensions import NotRequired, TypedDict

# --- Projects ---------------------------------------------------------------


class Project(TypedDict):
    id: str
    org_id: str
    name: str
    slug: str
    status: str


class CreateProjectRequest(TypedDict):
    name: str
    slug: NotRequired[str]
    org_id: NotRequired[str]


class UpdateProjectRequest(TypedDict):
    name: str
    slug: NotRequired[str]
    org_id: NotRequired[str]


# --- Environments & Promotions (Track 3E) -----------------------------------

EnvironmentKind = Literal["production", "staging", "dev", "preview", "custom"]
EnvironmentIsolation = Literal["lightweight", "dedicated"]
PromotionStatus = Literal["pending_approval", "succeeded", "rejected", "failed"]


class ProjectEnvironment(TypedDict):
    id: str
    org_id: str
    project_id: str
    slug: str
    kind: str
    isolation: str
    status: str
    source_environment_id: NotRequired[Optional[str]]
    run_service_id: NotRequired[Optional[str]]
    require_approval: bool
    expires_at: NotRequired[Optional[str]]
    git_branch: NotRequired[str]
    pr_number: NotRequired[Optional[int]]
    metadata: NotRequired[Dict[str, Any]]
    created_at: str
    updated_at: str


class ProjectEnvironmentResource(TypedDict):
    id: str
    environment_id: str
    project_id: str
    source_service_id: str
    service_type: str
    mode: str
    external_ref: NotRequired[str]
    status: str
    error_msg: NotRequired[str]
    created_at: str
    updated_at: str


class EnvironmentDetail(TypedDict):
    environment: ProjectEnvironment
    resources: List[ProjectEnvironmentResource]


class CreateEnvironmentRequest(TypedDict):
    slug: str
    kind: NotRequired[EnvironmentKind]
    isolation: NotRequired[EnvironmentIsolation]
    source_environment: NotRequired[str]
    branch_database: NotRequired[bool]
    require_approval: NotRequired[bool]
    ttl_hours: NotRequired[int]
    expires_at: NotRequired[str]
    git_branch: NotRequired[str]
    pr_number: NotRequired[int]
    metadata: NotRequired[Dict[str, Any]]


class UpdateEnvironmentRequest(TypedDict, total=False):
    ttl_hours: int
    expires_at: str
    git_branch: str
    pr_number: int
    require_approval: bool
    metadata: Dict[str, Any]


class DeleteEnvironmentResult(TypedDict):
    deleted: bool
    environment: ProjectEnvironment


class EnvironmentPromotion(TypedDict):
    id: str
    org_id: str
    project_id: str
    source_environment_id: str
    target_environment_id: str
    service_name: NotRequired[str]
    artifact_ref: NotRequired[str]
    manifest_sha256: NotRequired[str]
    message: NotRequired[str]
    status: str
    requested_by_key: str
    requested_by_actor: NotRequired[str]
    decided_by_key: NotRequired[Optional[str]]
    decided_by_actor: NotRequired[Optional[str]]
    decided_at: NotRequired[Optional[str]]
    error_msg: NotRequired[str]
    created_at: str
    updated_at: str


class PromoteEnvironmentRequest(TypedDict):
    source_environment: str
    service: NotRequired[str]
    deployment_id: NotRequired[str]
    artifact_ref: NotRequired[str]
    manifest_sha256: NotRequired[str]
    dry_run: NotRequired[bool]
    message: NotRequired[str]


class PromotionDiff(TypedDict):
    source_slug: str
    target_slug: str
    source_git_branch: NotRequired[str]
    target_git_branch: NotRequired[str]
    service: NotRequired[str]
    artifact_ref: NotRequired[str]
    manifest_sha256: NotRequired[str]
    source_resource_count: int
    target_resource_count: int
    requires_approval: bool


class PromoteEnvironmentResult(TypedDict, total=False):
    dry_run: bool
    promotion: EnvironmentPromotion
    source_environment: ProjectEnvironment
    target_environment: ProjectEnvironment
    diff: PromotionDiff


class DecidePromotionRequest(TypedDict, total=False):
    reason: str
    message: str


# --- Platform Services ------------------------------------------------------


class ServiceCapability(TypedDict):
    enabled: bool
    reason: NotRequired[str]


class ServiceActionCapability(TypedDict):
    name: str
    label: str
    enabled: bool
    scopes: NotRequired[List[str]]
    reason: NotRequired[str]


class ServiceCapabilities(TypedDict):
    live: ServiceCapability
    reveal_credential: ServiceCapability
    rotate_credential: ServiceCapability
    suspend: ServiceCapability
    unsuspend: ServiceCapability
    delete: ServiceCapability
    actions: NotRequired[List[ServiceActionCapability]]


class ServiceLiveInfo(TypedDict):
    health: str
    endpoint: NotRequired[str]
    detail: NotRequired[Dict[str, str]]
    error: NotRequired[str]


class ServiceComputeAccess(TypedDict):
    allowlist: str
    reason: NotRequired[str]
    message: NotRequired[str]


class PlatformService(TypedDict):
    id: str
    project_id: str
    type: str
    plan: str
    name: str
    status: str
    endpoint: NotRequired[str]
    error: NotRequired[str]
    capabilities: ServiceCapabilities
    live: NotRequired[ServiceLiveInfo]
    compute_access: NotRequired[ServiceComputeAccess]


class CreatePlatformServiceRequest(TypedDict):
    type: str
    plan: str
    name: str
    whmcs_service_id: NotRequired[str]


class ServiceCredential(TypedDict):
    key: str
    value: str


class ServiceActionResult(TypedDict):
    action: str
    status: str
    message: NotRequired[str]
    result: NotRequired[Dict[str, Any]]


# --- Postgres ---------------------------------------------------------------


class PostgresBackupRequest(TypedDict, total=False):
    label: str
    reason: str


class PostgresBranch(TypedDict, total=False):
    name: str
    parent_db: str
    status: str
    expires_at: Optional[str]
    created_at: str


class PostgresCreateBranchRequest(TypedDict):
    name: str
    parent_db: NotRequired[str]
    ttl_hours: NotRequired[int]
    terminate_connections: NotRequired[bool]


class PostgresDeleteBranchRequest(TypedDict, total=False):
    name: str
    branch_id: str


class PostgresIpAllowlistEntry(TypedDict):
    ip_address: str
    ip_label: NotRequired[str]
    created_at: NotRequired[Optional[str]]


class PostgresAddIpRequest(TypedDict):
    ip_address: str
    ip_label: NotRequired[str]


class PostgresRemoveIpRequest(TypedDict):
    ip_address: str


PostgresCdcKind = Literal["search", "realtime"]


class PostgresCdcSlot(TypedDict):
    slot_name: str
    plugin: str
    slot_type: str
    database: str
    active: bool
    lag_bytes: int
    wal_status: str


class PostgresCdcStatus(TypedDict):
    wal_level: str
    wal_logical: bool
    max_slot_wal_keep_size: str
    max_replication_slots: int
    max_wal_senders: int
    slots: List[PostgresCdcSlot]
    publications: Dict[str, str]


class PostgresCdcLogicalEnableRequest(TypedDict):
    consent_restart: bool
    max_slot_wal_keep_size_mb: NotRequired[int]
    max_replication_slots: NotRequired[int]
    max_wal_senders: NotRequired[int]


class PostgresCdcLogicalEnableResult(TypedDict):
    wal_level: str
    max_slot_wal_keep_size: str
    max_replication_slots: int
    max_wal_senders: int
    restarted: bool


class PostgresCdcConfigurePublicationRequest(TypedDict):
    kind: PostgresCdcKind
    tables: Sequence[str]
    replica_identity_full: NotRequired[bool]


class PostgresCdcConfigurePublicationResult(TypedDict):
    configured: bool
    kind: str
    publication: str
    slot_name: str
    tables: List[str]
    table_count: int
    replica_identity_full: bool
    wal_level: str
    wal_logical: bool
    wal_notice: Optional[str]


class PostgresCdcDropSlotRequest(TypedDict):
    slot_name: str


class PostgresCdcDropSlotResult(TypedDict):
    slot_name: str
    dropped: bool
    already_absent: bool
    terminated_pid: Optional[int]


# --- Objects & STS Rules ----------------------------------------------------


class ObjectsBucket(TypedDict):
    name: str
    primary: NotRequired[bool]
    created_at: NotRequired[str]


class ObjectsCreateBucketRequest(TypedDict):
    name: str


class ObjectsBucketRequest(TypedDict):
    bucket: str


class ObjectsListObjectsRequest(TypedDict):
    bucket: str
    prefix: NotRequired[str]
    limit: NotRequired[int]
    continuation_token: NotRequired[str]


class ObjectsPrepareUploadRequest(TypedDict):
    bucket: str
    object_key: str
    expires_in: NotRequired[int]


class ObjectsPrepareDownloadRequest(TypedDict):
    bucket: str
    object_key: str
    expires_in: NotRequired[int]


ObjectsStsAccess = Literal["read_only", "write_only", "read_write"]


class ObjectsStsRule(TypedDict):
    id: str
    org_id: str
    project_id: str
    objects_service_id: str
    auth_service_id: NotRequired[Optional[str]]
    environment_id: NotRequired[Optional[str]]
    name: str
    bucket: str
    prefix_template: str
    access: str
    allowed_roles: List[str]
    max_ttl_seconds: int
    enabled: bool
    created_at: str
    updated_at: str


class CreateObjectsStsRuleRequest(TypedDict):
    name: str
    bucket: str
    prefix_template: str
    access: ObjectsStsAccess
    auth_service_id: NotRequired[str]
    environment_id: NotRequired[str]
    allowed_roles: NotRequired[Sequence[str]]
    max_ttl_seconds: NotRequired[int]
    enabled: NotRequired[bool]


# --- Auth -------------------------------------------------------------------


class AuthUser(TypedDict):
    id: str
    email: NotRequired[str]
    full_name: NotRequired[str]
    name: NotRequired[str]
    confirmed: NotRequired[bool]
    banned: NotRequired[bool]
    roles: NotRequired[List[str]]
    created_at: NotRequired[str]


class AuthListUsersRequest(TypedDict, total=False):
    page: int
    per_page: int
    search: str


class AuthCreateUserRequest(TypedDict):
    email: str
    password: NotRequired[str]
    full_name: NotRequired[str]
    confirmed: NotRequired[bool]


class AuthBanUserRequest(TypedDict):
    user_id: str


class AuthUnbanUserRequest(TypedDict):
    user_id: str


class AuthListSessionsRequest(TypedDict, total=False):
    user_id: str


# --- Cache ------------------------------------------------------------------


class CacheConfig(TypedDict):
    plan_type: str
    tls_enabled: bool
    maxmemory_mb: int
    max_clients: int
    eviction_policy: str


class CacheMetrics(TypedDict):
    used_memory_bytes: int
    maxmemory_bytes: int
    key_count: int
    connected_clients: int
    evicted_keys: int
    expired_keys: int
    keyspace_hits: int
    keyspace_misses: int
    hit_rate: float
    uptime_seconds: int
    persistence_status: str


class CacheSnapshot(TypedDict):
    id: str
    type: str
    status: str
    storage: str
    size_bytes: Optional[int]
    checksum_sha256: Optional[str]
    restorable: bool
    expires_at: Optional[str]
    created_at: Optional[str]


class CacheRestoreSnapshotRequest(TypedDict):
    snapshot_id: str
    confirm: NotRequired[bool]


# --- Search -----------------------------------------------------------------


class SearchIndex(TypedDict):
    name: str
    document_count: NotRequired[int]
    created_at: NotRequired[str]
    updated_at: NotRequired[str]


class SearchCreateIndexRequest(TypedDict):
    name: str
    searchable_attributes: NotRequired[Sequence[str]]
    filterable_attributes: NotRequired[Sequence[str]]
    tenant_filter: NotRequired[str]


class SearchDeleteIndexRequest(TypedDict):
    name: str


class SearchQueryRequest(TypedDict):
    index: str
    query: str
    limit: NotRequired[int]
    offset: NotRequired[int]


# --- Customer Secrets & Secret Sinks / Exports ------------------------------


class SecretsNamespace(TypedDict):
    name: str
    label: str


class CustomerSecretMetadata(TypedDict):
    key: str
    path: str
    comment: str
    version: int
    updated_at: Optional[str]


class CustomerSecretValue(TypedDict):
    namespace: str
    path: str
    key: str
    value: str
    comment: str
    version: int


class SecretsListRequest(TypedDict, total=False):
    namespace: str
    path: str


class SecretsPutRequest(TypedDict):
    path: str
    key: str
    value: str
    namespace: NotRequired[str]
    comment: NotRequired[str]


class SecretsRevealRequest(TypedDict):
    path: str
    key: str
    namespace: NotRequired[str]


class SecretsDeleteRequest(TypedDict):
    path: str
    key: str
    namespace: NotRequired[str]


class SecretSinkField(TypedDict):
    name: str
    label: str
    required: bool
    max_length: int
    pattern: str
    description: str


class SecretSinkSchema(TypedDict):
    fields: List[SecretSinkField]
    supports_create: bool
    supports_update: bool
    environments: List[str]
    max_value_bytes: int
    max_path_length: int
    max_field_length: int


class SecretSink(TypedDict):
    target_service_id: str
    name: str
    status: str
    eligible: bool
    schema: NotRequired[SecretSinkSchema]
    unavailable_reason: NotRequired[str]


SecretExportMode = Literal["create", "update"]


class SecretExportDestination(TypedDict):
    path: str
    field: str
    namespace: NotRequired[str]


class CreateSecretExportRequest(TypedDict):
    source_service_id: str
    source_kind: str
    target_service_id: str
    destination: SecretExportDestination
    mode: SecretExportMode
    source_resource_id: NotRequired[str]
    expected_version: NotRequired[str]


class SecretExport(TypedDict):
    id: str
    org_id: str
    project_id: str
    source_service_id: str
    source_kind: str
    source_resource_id: NotRequired[str]
    source_generation: int
    target_service_id: str
    destination_namespace: NotRequired[str]
    destination_path: str
    destination_field: str
    mode: str
    expected_version: NotRequired[str]
    target_version: NotRequired[str]
    state: str
    error_code: NotRequired[str]
    attempt_count: int
    request_id: NotRequired[str]
    written_at: NotRequired[Optional[str]]
    created_at: str
    updated_at: str


# --- Realtime ---------------------------------------------------------------

RealtimeRecoveryMode = Literal["off", "stream", "cache"]


class RealtimeNamespace(TypedDict):
    name: str
    presence: bool
    join_leave: bool
    history_size: int
    history_ttl_seconds: int
    recovery_mode: str
    allow_client_publish: bool
    allow_client_subscribe: bool
    status: str


class RealtimeCreateNamespaceRequest(TypedDict):
    name: str
    presence: NotRequired[bool]
    join_leave: NotRequired[bool]
    history_size: NotRequired[int]
    history_ttl_seconds: NotRequired[int]
    recovery_mode: NotRequired[RealtimeRecoveryMode]
    allow_client_publish: NotRequired[bool]
    allow_client_subscribe: NotRequired[bool]


class RealtimeDeleteNamespaceRequest(TypedDict):
    name: str


class RealtimeChannel(TypedDict):
    name: str
    num_clients: int


class RealtimeListChannelsRequest(TypedDict, total=False):
    pattern: str


class RealtimeGetPresenceRequest(TypedDict):
    channel: str


class RealtimePublishRequest(TypedDict):
    channel: str
    data: Dict[str, Any]


class RealtimeMintTestTokenRequest(TypedDict, total=False):
    subject: str
    channel: str
    ttl_seconds: int


# --- Mail -------------------------------------------------------------------


class MailUsage(TypedDict):
    quota_used: int
    quota_month: int
    domains_verified: int
    sending_paused: bool


class MailDomain(TypedDict):
    domain: str
    verified: NotRequired[bool]
    status: NotRequired[str]
    dkim_selector: NotRequired[str]
    dkim_public_key: NotRequired[str]


class MailDomainRequest(TypedDict):
    domain: str


class MailAttachment(TypedDict):
    filename: str
    content: str
    content_type: NotRequired[str]


# Note: Mail API expects JSON key "from" (a Python keyword), so TypedDict functional syntax is used.
MailSendRequest = TypedDict(
    "MailSendRequest",
    {
        "from": str,
        "to": Sequence[str],
        "subject": str,
        "text": NotRequired[str],
        "html": NotRequired[str],
        "cc": NotRequired[Sequence[str]],
        "bcc": NotRequired[Sequence[str]],
        "reply_to": NotRequired[str],
        "headers": NotRequired[Dict[str, str]],
        "tags": NotRequired[Sequence[str]],
        "attachments": NotRequired[Sequence[MailAttachment]],
    },
)

MailSendPayload = MailSendRequest


class MailSendBatchRequest(TypedDict):
    messages: Sequence[MailSendRequest]


class MailSendResult(TypedDict, total=False):
    id: str
    status: str


class MailSendBatchResult(TypedDict, total=False):
    ids: List[str]
    results: List[Dict[str, Any]]
    status: str


# --- DNS --------------------------------------------------------------------


class DnsRecordBinding(TypedDict):
    id: str
    zone_id: str
    project_id: NotRequired[Optional[str]]
    service_id: NotRequired[Optional[str]]
    service_type: str
    hostname: str
    record_type: str
    record_value: str
    ttl: int
    priority: NotRequired[Optional[int]]
    locked: bool
    created_by: NotRequired[str]
    created_at: str
    updated_at: str


class DnsZone(TypedDict):
    id: str
    org_id: str
    name: str
    authority: str
    pool_id: NotRequired[Optional[str]]
    pool_label: NotRequired[str]
    vanity_nameservers: NotRequired[List[str]]
    r53_hosted_zone_id: NotRequired[str]
    plesk_service_id: NotRequired[Optional[int]]
    plesk_server_id: NotRequired[Optional[int]]
    ns_status: str
    ns_verified_at: NotRequired[Optional[str]]
    ns_checked_at: NotRequired[Optional[str]]
    ns_observed: NotRequired[List[str]]
    bindings: NotRequired[List[DnsRecordBinding]]
    created_by: NotRequired[str]
    created_at: str
    updated_at: str


class CreateDnsZoneRequest(TypedDict):
    name: str
    org_id: NotRequired[str]
    pool_id: NotRequired[str]


class DeleteDnsZoneResult(TypedDict):
    deleted: bool
    zone_id: str


class DnsRecord(TypedDict):
    id: str
    type: str
    host: str
    value: str
    ttl: int
    priority: NotRequired[Optional[int]]
    note: NotRequired[str]
    managed_by: NotRequired[str]
    binding_id: NotRequired[str]
    project_id: NotRequired[Optional[str]]
    service_id: NotRequired[Optional[str]]
    locked: bool
    read_only: NotRequired[bool]


class UpsertDnsRecordRequest(TypedDict):
    type: str
    host: str
    value: str
    ttl: NotRequired[int]
    priority: NotRequired[int]
    note: NotRequired[str]
    update_note: NotRequired[bool]
    replace_record_id: NotRequired[str]
    force: NotRequired[bool]


class DeleteDnsRecordResult(TypedDict):
    deleted: bool
    record_id: str


# --- API Keys ---------------------------------------------------------------

ApiKeyAudience = Literal["platform", "impulse-compute"]


class ApiKey(TypedDict):
    key_id: str
    org_id: str
    project_id: NotRequired[Optional[str]]
    audience: str
    service_id: NotRequired[Optional[str]]
    environment_id: NotRequired[Optional[str]]
    scopes: List[str]
    name: NotRequired[str]
    created_at: str
    expires_at: NotRequired[Optional[str]]
    revoked_at: NotRequired[Optional[str]]
    last_used_at: NotRequired[Optional[str]]
    panel: NotRequired[bool]


class CreateApiKeyRequest(TypedDict):
    name: str
    scopes: Sequence[str]
    org_id: NotRequired[str]
    project_id: NotRequired[str]
    audience: NotRequired[ApiKeyAudience]
    service_id: NotRequired[str]
    environment_id: NotRequired[str]
    expires_at: NotRequired[str]


class CreateApiKeyResult(TypedDict):
    token: str
    key: ApiKey


class UpdateApiKeyRequest(TypedDict):
    scopes: Sequence[str]
    org_id: NotRequired[str]
    reason: NotRequired[str]


# --- CloudShell (Track 3D) --------------------------------------------------


class CreateCloudShellSessionRequest(TypedDict, total=False):
    rows: int
    cols: int
    origin: str


class CloudShellSession(TypedDict):
    session_id: str
    sandbox_id: str
    exec_id: str
    ws_url: str
    ticket: str
    expires_at: str
    idle_timeout_seconds: int


class CloseCloudShellSessionResult(TypedDict):
    deleted: bool
    session_id: str


# --- Messaging (Track 4) ----------------------------------------------------

MessagingUsageRange = Literal["24h", "7d", "30d"]
MessagingDeliveryState = Literal[
    "pending",
    "delivering",
    "retry_scheduled",
    "delivered",
    "dead_lettered",
    "cancelled",
]
MessagingKeyPermission = Literal[
    "messaging:read",
    "messaging:publish",
    "messaging:manage",
    "publish",
    "topics:read",
    "topics:write",
    "subscriptions:read",
    "subscriptions:write",
    "deliveries:read",
    "redrive",
    "admin",
]


class MessagingHealth(TypedDict):
    health: str
    service_status: str
    plane_state: NotRequired[str]
    plane_reachable: bool
    endpoint: Optional[str]
    plan: str
    region: str


class MessagingGetUsageRequest(TypedDict, total=False):
    range: MessagingUsageRange


class MessagingUsageMetrics(TypedDict):
    retained_storage_mb: float
    retained_limit_mb: float
    messages_published: NotRequired[int]
    messages_delivered: NotRequired[int]
    active_topics: NotRequired[int]
    active_subscriptions: NotRequired[int]
    retained_bytes: NotRequired[int]


class MessagingUsageLimits(TypedDict):
    max_topics: int
    max_subscriptions: int
    max_https_keys: int
    max_native_connections: int
    max_publish_mps: int
    max_retained_bytes: int


class MessagingUsage(TypedDict):
    range: str
    plan: str
    region: str
    usage: MessagingUsageMetrics
    limits: MessagingUsageLimits


class MessagingTopic(TypedDict):
    topic_id: str
    name: str
    description: str
    retention_max_age_seconds: int
    retention_max_bytes: int
    created_at: Optional[str]
    updated_at: Optional[str]


class MessagingListTopicsRequest(TypedDict, total=False):
    limit: int
    cursor: str


class MessagingCreateTopicRequest(TypedDict):
    name: str
    retention_max_age_seconds: NotRequired[int]
    retention_max_bytes: NotRequired[int]
    description: NotRequired[str]


class MessagingUpdateTopicRequest(TypedDict):
    topic_id: str
    retention_max_age_seconds: NotRequired[int]
    retention_max_bytes: NotRequired[int]
    description: NotRequired[str]


class MessagingDeleteTopicRequest(TypedDict):
    topic_id: str


class MessagingSubscription(TypedDict):
    subscription_id: str
    topic_id: str
    name: str
    endpoint_url: str
    status: str
    created_at: Optional[str]


class MessagingListSubscriptionsRequest(TypedDict):
    topic_id: str
    limit: NotRequired[int]
    cursor: NotRequired[str]


class MessagingCreateSubscriptionRequest(TypedDict):
    topic_id: str
    name: str
    endpoint_url: str
    metadata_filter: NotRequired[Dict[str, str]]
    max_attempts: NotRequired[int]
    timeout_seconds: NotRequired[int]
    idempotency_key: NotRequired[str]


class MessagingDeleteSubscriptionRequest(TypedDict):
    subscription_id: str


class MessagingPublishRequest(TypedDict):
    topic_id: str
    payload: Any
    content_type: NotRequired[str]
    metadata: NotRequired[Dict[str, str]]
    idempotency_key: NotRequired[str]


class MessagingPublishResult(TypedDict):
    topic_id: str
    message_id: str
    published_at: Optional[str]


class MessagingDelivery(TypedDict):
    delivery_id: str
    topic_id: str
    subscription_id: str
    message_id: str
    state: str
    attempt_count: int
    last_status_code: Optional[int]
    created_at: Optional[str]
    updated_at: Optional[str]


class MessagingListDeliveriesRequest(TypedDict, total=False):
    topic_id: str
    subscription_id: str
    state: MessagingDeliveryState
    limit: int
    cursor: str


class MessagingListDeadLettersRequest(TypedDict, total=False):
    topic_id: str
    subscription_id: str
    limit: int
    cursor: str


class MessagingRedriveDeadLettersRequest(TypedDict):
    subscription_id: str
    delivery_ids: NotRequired[Sequence[str]]
    limit: NotRequired[int]
    idempotency_key: NotRequired[str]


class MessagingRedriveResult(TypedDict):
    subscription_id: str
    redrive_id: str
    status: str
    queued_count: int


class MessagingHttpsKey(TypedDict):
    key_id: str
    label: str
    prefix: str
    permissions: List[str]
    status: str
    created_at: Optional[str]
    revoked_at: Optional[str]


class MessagingListHttpsKeysRequest(TypedDict, total=False):
    include_revoked: bool


class MessagingCreateHttpsKeyRequest(TypedDict):
    label: str
    permissions: NotRequired[Sequence[MessagingKeyPermission]]
    idempotency_key: NotRequired[str]


class MessagingRevokeHttpsKeyRequest(TypedDict):
    key_id: str
    idempotency_key: NotRequired[str]


# --- CDC Streams (Track 4B.4) -----------------------------------------------

CdcSinkKind = Literal["realtime", "search"]
CdcChannelScope = Literal["tenant_wide", "owner_column"]


class CdcStreamConfig(TypedDict, total=False):
    allowed_columns: Sequence[str]
    channel_scope: CdcChannelScope
    owner_column: str
    primary_key: str
    index_name: str


class CdcStream(TypedDict):
    id: str
    org_id: str
    project_id: str
    source_service_id: str
    target_service_id: str
    sink_kind: str
    publication_name: str
    slot_name: str
    tables: List[str]
    config: Dict[str, Any]
    status: str
    last_lsn: NotRequired[str]
    error: NotRequired[str]
    created_at: str
    updated_at: str


class CreateCdcStreamRequest(TypedDict):
    source_service_id: str
    target_service_id: str
    sink_kind: CdcSinkKind
    slot_name: str
    tables: Sequence[str]
    publication_name: NotRequired[str]
    config: NotRequired[Mapping[str, Any]]


__all__ = [
    "ApiKey",
    "ApiKeyAudience",
    "AuthBanUserRequest",
    "AuthCreateUserRequest",
    "AuthListSessionsRequest",
    "AuthListUsersRequest",
    "AuthUnbanUserRequest",
    "AuthUser",
    "CacheConfig",
    "CacheMetrics",
    "CacheRestoreSnapshotRequest",
    "CacheSnapshot",
    "CdcChannelScope",
    "CdcSinkKind",
    "CdcStream",
    "CdcStreamConfig",
    "CloseCloudShellSessionResult",
    "CloudShellSession",
    "CreateApiKeyRequest",
    "CreateApiKeyResult",
    "CreateCdcStreamRequest",
    "CreateCloudShellSessionRequest",
    "CreateDnsZoneRequest",
    "CreateEnvironmentRequest",
    "CreateObjectsStsRuleRequest",
    "CreatePlatformServiceRequest",
    "CreateProjectRequest",
    "CreateSecretExportRequest",
    "CustomerSecretMetadata",
    "CustomerSecretValue",
    "DecidePromotionRequest",
    "DeleteDnsRecordResult",
    "DeleteDnsZoneResult",
    "DeleteEnvironmentResult",
    "DnsRecord",
    "DnsRecordBinding",
    "DnsZone",
    "EnvironmentDetail",
    "EnvironmentIsolation",
    "EnvironmentKind",
    "EnvironmentPromotion",
    "MailAttachment",
    "MailDomain",
    "MailDomainRequest",
    "MailSendBatchRequest",
    "MailSendBatchResult",
    "MailSendPayload",
    "MailSendRequest",
    "MailSendResult",
    "MailUsage",
    "MessagingCreateHttpsKeyRequest",
    "MessagingCreateSubscriptionRequest",
    "MessagingCreateTopicRequest",
    "MessagingDeleteSubscriptionRequest",
    "MessagingDeleteTopicRequest",
    "MessagingDelivery",
    "MessagingDeliveryState",
    "MessagingGetUsageRequest",
    "MessagingHealth",
    "MessagingHttpsKey",
    "MessagingKeyPermission",
    "MessagingListDeadLettersRequest",
    "MessagingListDeliveriesRequest",
    "MessagingListHttpsKeysRequest",
    "MessagingListSubscriptionsRequest",
    "MessagingListTopicsRequest",
    "MessagingPublishRequest",
    "MessagingPublishResult",
    "MessagingRedriveDeadLettersRequest",
    "MessagingRedriveResult",
    "MessagingRevokeHttpsKeyRequest",
    "MessagingSubscription",
    "MessagingTopic",
    "MessagingUpdateTopicRequest",
    "MessagingUsage",
    "MessagingUsageLimits",
    "MessagingUsageMetrics",
    "MessagingUsageRange",
    "ObjectsBucket",
    "ObjectsBucketRequest",
    "ObjectsCreateBucketRequest",
    "ObjectsListObjectsRequest",
    "ObjectsPrepareDownloadRequest",
    "ObjectsPrepareUploadRequest",
    "ObjectsStsAccess",
    "ObjectsStsRule",
    "PlatformService",
    "PostgresAddIpRequest",
    "PostgresBackupRequest",
    "PostgresBranch",
    "PostgresCdcConfigurePublicationRequest",
    "PostgresCdcConfigurePublicationResult",
    "PostgresCdcDropSlotRequest",
    "PostgresCdcDropSlotResult",
    "PostgresCdcKind",
    "PostgresCdcLogicalEnableRequest",
    "PostgresCdcLogicalEnableResult",
    "PostgresCdcSlot",
    "PostgresCdcStatus",
    "PostgresCreateBranchRequest",
    "PostgresDeleteBranchRequest",
    "PostgresIpAllowlistEntry",
    "PostgresRemoveIpRequest",
    "Project",
    "ProjectEnvironment",
    "ProjectEnvironmentResource",
    "PromoteEnvironmentRequest",
    "PromoteEnvironmentResult",
    "PromotionDiff",
    "PromotionStatus",
    "RealtimeChannel",
    "RealtimeCreateNamespaceRequest",
    "RealtimeDeleteNamespaceRequest",
    "RealtimeGetPresenceRequest",
    "RealtimeListChannelsRequest",
    "RealtimeMintTestTokenRequest",
    "RealtimeNamespace",
    "RealtimePublishRequest",
    "RealtimeRecoveryMode",
    "SearchCreateIndexRequest",
    "SearchDeleteIndexRequest",
    "SearchIndex",
    "SearchQueryRequest",
    "SecretExport",
    "SecretExportDestination",
    "SecretExportMode",
    "SecretSink",
    "SecretSinkField",
    "SecretSinkSchema",
    "SecretsDeleteRequest",
    "SecretsListRequest",
    "SecretsNamespace",
    "SecretsPutRequest",
    "SecretsRevealRequest",
    "ServiceActionCapability",
    "ServiceActionResult",
    "ServiceCapabilities",
    "ServiceCapability",
    "ServiceComputeAccess",
    "ServiceCredential",
    "ServiceLiveInfo",
    "UpdateApiKeyRequest",
    "UpdateEnvironmentRequest",
    "UpdateProjectRequest",
    "UpsertDnsRecordRequest",
]
