"""The async Impulse Platform v1 API client and unified Impulse facade.

The sync client (_platform_sync) is made from this one by scripts/unasync.py: edit this file, then run it.
"""

from __future__ import annotations

import json
import os
import time
from typing import Any, Dict, List, Mapping, Optional, Union, cast

import httpx

from . import _core, _platform_core
from ._client_async import AsyncCompute
from ._errors import PlatformConnectionError, PlatformError
from ._platform_core import DEFAULT_PLATFORM_BASE_URL, quote_segment
from ._support_async import sleep
from .platform_types import (
    ApiKey,
    AuthBanUserRequest,
    AuthCreateUserRequest,
    AuthListSessionsRequest,
    AuthListUsersRequest,
    AuthUnbanUserRequest,
    CacheRestoreSnapshotRequest,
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
    DecidePromotionRequest,
    DeleteDnsRecordResult,
    DeleteDnsZoneResult,
    DeleteEnvironmentResult,
    DnsRecord,
    DnsZone,
    EnvironmentDetail,
    EnvironmentPromotion,
    MailDomainRequest,
    MailSendBatchRequest,
    MailSendBatchResult,
    MailSendPayload,
    MailSendResult,
    MessagingCreateHttpsKeyRequest,
    MessagingCreateSubscriptionRequest,
    MessagingCreateTopicRequest,
    MessagingDeleteSubscriptionRequest,
    MessagingDeleteTopicRequest,
    MessagingGetUsageRequest,
    MessagingListDeadLettersRequest,
    MessagingListDeliveriesRequest,
    MessagingListHttpsKeysRequest,
    MessagingListSubscriptionsRequest,
    MessagingListTopicsRequest,
    MessagingPublishRequest,
    MessagingRedriveDeadLettersRequest,
    MessagingRevokeHttpsKeyRequest,
    MessagingUpdateTopicRequest,
    ObjectsBucketRequest,
    ObjectsCreateBucketRequest,
    ObjectsListObjectsRequest,
    ObjectsPrepareDownloadRequest,
    ObjectsPrepareUploadRequest,
    ObjectsStsRule,
    PlatformService,
    PostgresAddIpRequest,
    PostgresBackupRequest,
    PostgresCdcConfigurePublicationRequest,
    PostgresCdcDropSlotRequest,
    PostgresCdcLogicalEnableRequest,
    PostgresCreateBranchRequest,
    PostgresDeleteBranchRequest,
    PostgresRemoveIpRequest,
    Project,
    ProjectEnvironment,
    PromoteEnvironmentRequest,
    PromoteEnvironmentResult,
    RealtimeCreateNamespaceRequest,
    RealtimeDeleteNamespaceRequest,
    RealtimeGetPresenceRequest,
    RealtimeListChannelsRequest,
    RealtimeMintTestTokenRequest,
    RealtimePublishRequest,
    SearchCreateIndexRequest,
    SearchDeleteIndexRequest,
    SearchQueryRequest,
    SecretExport,
    SecretSink,
    SecretsDeleteRequest,
    SecretsListRequest,
    SecretsPutRequest,
    SecretsRevealRequest,
    ServiceActionResult,
    ServiceCredential,
    UpdateApiKeyRequest,
    UpdateEnvironmentRequest,
    UpdateProjectRequest,
    UpsertDnsRecordRequest,
)


class AsyncPlatformTransport:
    """Sends Impulse Platform v1 API calls: Bearer auth, HTTPS/loopback check, retries and typed errors."""

    def __init__(
        self,
        *,
        api_key: Optional[str] = None,
        base_url: Optional[str] = None,
        timeout: float = _core.DEFAULT_TIMEOUT,
        max_retries: int = _core.DEFAULT_MAX_RETRIES,
        http_client: Optional[httpx.AsyncClient] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        self._api_key, self.base_url = _platform_core.platform_settings(api_key, base_url)
        self.timeout = timeout
        self.max_retries = max(0, max_retries)
        self._own = http_client is None
        self._client = (
            http_client
            if http_client is not None
            else httpx.AsyncClient(timeout=timeout, follow_redirects=False)
        )
        self._headers: Dict[str, str] = dict(headers or {})

    async def aclose(self) -> None:
        """Closes the HTTP client when owned by this transport."""
        if self._own:
            await self._client.aclose()

    async def request(
        self,
        *,
        operation: str,
        method: str,
        path: str,
        query: Optional[Mapping[str, Any]] = None,
        body: Any = None,
        mutation: bool = False,
        expect_empty: bool = False,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
        max_retries: Optional[int] = None,
    ) -> Any:
        url = self.base_url + path
        request_id = _core.new_id()
        h: Dict[str, str] = dict(self._headers)
        h["Authorization"] = f"Bearer {self._api_key}"
        h["X-Request-Id"] = request_id
        h["User-Agent"] = _platform_core.PLATFORM_USER_AGENT
        h["Accept"] = "application/json"
        upper_method = method.upper()
        caller_idem = idempotency_key.strip() if isinstance(idempotency_key, str) and idempotency_key.strip() else None
        is_post = upper_method == "POST"
        auto_idem_post = is_post and _platform_core.is_guaranteed_idempotent_post_path(path)
        can_retry = True
        if is_post:
            if caller_idem is not None:
                h["Idempotency-Key"] = caller_idem
            elif auto_idem_post:
                h["Idempotency-Key"] = _core.new_id()
            else:
                can_retry = False
        elif caller_idem is not None:
            h["Idempotency-Key"] = caller_idem
        content: Optional[bytes] = None
        if body is not None:
            content = json.dumps(body, separators=(",", ":"), ensure_ascii=False).encode()
            h["Content-Type"] = "application/json"
        h.update(headers or {})
        retries = max(0, self.max_retries if max_retries is None else max_retries) if can_retry else 0
        limit = httpx.Timeout(self.timeout if timeout is None else timeout)
        q = _core.params(query)
        attempt = 0
        while True:
            attempt += 1
            req = self._client.build_request(method, url, params=q, headers=h, content=content, timeout=limit)
            try:
                resp = await self._client.send(req, stream=True)
            except httpx.TransportError as e:
                timed_out = isinstance(e, httpx.TimeoutException)
                failure = PlatformConnectionError(
                    f"{operation}: no answer within {limit.read} s" if timed_out else f"{operation}: {e or type(e).__name__}",
                    request_id=request_id,
                    attempts=attempt,
                    timed_out=timed_out,
                )
                if attempt > retries:
                    raise failure from e
                await sleep(_core.backoff(attempt))
                continue
            try:
                raw = await resp.aread()
            except httpx.TransportError as e:
                await resp.aclose()
                if not resp.is_success:
                    raw = b""
                else:
                    timed_out = isinstance(e, httpx.TimeoutException)
                    failure = PlatformConnectionError(
                        f"{operation}: the answer did not arrive within {limit.read} s"
                        if timed_out
                        else f"{operation}: the answer was cut: {e}",
                        request_id=request_id,
                        attempts=attempt,
                        timed_out=timed_out,
                    )
                    if attempt > retries:
                        raise failure from e
                    await sleep(_core.backoff(attempt))
                    continue
            finally:
                await resp.aclose()
            if resp.is_success:
                if expect_empty or resp.status_code == 204 or not raw.strip():
                    return None
                try:
                    return json.loads(raw)
                except ValueError:
                    raise _platform_core.unexpected_platform_error(resp, request_id, attempt, raw) from None
            error = _platform_core.decode_platform_error(resp, request_id, attempt, raw)
            wait = _platform_core.platform_retry_wait(resp, error, attempt)
            if attempt > retries or wait is None:
                raise error
            await sleep(wait)


# --- Projects ---------------------------------------------------------------


class AsyncProjectsClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list(self, *, timeout: Optional[float] = None, headers: Optional[Mapping[str, str]] = None) -> List[Project]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="projects.list",
                method="GET",
                path="/v1/projects",
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(List[Project], res.get("projects") or [])

    async def get(
        self,
        project_id: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> Project:
        return cast(
            Project,
            await self._t.request(
                operation="projects.get",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}",
                timeout=timeout,
                headers=headers,
            ),
        )

    async def create(
        self,
        req: CreateProjectRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> Project:
        return cast(
            Project,
            await self._t.request(
                operation="projects.create",
                method="POST",
                path="/v1/projects",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def update(
        self,
        project_id: str,
        req: UpdateProjectRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> Project:
        return cast(
            Project,
            await self._t.request(
                operation="projects.update",
                method="PATCH",
                path=f"/v1/projects/{quote_segment(project_id)}",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )


# --- Environments & Promotions (Track 3E) -----------------------------------


class AsyncEnvironmentsClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list(
        self,
        project_id: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> List[ProjectEnvironment]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.list",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/environments",
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(List[ProjectEnvironment], res.get("environments") or [])

    async def get(
        self,
        project_id: str,
        env: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> EnvironmentDetail:
        return cast(
            EnvironmentDetail,
            await self._t.request(
                operation="environments.get",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/environments/{quote_segment(env)}",
                timeout=timeout,
                headers=headers,
            ),
        )

    async def create(
        self,
        project_id: str,
        req: CreateEnvironmentRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> ProjectEnvironment:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.create",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/environments",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(ProjectEnvironment, res["environment"])

    async def update(
        self,
        project_id: str,
        env: str,
        req: UpdateEnvironmentRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> ProjectEnvironment:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.update",
                method="PATCH",
                path=f"/v1/projects/{quote_segment(project_id)}/environments/{quote_segment(env)}",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(ProjectEnvironment, res["environment"])

    async def delete(
        self,
        project_id: str,
        env: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> DeleteEnvironmentResult:
        return cast(
            DeleteEnvironmentResult,
            await self._t.request(
                operation="environments.delete",
                method="DELETE",
                path=f"/v1/projects/{quote_segment(project_id)}/environments/{quote_segment(env)}",
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def promote(
        self,
        project_id: str,
        target_env: str,
        req: PromoteEnvironmentRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PromoteEnvironmentResult:
        return cast(
            PromoteEnvironmentResult,
            await self._t.request(
                operation="environments.promote",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/environments/{quote_segment(target_env)}/promote",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def list_promotions(
        self,
        project_id: str,
        env: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> List[EnvironmentPromotion]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.list_promotions",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/environments/{quote_segment(env)}/promotions",
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(List[EnvironmentPromotion], res.get("promotions") or [])

    async def approve_promotion(
        self,
        project_id: str,
        target_env: str,
        promotion_id: str,
        req: Optional[DecidePromotionRequest] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> EnvironmentPromotion:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.approve_promotion",
                method="POST",
                path=(
                    f"/v1/projects/{quote_segment(project_id)}/environments/"
                    f"{quote_segment(target_env)}/promotions/{quote_segment(promotion_id)}/approve"
                ),
                body=dict(req or {}),
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(EnvironmentPromotion, res["promotion"])

    async def reject_promotion(
        self,
        project_id: str,
        target_env: str,
        promotion_id: str,
        req: Optional[DecidePromotionRequest] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> EnvironmentPromotion:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="environments.reject_promotion",
                method="POST",
                path=(
                    f"/v1/projects/{quote_segment(project_id)}/environments/"
                    f"{quote_segment(target_env)}/promotions/{quote_segment(promotion_id)}/reject"
                ),
                body=dict(req or {}),
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(EnvironmentPromotion, res["promotion"])


# --- Platform Services ------------------------------------------------------


class AsyncPlatformServicesClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list(
        self,
        project_id: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> List[PlatformService]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="services.list",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/services",
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(List[PlatformService], res.get("services") or [])

    async def get(
        self,
        project_id: str,
        service_id: str,
        *,
        live: bool = False,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.get",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}",
                query={"live": "1"} if live else None,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def create(
        self,
        project_id: str,
        req: CreatePlatformServiceRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.create",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def delete(
        self,
        project_id: str,
        service_id: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.delete",
                method="DELETE",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}",
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def rotate(
        self,
        project_id: str,
        service_id: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.rotate",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/rotate",
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def suspend(
        self,
        project_id: str,
        service_id: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.suspend",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/suspend",
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def unsuspend(
        self,
        project_id: str,
        service_id: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> PlatformService:
        return cast(
            PlatformService,
            await self._t.request(
                operation="services.unsuspend",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/unsuspend",
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def credential(
        self,
        project_id: str,
        service_id: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceCredential:
        return cast(
            ServiceCredential,
            await self._t.request(
                operation="services.credential",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/credential",
                timeout=timeout,
                headers=headers,
            ),
        )

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> ServiceActionResult:
        return cast(
            ServiceActionResult,
            await self._t.request(
                operation=f"services.action:{action}",
                method="POST",
                path=(
                    f"/v1/projects/{quote_segment(project_id)}/services/"
                    f"{quote_segment(service_id)}/actions/{quote_segment(action)}"
                ),
                body=dict(body) if body is not None else {},
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def wait_ready(
        self,
        project_id: str,
        service_id: str,
        *,
        timeout: float = 300.0,
        poll_interval: float = 0.5,
    ) -> PlatformService:
        """Polls ``services.get`` until the service reaches ``ready``, or raises ``PlatformError`` on terminal failure/timeout."""
        began = time.monotonic()
        interval = poll_interval
        while True:
            svc = await self.get(project_id, service_id)
            status = svc["status"]
            if status == "ready":
                return svc
            if status in ("error", "deleted"):
                err_msg = svc.get("error") or f"service {svc['id']} ({svc['type']}) entered terminal state {status}"
                raise PlatformError(
                    status=409,
                    code=f"service_{status}",
                    title=f"service {svc['id']} entered terminal state {status}",
                    detail=err_msg,
                )
            left = timeout - (time.monotonic() - began)
            if left <= 0:
                raise PlatformError(
                    status=504,
                    code="service_wait_timeout",
                    title=f"service {svc['id']} was still {status} after {round(timeout)} s",
                    retryable=True,
                )
            await sleep(min(interval, left))
            interval = min(interval * 1.5, 5.0)


# --- 8-Service Helpers ------------------------------------------------------


class AsyncPostgresClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def list_backups(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_backups", {})

    async def backup_now(
        self,
        project_id: str,
        service_id: str,
        req: Optional[PostgresBackupRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "backup_now", dict(req or {}))

    async def list_branches(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_branches", {})

    async def create_branch(
        self,
        project_id: str,
        service_id: str,
        req: PostgresCreateBranchRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_branch", dict(req))

    async def delete_branch(
        self,
        project_id: str,
        service_id: str,
        branch: Union[str, PostgresDeleteBranchRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"name": branch} if isinstance(branch, str) else dict(branch)
        return await self._s.action(project_id, service_id, "delete_branch", body)

    async def list_allowlist(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_ip_allowlist", {})

    async def add_ip(
        self,
        project_id: str,
        service_id: str,
        req: PostgresAddIpRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "add_ip", dict(req))

    async def remove_ip(
        self,
        project_id: str,
        service_id: str,
        ip: Union[str, PostgresRemoveIpRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"ip_address": ip} if isinstance(ip, str) else dict(ip)
        return await self._s.action(project_id, service_id, "remove_ip", body)

    async def cdc_status(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "cdc_status", {})

    async def cdc_logical_enable(
        self,
        project_id: str,
        service_id: str,
        req: PostgresCdcLogicalEnableRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "cdc_logical_enable", dict(req))

    async def cdc_configure_publication(
        self,
        project_id: str,
        service_id: str,
        req: PostgresCdcConfigurePublicationRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "cdc_configure_publication", dict(req))

    async def cdc_drop_slot(
        self,
        project_id: str,
        service_id: str,
        slot: Union[str, PostgresCdcDropSlotRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"slot_name": slot} if isinstance(slot, str) else dict(slot)
        return await self._s.action(project_id, service_id, "cdc_drop_slot", body)

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncObjectsClient:
    def __init__(self, transport: AsyncPlatformTransport, services: AsyncPlatformServicesClient) -> None:
        self._t = transport
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def list_buckets(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_buckets", {})

    async def create_bucket(
        self,
        project_id: str,
        service_id: str,
        name: Union[str, ObjectsCreateBucketRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"name": name} if isinstance(name, str) else dict(name)
        return await self._s.action(project_id, service_id, "create_bucket", body)

    async def delete_bucket(
        self,
        project_id: str,
        service_id: str,
        bucket: Union[str, ObjectsBucketRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"bucket": bucket} if isinstance(bucket, str) else dict(bucket)
        return await self._s.action(project_id, service_id, "delete_bucket", body)

    async def list_objects(
        self,
        project_id: str,
        service_id: str,
        req: ObjectsListObjectsRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_objects", dict(req))

    async def prepare_upload(
        self,
        project_id: str,
        service_id: str,
        req: ObjectsPrepareUploadRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "prepare_object_upload", dict(req))

    async def prepare_download(
        self,
        project_id: str,
        service_id: str,
        req: ObjectsPrepareDownloadRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "prepare_object_download", dict(req))

    async def list_sts_rules(self, project_id: str, service_id: str) -> List[ObjectsStsRule]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="objects.list_sts_rules",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/sts-rules",
            ),
        )
        return cast(List[ObjectsStsRule], res.get("rules") or [])

    async def create_sts_rule(
        self,
        project_id: str,
        service_id: str,
        req: CreateObjectsStsRuleRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> ObjectsStsRule:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="objects.create_sts_rule",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/sts-rules",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )
        return cast(ObjectsStsRule, res["rule"])

    async def delete_sts_rule(
        self,
        project_id: str,
        service_id: str,
        rule_id: str,
        *,
        idempotency_key: Optional[str] = None,
    ) -> None:
        await self._t.request(
            operation="objects.delete_sts_rule",
            method="DELETE",
            path=(
                f"/v1/projects/{quote_segment(project_id)}/services/"
                f"{quote_segment(service_id)}/sts-rules/{quote_segment(rule_id)}"
            ),
            mutation=True,
            expect_empty=True,
            idempotency_key=idempotency_key,
        )

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncAuthClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def get_usage(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_usage", {})

    async def list_users(
        self,
        project_id: str,
        service_id: str,
        req: Optional[AuthListUsersRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_users", dict(req or {}))

    async def create_user(
        self,
        project_id: str,
        service_id: str,
        req: AuthCreateUserRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_user", dict(req))

    async def ban_user(
        self,
        project_id: str,
        service_id: str,
        user: Union[str, AuthBanUserRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"user_id": user} if isinstance(user, str) else {"user_id": user["user_id"]}
        return await self._s.action(project_id, service_id, "ban_user", body)

    async def unban_user(
        self,
        project_id: str,
        service_id: str,
        user_id: Union[str, AuthUnbanUserRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"user_id": user_id} if isinstance(user_id, str) else dict(user_id)
        return await self._s.action(project_id, service_id, "unban_user", body)

    async def list_sessions(
        self,
        project_id: str,
        service_id: str,
        req: Optional[AuthListSessionsRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_sessions", dict(req or {}))

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncCacheClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def get_config(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_config", {})

    async def get_metrics(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_metrics", {})

    async def flush(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "flush_cache", {"confirm": True})

    async def list_snapshots(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_snapshots", {})

    async def create_snapshot(
        self,
        project_id: str,
        service_id: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_snapshot", body or {})

    async def restore_snapshot(
        self,
        project_id: str,
        service_id: str,
        snapshot: Union[str, CacheRestoreSnapshotRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = (
            {"snapshot_id": snapshot, "confirm": True}
            if isinstance(snapshot, str)
            else {"snapshot_id": snapshot["snapshot_id"], "confirm": snapshot.get("confirm", True)}
        )
        return await self._s.action(project_id, service_id, "restore_snapshot", body)

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncSearchClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def list_indexes(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_indexes", {})

    async def create_index(
        self,
        project_id: str,
        service_id: str,
        req: SearchCreateIndexRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_index", dict(req))

    async def delete_index(
        self,
        project_id: str,
        service_id: str,
        name: Union[str, SearchDeleteIndexRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"name": name} if isinstance(name, str) else dict(name)
        return await self._s.action(project_id, service_id, "delete_index", body)

    async def query(
        self,
        project_id: str,
        service_id: str,
        req: SearchQueryRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "query", dict(req))

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncSecretsClient:
    def __init__(self, transport: AsyncPlatformTransport, services: AsyncPlatformServicesClient) -> None:
        self._t = transport
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def list_namespaces(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_namespaces", {})

    async def list_secrets(
        self,
        project_id: str,
        service_id: str,
        req: Optional[SecretsListRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_secrets", dict(req or {}))

    async def put_secret(
        self,
        project_id: str,
        service_id: str,
        req: SecretsPutRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "put_secret", dict(req))

    async def reveal_secret(
        self,
        project_id: str,
        service_id: str,
        req: SecretsRevealRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "reveal_secret", dict(req))

    async def delete_secret(
        self,
        project_id: str,
        service_id: str,
        req: SecretsDeleteRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "delete_secret", dict(req))

    async def list_sinks(self, project_id: str) -> List[SecretSink]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="secrets.list_sinks",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/secret-sinks",
            ),
        )
        return cast(List[SecretSink], res.get("sinks") or [])

    async def list_exports(self, project_id: str) -> List[SecretExport]:
        """Lists cross-product secret exports via ``GET /v1/projects/{id}/secret-exports``."""
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="secrets.list_exports",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/secret-exports",
            ),
        )
        return cast(List[SecretExport], res.get("exports") or [])

    async def create_export(
        self,
        project_id: str,
        req: CreateSecretExportRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> SecretExport:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="secrets.create_export",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/secret-exports",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )
        return cast(SecretExport, res["export"])

    async def get_export(self, project_id: str, export_id: str) -> SecretExport:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="secrets.get_export",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/secret-exports/{quote_segment(export_id)}",
            ),
        )
        return cast(SecretExport, res["export"])

    async def retry_export(
        self,
        project_id: str,
        export_id: str,
        *,
        idempotency_key: Optional[str] = None,
    ) -> SecretExport:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="secrets.retry_export",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/secret-exports/{quote_segment(export_id)}/retry",
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )
        return cast(SecretExport, res["export"])

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncRealtimeClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def get_usage(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_usage", {})

    async def list_namespaces(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_namespaces", {})

    async def create_namespace(
        self,
        project_id: str,
        service_id: str,
        req: RealtimeCreateNamespaceRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_namespace", dict(req))

    async def delete_namespace(
        self,
        project_id: str,
        service_id: str,
        name: Union[str, RealtimeDeleteNamespaceRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"name": name} if isinstance(name, str) else dict(name)
        return await self._s.action(project_id, service_id, "delete_namespace", body)

    async def list_channels(
        self,
        project_id: str,
        service_id: str,
        req: Optional[RealtimeListChannelsRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_channels", dict(req or {}))

    async def get_presence(
        self,
        project_id: str,
        service_id: str,
        channel: Union[str, RealtimeGetPresenceRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"channel": channel} if isinstance(channel, str) else dict(channel)
        return await self._s.action(project_id, service_id, "get_presence", body)

    async def publish(
        self,
        project_id: str,
        service_id: str,
        req: RealtimePublishRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "publish_message", dict(req))

    async def mint_test_token(
        self,
        project_id: str,
        service_id: str,
        req: Optional[RealtimeMintTestTokenRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "mint_test_token", dict(req or {}))

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncMailClient:
    def __init__(self, transport: AsyncPlatformTransport, services: AsyncPlatformServicesClient) -> None:
        self._t = transport
        self._s = services

    async def get_usage(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_usage", {})

    async def list_domains(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_domains", {})

    async def add_domain(
        self,
        project_id: str,
        service_id: str,
        domain: Union[str, MailDomainRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"domain": domain} if isinstance(domain, str) else dict(domain)
        return await self._s.action(project_id, service_id, "add_domain", body)

    async def remove_domain(
        self,
        project_id: str,
        service_id: str,
        domain: Union[str, MailDomainRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"domain": domain} if isinstance(domain, str) else dict(domain)
        return await self._s.action(project_id, service_id, "remove_domain", body)

    async def send(
        self,
        project_id: str,
        service_id: str,
        req: MailSendPayload,
        *,
        idempotency_key: Optional[str] = None,
    ) -> MailSendResult:
        return cast(
            MailSendResult,
            await self._t.request(
                operation="mail.send",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/mail/send",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def send_batch(
        self,
        project_id: str,
        service_id: str,
        req: MailSendBatchRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> MailSendBatchResult:
        return cast(
            MailSendBatchResult,
            await self._t.request(
                operation="mail.send_batch",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/services/{quote_segment(service_id)}/mail/send/batch",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


class AsyncMessagingClient:
    def __init__(self, services: AsyncPlatformServicesClient) -> None:
        self._s = services

    async def health(self, project_id: str, service_id: str) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "service_health", {})

    async def get_usage(
        self,
        project_id: str,
        service_id: str,
        req: Optional[MessagingGetUsageRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "get_usage", dict(req or {}))

    async def list_topics(
        self,
        project_id: str,
        service_id: str,
        req: Optional[MessagingListTopicsRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_topics", dict(req or {}))

    async def create_topic(
        self,
        project_id: str,
        service_id: str,
        req: MessagingCreateTopicRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_topic", dict(req))

    async def update_topic(
        self,
        project_id: str,
        service_id: str,
        req: MessagingUpdateTopicRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "update_topic", dict(req))

    async def delete_topic(
        self,
        project_id: str,
        service_id: str,
        topic: Union[str, MessagingDeleteTopicRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"topic_id": topic} if isinstance(topic, str) else dict(topic)
        return await self._s.action(project_id, service_id, "delete_topic", body)

    async def list_subscriptions(
        self,
        project_id: str,
        service_id: str,
        topic: Union[str, MessagingListSubscriptionsRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"topic_id": topic} if isinstance(topic, str) else dict(topic)
        return await self._s.action(project_id, service_id, "list_subscriptions", body)

    async def create_subscription(
        self,
        project_id: str,
        service_id: str,
        req: MessagingCreateSubscriptionRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_subscription", dict(req))

    async def delete_subscription(
        self,
        project_id: str,
        service_id: str,
        subscription: Union[str, MessagingDeleteSubscriptionRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"subscription_id": subscription} if isinstance(subscription, str) else dict(subscription)
        return await self._s.action(project_id, service_id, "delete_subscription", body)

    async def publish(
        self,
        project_id: str,
        service_id: str,
        req: MessagingPublishRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "publish_message", dict(req))

    async def list_deliveries(
        self,
        project_id: str,
        service_id: str,
        req: Optional[MessagingListDeliveriesRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_deliveries", dict(req or {}))

    async def list_dead_letters(
        self,
        project_id: str,
        service_id: str,
        req: Optional[MessagingListDeadLettersRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_dead_letters", dict(req or {}))

    async def redrive_dead_letters(
        self,
        project_id: str,
        service_id: str,
        req: Union[str, MessagingRedriveDeadLettersRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"subscription_id": req} if isinstance(req, str) else dict(req)
        return await self._s.action(project_id, service_id, "redrive_dead_letters", body)

    async def list_https_keys(
        self,
        project_id: str,
        service_id: str,
        req: Optional[MessagingListHttpsKeysRequest] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "list_https_keys", dict(req or {}))

    async def create_https_key(
        self,
        project_id: str,
        service_id: str,
        req: MessagingCreateHttpsKeyRequest,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, "create_https_key", dict(req))

    async def revoke_https_key(
        self,
        project_id: str,
        service_id: str,
        key: Union[str, MessagingRevokeHttpsKeyRequest],
    ) -> ServiceActionResult:
        body: Mapping[str, Any] = {"key_id": key} if isinstance(key, str) else dict(key)
        return await self._s.action(project_id, service_id, "revoke_https_key", body)

    async def action(
        self,
        project_id: str,
        service_id: str,
        action: str,
        body: Optional[Mapping[str, Any]] = None,
    ) -> ServiceActionResult:
        return await self._s.action(project_id, service_id, action, body)


# --- CDC Streams (Track 4B.4) -----------------------------------------------


class AsyncCdcStreamsClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list(
        self,
        project_id: str,
        *,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> List[CdcStream]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="cdc_streams.list",
                method="GET",
                path=f"/v1/projects/{quote_segment(project_id)}/cdc-streams",
                timeout=timeout,
                headers=headers,
            ),
        )
        return cast(List[CdcStream], res.get("streams") or [])

    async def create(
        self,
        project_id: str,
        req: CreateCdcStreamRequest,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> CdcStream:
        return cast(
            CdcStream,
            await self._t.request(
                operation="cdc_streams.create",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/cdc-streams",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
                timeout=timeout,
                headers=headers,
            ),
        )

    async def delete(
        self,
        project_id: str,
        stream_id: str,
        *,
        idempotency_key: Optional[str] = None,
        timeout: Optional[float] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        await self._t.request(
            operation="cdc_streams.delete",
            method="DELETE",
            path=f"/v1/projects/{quote_segment(project_id)}/cdc-streams/{quote_segment(stream_id)}",
            mutation=True,
            expect_empty=True,
            idempotency_key=idempotency_key,
            timeout=timeout,
            headers=headers,
        )


# --- DNS --------------------------------------------------------------------


class AsyncDnsClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list_zones(self, *, org_id: Optional[str] = None) -> List[DnsZone]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="dns.list_zones",
                method="GET",
                path="/v1/dns/zones",
                query={"org_id": org_id} if org_id else None,
            ),
        )
        return cast(List[DnsZone], res.get("zones") or [])

    async def get_zone(self, zone_id: str, *, org_id: Optional[str] = None) -> DnsZone:
        return cast(
            DnsZone,
            await self._t.request(
                operation="dns.get_zone",
                method="GET",
                path=f"/v1/dns/zones/{quote_segment(zone_id)}",
                query={"org_id": org_id} if org_id else None,
            ),
        )

    async def create_zone(
        self,
        req: CreateDnsZoneRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> DnsZone:
        return cast(
            DnsZone,
            await self._t.request(
                operation="dns.create_zone",
                method="POST",
                path="/v1/dns/zones",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def delete_zone(
        self,
        zone_id: str,
        *,
        org_id: Optional[str] = None,
        force: bool = False,
        idempotency_key: Optional[str] = None,
    ) -> DeleteDnsZoneResult:
        return cast(
            DeleteDnsZoneResult,
            await self._t.request(
                operation="dns.delete_zone",
                method="DELETE",
                path=f"/v1/dns/zones/{quote_segment(zone_id)}",
                query={"org_id": org_id, "force": "true" if force else None},
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def list_records(self, zone_id: str, *, org_id: Optional[str] = None) -> List[DnsRecord]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="dns.list_records",
                method="GET",
                path=f"/v1/dns/zones/{quote_segment(zone_id)}/records",
                query={"org_id": org_id} if org_id else None,
            ),
        )
        return cast(List[DnsRecord], res.get("records") or [])

    async def upsert_record(
        self,
        zone_id: str,
        req: UpsertDnsRecordRequest,
        *,
        org_id: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> DnsRecord:
        return cast(
            DnsRecord,
            await self._t.request(
                operation="dns.upsert_record",
                method="POST",
                path=f"/v1/dns/zones/{quote_segment(zone_id)}/records",
                query={"org_id": org_id} if org_id else None,
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def delete_record(
        self,
        zone_id: str,
        record_id: str,
        *,
        org_id: Optional[str] = None,
        force: bool = False,
        idempotency_key: Optional[str] = None,
    ) -> DeleteDnsRecordResult:
        return cast(
            DeleteDnsRecordResult,
            await self._t.request(
                operation="dns.delete_record",
                method="DELETE",
                path=f"/v1/dns/zones/{quote_segment(zone_id)}/records/{quote_segment(record_id)}",
                query={"org_id": org_id, "force": "true" if force else None},
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )


# --- API Keys ---------------------------------------------------------------


class AsyncApiKeysClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def list(
        self,
        *,
        project_id: Optional[str] = None,
        service_id: Optional[str] = None,
        environment_id: Optional[str] = None,
    ) -> List[ApiKey]:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="api_keys.list",
                method="GET",
                path="/v1/api-keys",
                query={
                    "project_id": project_id,
                    "service_id": service_id,
                    "environment_id": environment_id,
                },
            ),
        )
        return cast(List[ApiKey], res.get("keys") or [])

    async def create(
        self,
        req: CreateApiKeyRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> CreateApiKeyResult:
        return cast(
            CreateApiKeyResult,
            await self._t.request(
                operation="api_keys.create",
                method="POST",
                path="/v1/api-keys",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def update(
        self,
        key_id: str,
        req: UpdateApiKeyRequest,
        *,
        idempotency_key: Optional[str] = None,
    ) -> ApiKey:
        res = cast(
            Dict[str, Any],
            await self._t.request(
                operation="api_keys.update",
                method="PATCH",
                path=f"/v1/api-keys/{quote_segment(key_id)}",
                body=req,
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )
        return cast(ApiKey, res["key"])

    async def revoke(
        self,
        key_id: str,
        *,
        org_id: Optional[str] = None,
        reason: Optional[str] = None,
        idempotency_key: Optional[str] = None,
    ) -> None:
        await self._t.request(
            operation="api_keys.revoke",
            method="DELETE",
            path=f"/v1/api-keys/{quote_segment(key_id)}",
            query={"org_id": org_id, "reason": reason},
            mutation=True,
            expect_empty=True,
            idempotency_key=idempotency_key,
        )


# --- CloudShell (Track 3D) --------------------------------------------------


class AsyncCloudShellClient:
    def __init__(self, transport: AsyncPlatformTransport) -> None:
        self._t = transport

    async def create_session(
        self,
        project_id: str,
        req: Optional[CreateCloudShellSessionRequest] = None,
        *,
        idempotency_key: Optional[str] = None,
    ) -> CloudShellSession:
        return cast(
            CloudShellSession,
            await self._t.request(
                operation="cloudshell.create_session",
                method="POST",
                path=f"/v1/projects/{quote_segment(project_id)}/cloudshell/sessions",
                body=dict(req or {}),
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )

    async def close_session(
        self,
        project_id: str,
        session_id: str,
        *,
        idempotency_key: Optional[str] = None,
    ) -> CloseCloudShellSessionResult:
        return cast(
            CloseCloudShellSessionResult,
            await self._t.request(
                operation="cloudshell.close_session",
                method="DELETE",
                path=f"/v1/projects/{quote_segment(project_id)}/cloudshell/sessions/{quote_segment(session_id)}",
                mutation=True,
                idempotency_key=idempotency_key,
            ),
        )


# --- Platform & Unified Impulse Clients -------------------------------------


class AsyncPlatform:
    """The Impulse Platform v1 API client."""

    def __init__(
        self,
        *,
        api_key: Optional[str] = None,
        base_url: Optional[str] = None,
        timeout: float = _core.DEFAULT_TIMEOUT,
        max_retries: int = _core.DEFAULT_MAX_RETRIES,
        http_client: Optional[httpx.AsyncClient] = None,
        headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        self._transport = AsyncPlatformTransport(
            api_key=api_key,
            base_url=base_url,
            timeout=timeout,
            max_retries=max_retries,
            http_client=http_client,
            headers=headers,
        )
        self.projects = AsyncProjectsClient(self._transport)
        self.environments = AsyncEnvironmentsClient(self._transport)
        self.services = AsyncPlatformServicesClient(self._transport)
        self.postgres = AsyncPostgresClient(self.services)
        self.objects = AsyncObjectsClient(self._transport, self.services)
        self.auth = AsyncAuthClient(self.services)
        self.cache = AsyncCacheClient(self.services)
        self.search = AsyncSearchClient(self.services)
        self.secrets = AsyncSecretsClient(self._transport, self.services)
        self.realtime = AsyncRealtimeClient(self.services)
        self.messaging = AsyncMessagingClient(self.services)
        self.cdc_streams = AsyncCdcStreamsClient(self._transport)
        self.mail = AsyncMailClient(self._transport, self.services)
        self.dns = AsyncDnsClient(self._transport)
        self.api_keys = AsyncApiKeysClient(self._transport)
        self.cloudshell = AsyncCloudShellClient(self._transport)

    async def aclose(self) -> None:
        await self._transport.aclose()

    async def __aenter__(self) -> AsyncPlatform:
        return self

    async def __aexit__(self, *exc: object) -> None:
        await self.aclose()


AsyncImpulsePlatform = AsyncPlatform


class AsyncImpulse:
    """Unified Impulse client combining Platform (``platform``) with optional Compute (``compute``)."""

    def __init__(
        self,
        *,
        platform_api_key: Optional[str] = None,
        platform_base_url: Optional[str] = None,
        compute_api_key: Optional[str] = None,
        compute_base_url: Optional[str] = None,
        timeout: float = _core.DEFAULT_TIMEOUT,
        max_retries: int = _core.DEFAULT_MAX_RETRIES,
        http_client: Optional[httpx.AsyncClient] = None,
        platform_http_client: Optional[httpx.AsyncClient] = None,
        compute_http_client: Optional[httpx.AsyncClient] = None,
        headers: Optional[Mapping[str, str]] = None,
        platform_headers: Optional[Mapping[str, str]] = None,
        compute_headers: Optional[Mapping[str, str]] = None,
    ) -> None:
        p_headers: Dict[str, str] = {**(headers or {}), **(platform_headers or {})}
        self.platform = AsyncPlatform(
            api_key=platform_api_key,
            base_url=platform_base_url,
            timeout=timeout,
            max_retries=max_retries,
            http_client=platform_http_client if platform_http_client is not None else http_client,
            headers=p_headers,
        )
        resolved_compute_key = compute_api_key if compute_api_key is not None else os.environ.get("COMPUTE_API_KEY")
        self.compute: Optional[AsyncCompute] = None
        if resolved_compute_key:
            c_headers: Dict[str, str] = {**(headers or {}), **(compute_headers or {})}
            self.compute = AsyncCompute(
                api_key=resolved_compute_key,
                base_url=compute_base_url,
                timeout=timeout,
                max_retries=max_retries,
                http_client=compute_http_client if compute_http_client is not None else http_client,
                headers=c_headers,
            )

    async def aclose(self) -> None:
        await self.platform.aclose()
        if self.compute is not None:
            await self.compute.aclose()

    async def __aenter__(self) -> AsyncImpulse:
        return self

    async def __aexit__(self, *exc: object) -> None:
        await self.aclose()


__all__ = [
    "DEFAULT_PLATFORM_BASE_URL",
    "AsyncApiKeysClient",
    "AsyncAuthClient",
    "AsyncCacheClient",
    "AsyncCdcStreamsClient",
    "AsyncCloudShellClient",
    "AsyncDnsClient",
    "AsyncEnvironmentsClient",
    "AsyncImpulse",
    "AsyncImpulsePlatform",
    "AsyncMailClient",
    "AsyncMessagingClient",
    "AsyncObjectsClient",
    "AsyncPlatform",
    "AsyncPlatformServicesClient",
    "AsyncPlatformTransport",
    "AsyncPostgresClient",
    "AsyncProjectsClient",
    "AsyncRealtimeClient",
    "AsyncSearchClient",
    "AsyncSecretsClient",
]
