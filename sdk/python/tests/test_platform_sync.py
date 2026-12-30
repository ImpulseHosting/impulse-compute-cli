"""The sync Platform client and unified Impulse facade tests.

Made from test_platform_async.py by scripts/unasync.py: edit that file, then run it.
"""

from __future__ import annotations

from typing import Any, Dict, List, Optional

import httpx
import pytest

from impulse_compute import (
    DEFAULT_PLATFORM_BASE_URL,
    Impulse,
    ImpulsePlatform,
    Platform,
    ImpulseComputeError,
    PlatformConnectionError,
    PlatformError,
    __version__,
    check_platform_base_url,
)

from .support import SANDBOX, Script, empty, json_answer, problem, scripted

BASE = "https://api.impulse.test"
PROJ = "11111111-1111-1111-1111-111111111111"
SVC = "22222222-2222-2222-2222-222222222222"
ENV_ID = "33333333-3333-3333-3333-333333333333"

SAMPLE_PROJECT: Dict[str, Any] = {
    "id": PROJ,
    "org_id": "org_1",
    "name": "Acme App",
    "slug": "acme-app",
    "status": "active",
}

SAMPLE_ENV: Dict[str, Any] = {
    "id": ENV_ID,
    "org_id": "org_1",
    "project_id": PROJ,
    "slug": "staging",
    "kind": "staging",
    "isolation": "lightweight",
    "status": "ready",
    "require_approval": False,
    "created_at": "2026-12-28T10:00:00Z",
    "updated_at": "2026-12-28T10:00:00Z",
}

SAMPLE_SERVICE: Dict[str, Any] = {
    "id": SVC,
    "project_id": PROJ,
    "type": "postgres",
    "plan": "starter",
    "name": "main-db",
    "status": "ready",
    "endpoint": "pg.impulse.test:5432/main",
    "capabilities": {
        "live": {"enabled": True},
        "reveal_credential": {"enabled": True},
        "rotate_credential": {"enabled": True},
        "suspend": {"enabled": True},
        "unsuspend": {"enabled": False, "reason": "not_suspended"},
        "delete": {"enabled": True},
        "actions": [{"name": "list_branches", "label": "List database branches", "enabled": True, "scopes": ["service:read"]}],
    },
}


def platform_client(script: Script, **options: Any) -> Platform:
    client = httpx.Client(transport=httpx.MockTransport(script.handler))
    return Platform(api_key="impk_test_secret", base_url=BASE, http_client=client, **options)


def platform_err(
    status: int,
    error: str,
    code: str = "",
    headers: Optional[Dict[str, str]] = None,
) -> httpx.Response:
    body: Dict[str, Any] = {"error": error}
    if code:
        body["code"] = code
    return json_answer(status, body, headers=headers)


def ok_action(action: str, result: Optional[Dict[str, Any]] = None) -> httpx.Response:
    return json_answer(200, {"action": action, "status": "ok", "result": result or {}})


def test_base_url_validation() -> None:
    assert DEFAULT_PLATFORM_BASE_URL == "https://api.impulse.host"
    assert check_platform_base_url("https://api.impulse.host///") == "https://api.impulse.host"
    assert check_platform_base_url("http://localhost:8080/") == "http://localhost:8080"
    assert check_platform_base_url("http://127.0.0.1:8080") == "http://127.0.0.1:8080"
    assert check_platform_base_url("http://[::1]:8080") == "http://[::1]:8080"
    with pytest.raises(ImpulseComputeError, match="plain http"):
        check_platform_base_url("http://api.impulse.host")
    with pytest.raises(ImpulseComputeError, match="must use https"):
        check_platform_base_url("ftp://api.impulse.host")
    with pytest.raises(ImpulseComputeError, match="invalid Platform base URL"):
        check_platform_base_url("not-a-url")


def test_transport_headers_retries_and_idempotency() -> None:
    s = scripted(
        json_answer(200, {"projects": [SAMPLE_PROJECT]}),
        platform_err(429, "rate limited", "rate_limited", {"Retry-After": "0"}),
        httpx.ConnectError("connection reset"),
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
        json_answer(201, SAMPLE_PROJECT),
        # Non-idempotent POST without explicit idempotency_key: NO auto Idempotency-Key and NO retry!
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
        # Guaranteed-idempotent POSTs (/v1/api-keys, /secret-exports, /mail/send non-batch): auto Idempotency-Key + retry!
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
        json_answer(201, {"token": "impk_new", "key": {"key_id": "k1", "org_id": "org_1", "audience": "platform", "scopes": ["project:read"], "created_at": "2026-12-28T10:00:00Z"}}),
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
        json_answer(
            202,
            {
                "export": {
                    "id": "exp_r",
                    "org_id": "org_1",
                    "project_id": PROJ,
                    "source_service_id": SVC,
                    "source_kind": "database_url",
                    "source_generation": 1,
                    "target_service_id": "svc_sec",
                    "destination_path": "app/db",
                    "destination_field": "url",
                    "mode": "create",
                    "state": "pending",
                    "attempt_count": 0,
                    "created_at": "2026-12-28T10:00:00Z",
                    "updated_at": "2026-12-28T10:00:00Z",
                }
            },
        ),
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
        json_answer(202, {"id": "msg_r", "status": "queued"}),
        # /mail/send/batch is NOT guaranteed-idempotent: NO auto Idempotency-Key and NO retry!
        platform_err(503, "temporarily unavailable", headers={"Retry-After": "0"}),
    )
    with platform_client(s, max_retries=3, headers={"X-Impulse-Actor": "ops@acme.test"}) as p:
        projects = p.projects.list()
        assert len(projects) == 1
        created = p.projects.create({"name": "Acme App", "slug": "acme-app"}, idempotency_key="idem-py-1")
        assert created["id"] == PROJ

        with pytest.raises(PlatformError) as non_idem_err:
            p.projects.create({"name": "No Retry"})
        assert non_idem_err.value.status == 503

        key_res = p.api_keys.create({"name": "ci", "scopes": ["project:read"]})
        assert key_res["token"] == "impk_new"
        exp_res = p.secrets.create_export(
            PROJ,
            {
                "source_service_id": SVC,
                "source_kind": "database_url",
                "target_service_id": "svc_sec",
                "destination": {"path": "app/db", "field": "url"},
                "mode": "create",
            },
        )
        assert exp_res["id"] == "exp_r"
        mail_res = p.mail.send(
            PROJ,
            "svc_mail",
            {"from": "hi@mail.acme.test", "to": ["u@example.net"], "subject": "Hi", "text": "Body"},
        )
        assert mail_res.get("id") == "msg_r"

        with pytest.raises(PlatformError) as batch_err:
            p.mail.send_batch(
                PROJ,
                "svc_mail",
                {"messages": [{"from": "hi@mail.acme.test", "to": ["u@example.net"], "subject": "Hi", "text": "Body"}]},
            )
        assert batch_err.value.status == 503

    get_call = s.calls[0]
    assert get_call.method == "GET"
    assert str(get_call.url) == f"{BASE}/v1/projects"
    assert get_call.headers["authorization"] == "Bearer impk_test_secret"
    assert get_call.headers["user-agent"] == f"impulse-platform-python/{__version__}"
    assert get_call.headers["x-impulse-actor"] == "ops@acme.test"
    assert "x-request-id" in get_call.headers
    assert "idempotency-key" not in get_call.headers

    post_calls = s.calls[1:5]
    assert len(post_calls) == 4
    assert {c.headers["idempotency-key"] for c in post_calls} == {"idem-py-1"}
    assert len({c.headers["x-request-id"] for c in post_calls}) == 1
    assert post_calls[0].headers["x-request-id"] != get_call.headers["x-request-id"]

    non_idem_call = s.calls[5]
    assert "idempotency-key" not in non_idem_call.headers
    assert s.calls[6].headers["idempotency-key"] == s.calls[7].headers["idempotency-key"]
    assert s.calls[8].headers["idempotency-key"] == s.calls[9].headers["idempotency-key"]
    assert s.calls[10].headers["idempotency-key"] == s.calls[11].headers["idempotency-key"]
    assert "idempotency-key" not in s.calls[12].headers
    assert s.left() == 0


def test_error_decoding_retry_after_and_connection_errors(monkeypatch: pytest.MonkeyPatch) -> None:
    s1 = scripted(platform_err(403, "key is pinned to another environment", "environment_pinned", {"X-Request-Id": "req_e1"}))
    with pytest.raises(PlatformError) as e1:
        platform_client(s1).projects.update(PROJ, {"name": "X"})
    assert isinstance(e1.value, ImpulseComputeError)
    assert e1.value.status == 403
    assert e1.value.code == "environment_pinned"
    assert e1.value.detail == "key is pinned to another environment"
    assert e1.value.request_id == "req_e1"
    assert e1.value.retryable is False

    s2 = scripted(platform_err(404, "project not found"))
    with pytest.raises(PlatformError) as e2:
        platform_client(s2).projects.get(PROJ)
    assert e2.value.code == "not_found"

    s3 = scripted(problem(429, "quota_exceeded", {"retryable": False, "detail": "quota exceeded"}))
    with pytest.raises(PlatformError) as e3:
        platform_client(s3).projects.create({"name": "X"})
    assert e3.value.code == "quota_exceeded"
    assert len(s3.calls) == 1

    s4 = scripted(platform_err(429, "slow down", "rate_limited", {"Retry-After": "120"}))
    with pytest.raises(PlatformError) as e4:
        platform_client(s4).projects.list()
    assert e4.value.status == 429
    assert len(s4.calls) == 1

    s5 = scripted(httpx.Response(502, content=b"<html>Bad Gateway</html>", headers={"Content-Type": "text/html"}))
    with pytest.raises(PlatformError) as e5:
        platform_client(s5, max_retries=0).projects.list()
    assert e5.value.code == "unexpected_response"
    assert e5.value.retryable is True

    s6 = scripted(httpx.ReadTimeout("timed out"))
    with pytest.raises(PlatformConnectionError) as e6:
        platform_client(s6, max_retries=0).projects.list()
    assert e6.value.timed_out is True

    monkeypatch.delenv("IMPULSE_PLATFORM_API_KEY", raising=False)
    with pytest.raises(ImpulseComputeError, match="IMPULSE_PLATFORM_API_KEY"):
        Platform()
    monkeypatch.setenv("IMPULSE_PLATFORM_API_KEY", "impk_env_key")
    monkeypatch.setenv("IMPULSE_PLATFORM_API_URL", "https://env.impulse.test///")
    s7 = scripted(json_answer(200, {"projects": []}))
    client = httpx.Client(transport=httpx.MockTransport(s7.handler))
    p_env = ImpulsePlatform(http_client=client)
    assert p_env.projects.list() == []
    assert str(s7.calls[0].url) == "https://env.impulse.test/v1/projects"
    assert s7.calls[0].headers["authorization"] == "Bearer impk_env_key"


def test_projects_and_environments_lifecycle() -> None:
    promotion = {
        "id": "prom_1",
        "org_id": "org_1",
        "project_id": PROJ,
        "source_environment_id": ENV_ID,
        "target_environment_id": "prod_env_id",
        "service_name": "web",
        "artifact_ref": "dep_123",
        "status": "pending_approval",
        "requested_by_key": "key_1",
        "requested_by_actor": "alice",
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }
    s = scripted(
        json_answer(200, {"projects": [SAMPLE_PROJECT]}),
        json_answer(200, SAMPLE_PROJECT),
        json_answer(201, SAMPLE_PROJECT),
        json_answer(200, {**SAMPLE_PROJECT, "name": "Renamed"}),
        json_answer(200, {"environments": [SAMPLE_ENV]}),
        json_answer(
            200,
            {
                "environment": SAMPLE_ENV,
                "resources": [
                    {
                        "id": "res_1",
                        "environment_id": ENV_ID,
                        "project_id": PROJ,
                        "source_service_id": SVC,
                        "service_type": "postgres",
                        "mode": "branch",
                        "external_ref": "staging",
                        "status": "ready",
                        "created_at": "2026-12-28T10:00:00Z",
                        "updated_at": "2026-12-28T10:00:00Z",
                    }
                ],
            },
        ),
        json_answer(201, {"environment": {**SAMPLE_ENV, "slug": "pr-42", "kind": "preview", "pr_number": 42}}),
        json_answer(200, {"environment": {**SAMPLE_ENV, "require_approval": True}}),
        json_answer(
            200,
            {
                "dry_run": True,
                "source_environment": SAMPLE_ENV,
                "target_environment": {**SAMPLE_ENV, "slug": "production", "kind": "production", "require_approval": True},
                "diff": {
                    "source_slug": "staging",
                    "target_slug": "production",
                    "source_resource_count": 1,
                    "target_resource_count": 1,
                    "requires_approval": True,
                },
            },
        ),
        json_answer(202, {"promotion": promotion}),
        json_answer(200, {"promotions": [promotion]}),
        json_answer(200, {"promotion": {**promotion, "status": "succeeded", "decided_by_key": "key_2"}}),
        json_answer(200, {"promotion": {**promotion, "status": "rejected", "error_msg": "hold"}}),
        json_answer(202, {"deleted": True, "environment": {**SAMPLE_ENV, "status": "deleting"}}),
    )
    p = platform_client(s)
    assert len(p.projects.list()) == 1
    assert (p.projects.get(PROJ))["slug"] == "acme-app"
    assert (p.projects.create({"name": "Acme App", "slug": "acme-app"}))["id"] == PROJ
    assert (p.projects.update(PROJ, {"name": "Renamed"}))["name"] == "Renamed"

    assert (p.environments.list(PROJ))[0]["slug"] == "staging"
    detail = p.environments.get(PROJ, "staging")
    assert detail["environment"]["id"] == ENV_ID
    assert detail["resources"][0]["mode"] == "branch"

    preview = p.environments.create(
        PROJ,
        {"slug": "pr-42", "kind": "preview", "isolation": "lightweight", "branch_database": True, "ttl_hours": 72, "pr_number": 42},
    )
    assert preview.get("pr_number") == 42
    updated_env = p.environments.update(PROJ, "staging", {"require_approval": True})
    assert updated_env["require_approval"] is True

    dry = p.environments.promote(PROJ, "production", {"source_environment": "staging", "service": "web", "dry_run": True})
    assert dry.get("dry_run") is True
    assert dry["diff"]["requires_approval"] is True

    pending = p.environments.promote(PROJ, "production", {"source_environment": "staging", "deployment_id": "dep_123"})
    assert pending["promotion"]["status"] == "pending_approval"

    assert len(p.environments.list_promotions(PROJ, "production")) == 1
    approved = p.environments.approve_promotion(PROJ, "production", "prom_1", {"message": "LGTM"})
    assert approved["status"] == "succeeded"
    rejected = p.environments.reject_promotion(PROJ, "production", "prom_1", {"reason": "hold"})
    assert rejected["status"] == "rejected"
    deleted = p.environments.delete(PROJ, "pr-42")
    assert deleted["deleted"] is True
    assert s.left() == 0


def test_services_and_wait_ready() -> None:
    s = scripted(
        json_answer(200, {"services": [SAMPLE_SERVICE]}),
        json_answer(200, {**SAMPLE_SERVICE, "live": {"health": "healthy"}}),
        json_answer(202, {**SAMPLE_SERVICE, "status": "provisioning"}),
        json_answer(202, SAMPLE_SERVICE),
        json_answer(202, {**SAMPLE_SERVICE, "status": "suspending"}),
        json_answer(202, {**SAMPLE_SERVICE, "status": "unsuspending"}),
        json_answer(200, {"key": "DATABASE_URL", "value": "postgres://u:p@host/db"}),
        ok_action("list_extensions", {"extensions": ["pgvector"]}),
        json_answer(202, {**SAMPLE_SERVICE, "status": "deleting"}),
    )
    p = platform_client(s)
    assert len(p.services.list(PROJ)) == 1
    live_svc = p.services.get(PROJ, SVC, live=True)
    assert live_svc["live"]["health"] == "healthy"
    assert s.calls[1].url.params["live"] == "1"
    p.services.create(PROJ, {"type": "postgres", "plan": "starter", "name": "main-db"})
    p.services.rotate(PROJ, SVC)
    p.services.suspend(PROJ, SVC)
    p.services.unsuspend(PROJ, SVC)
    cred = p.services.credential(PROJ, SVC)
    assert cred["key"] == "DATABASE_URL"
    act = p.services.action(PROJ, SVC, "list_extensions")
    assert act["result"]["extensions"] == ["pgvector"]
    p.services.delete(PROJ, SVC)
    assert s.left() == 0

    wait_ok = scripted(
        json_answer(200, {**SAMPLE_SERVICE, "status": "provisioning"}),
        json_answer(200, {**SAMPLE_SERVICE, "status": "ready"}),
    )
    ready = platform_client(wait_ok).services.wait_ready(PROJ, SVC, poll_interval=0.001, timeout=5.0)
    assert ready["status"] == "ready"
    assert len(wait_ok.calls) == 2

    wait_err = scripted(json_answer(200, {**SAMPLE_SERVICE, "status": "error", "error": "quota reached"}))
    with pytest.raises(PlatformError) as e_err:
        platform_client(wait_err).services.wait_ready(PROJ, SVC, poll_interval=0.001)
    assert e_err.value.code == "service_error"

    wait_timeout = scripted(
        json_answer(200, {**SAMPLE_SERVICE, "status": "provisioning"}),
        json_answer(200, {**SAMPLE_SERVICE, "status": "provisioning"}),
    )
    with pytest.raises(PlatformError) as e_to:
        platform_client(wait_timeout).services.wait_ready(PROJ, SVC, poll_interval=0.01, timeout=0.0001)
    assert e_to.value.code == "service_wait_timeout"


def test_eight_service_helpers() -> None:
    sts_rule = {
        "id": "rule_1",
        "org_id": "org_1",
        "project_id": PROJ,
        "objects_service_id": SVC,
        "environment_id": ENV_ID,
        "name": "avatars",
        "bucket": "uploads",
        "prefix_template": "env/${env}/${sub}/",
        "access": "read_write",
        "allowed_roles": ["authenticated"],
        "max_ttl_seconds": 900,
        "enabled": True,
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }
    secret_export = {
        "id": "exp_1",
        "org_id": "org_1",
        "project_id": PROJ,
        "source_service_id": SVC,
        "source_kind": "database_url",
        "source_generation": 1,
        "target_service_id": "svc_sec",
        "destination_namespace": "ns_1",
        "destination_path": "staging/app",
        "destination_field": "DATABASE_URL",
        "mode": "create",
        "state": "pending",
        "attempt_count": 0,
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }
    s = scripted(
        # postgres (10)
        ok_action("service_health"),
        ok_action("list_backups"),
        ok_action("backup_now"),
        ok_action("list_branches"),
        ok_action("create_branch"),
        ok_action("delete_branch"),
        ok_action("list_ip_allowlist"),
        ok_action("add_ip"),
        ok_action("remove_ip"),
        ok_action("kill_connections"),
        # objects (11)
        ok_action("service_health"),
        ok_action("list_buckets"),
        ok_action("create_bucket"),
        ok_action("delete_bucket"),
        ok_action("list_objects"),
        ok_action("prepare_object_upload"),
        ok_action("prepare_object_download"),
        json_answer(200, {"rules": [sts_rule]}),
        json_answer(201, {"rule": sts_rule}),
        empty(204),
        ok_action("usage_history"),
        # auth (8)
        ok_action("service_health"),
        ok_action("get_usage"),
        ok_action("list_users"),
        ok_action("create_user"),
        ok_action("ban_user"),
        ok_action("unban_user"),
        ok_action("list_sessions"),
        ok_action("get_role_config"),
        # cache (8)
        ok_action("service_health"),
        ok_action("get_config"),
        ok_action("get_metrics"),
        ok_action("flush_cache", {"flushed": True}),
        ok_action("list_snapshots"),
        ok_action("create_snapshot"),
        ok_action("restore_snapshot"),
        ok_action("list_ip_allowlist"),
        # search (6)
        ok_action("service_health"),
        ok_action("list_indexes"),
        ok_action("create_index"),
        ok_action("delete_index"),
        ok_action("query"),
        ok_action("list_tasks"),
        # secrets (12)
        ok_action("service_health"),
        ok_action("list_namespaces"),
        ok_action("list_secrets"),
        ok_action("put_secret"),
        ok_action("reveal_secret", {"value": "s3cr3t"}),
        ok_action("delete_secret"),
        json_answer(200, {"sinks": [{"target_service_id": "svc_sec", "name": "Vault", "status": "ready", "eligible": True}]}),
        json_answer(200, {"exports": [secret_export]}),
        json_answer(202, {"export": secret_export}),
        json_answer(200, {"export": {**secret_export, "state": "failed"}}),
        json_answer(202, {"export": {**secret_export, "state": "pending", "attempt_count": 1}}),
        ok_action("get_usage"),
        # realtime (10)
        ok_action("service_health"),
        ok_action("get_usage"),
        ok_action("list_namespaces"),
        ok_action("create_namespace"),
        ok_action("delete_namespace"),
        ok_action("list_channels"),
        ok_action("get_presence"),
        ok_action("publish_message", {"published": True}),
        ok_action("mint_test_token", {"token": "jwt_1"}),
        ok_action("get_auth_config"),
        # mail (7)
        ok_action("get_usage"),
        ok_action("list_domains"),
        ok_action("add_domain"),
        ok_action("remove_domain"),
        json_answer(202, {"id": "msg_1", "status": "queued"}),
        json_answer(202, {"ids": ["msg_2"], "status": "queued"}),
        ok_action("list_suppressions"),
    )
    p = platform_client(s)

    p.postgres.health(PROJ, SVC)
    p.postgres.list_backups(PROJ, SVC)
    p.postgres.backup_now(PROJ, SVC, {"label": "pre-release"})
    p.postgres.list_branches(PROJ, SVC)
    p.postgres.create_branch(PROJ, SVC, {"name": "feat-1", "parent_db": "main", "ttl_hours": 48})
    p.postgres.delete_branch(PROJ, SVC, "feat-1")
    p.postgres.list_allowlist(PROJ, SVC)
    p.postgres.add_ip(PROJ, SVC, {"ip_address": "203.0.113.10", "ip_label": "office"})
    p.postgres.remove_ip(PROJ, SVC, "203.0.113.10")
    p.postgres.action(PROJ, SVC, "kill_connections")

    p.objects.health(PROJ, SVC)
    p.objects.list_buckets(PROJ, SVC)
    p.objects.create_bucket(PROJ, SVC, "uploads")
    p.objects.delete_bucket(PROJ, SVC, "old")
    p.objects.list_objects(PROJ, SVC, {"bucket": "uploads", "prefix": "a/", "limit": 25, "continuation_token": "tok_1"})
    p.objects.prepare_upload(PROJ, SVC, {"bucket": "uploads", "object_key": "a/1.png", "expires_in": 300})
    p.objects.prepare_download(PROJ, SVC, {"bucket": "uploads", "object_key": "a/1.png", "expires_in": 120})
    assert (p.objects.list_sts_rules(PROJ, SVC))[0]["id"] == "rule_1"
    created_rule = p.objects.create_sts_rule(
        PROJ,
        SVC,
        {"name": "avatars", "bucket": "uploads", "prefix_template": "env/${env}/${sub}/", "access": "read_write", "environment_id": ENV_ID},
    )
    assert created_rule.get("environment_id") == ENV_ID
    p.objects.delete_sts_rule(PROJ, SVC, "rule_1")
    p.objects.action(PROJ, SVC, "usage_history")

    p.auth.health(PROJ, SVC)
    p.auth.get_usage(PROJ, SVC)
    p.auth.list_users(PROJ, SVC, {"page": 1, "per_page": 20})
    p.auth.create_user(PROJ, SVC, {"email": "a@acme.test", "full_name": "Alice"})
    p.auth.ban_user(PROJ, SVC, {"user_id": "u1"})
    p.auth.unban_user(PROJ, SVC, "u1")
    p.auth.list_sessions(PROJ, SVC, {"user_id": "u1"})
    p.auth.action(PROJ, SVC, "get_role_config")

    p.cache.health(PROJ, SVC)
    p.cache.get_config(PROJ, SVC)
    p.cache.get_metrics(PROJ, SVC)
    assert (p.cache.flush(PROJ, SVC))["result"]["flushed"] is True
    p.cache.list_snapshots(PROJ, SVC)
    p.cache.create_snapshot(PROJ, SVC)
    p.cache.restore_snapshot(PROJ, SVC, "snap_1")
    p.cache.action(PROJ, SVC, "list_ip_allowlist")

    p.search.health(PROJ, SVC)
    p.search.list_indexes(PROJ, SVC)
    p.search.create_index(PROJ, SVC, {"name": "products"})
    p.search.delete_index(PROJ, SVC, "products")
    p.search.query(PROJ, SVC, {"index": "products", "query": "laptop", "limit": 10, "offset": 5})
    p.search.action(PROJ, SVC, "list_tasks")

    p.secrets.health(PROJ, "svc_sec")
    p.secrets.list_namespaces(PROJ, "svc_sec")
    p.secrets.list_secrets(PROJ, "svc_sec", {"namespace": "default", "path": "/app"})
    p.secrets.put_secret(PROJ, "svc_sec", {"namespace": "default", "path": "/app", "key": "K", "value": "V"})
    assert (p.secrets.reveal_secret(PROJ, "svc_sec", {"namespace": "default", "path": "/app", "key": "K"}))["result"]["value"] == "s3cr3t"
    p.secrets.delete_secret(PROJ, "svc_sec", {"namespace": "default", "path": "/app", "key": "K"})
    assert (p.secrets.list_sinks(PROJ))[0]["eligible"] is True
    assert len(p.secrets.list_exports(PROJ)) == 1
    created_exp = p.secrets.create_export(
        PROJ,
        {
            "source_service_id": SVC,
            "source_kind": "database_url",
            "target_service_id": "svc_sec",
            "destination": {"path": "staging/app", "field": "DATABASE_URL"},
            "mode": "create",
        },
    )
    assert created_exp["id"] == "exp_1"
    assert (p.secrets.get_export(PROJ, "exp_1"))["state"] == "failed"
    assert (p.secrets.retry_export(PROJ, "exp_1"))["attempt_count"] == 1
    p.secrets.action(PROJ, "svc_sec", "get_usage")

    p.realtime.health(PROJ, "svc_rt")
    p.realtime.get_usage(PROJ, "svc_rt")
    p.realtime.list_namespaces(PROJ, "svc_rt")
    p.realtime.create_namespace(PROJ, "svc_rt", {"name": "chat", "presence": True})
    p.realtime.delete_namespace(PROJ, "svc_rt", "chat")
    p.realtime.list_channels(PROJ, "svc_rt", {"pattern": "chat:*"})
    p.realtime.get_presence(PROJ, "svc_rt", "chat:room1")
    assert (p.realtime.publish(PROJ, "svc_rt", {"channel": "chat:room1", "data": {"msg": "hi"}}))["result"]["published"] is True
    assert (p.realtime.mint_test_token(PROJ, "svc_rt", {"subject": "u1", "ttl_seconds": 300}))["result"]["token"] == "jwt_1"
    p.realtime.action(PROJ, "svc_rt", "get_auth_config")

    p.mail.get_usage(PROJ, "svc_mail")
    p.mail.list_domains(PROJ, "svc_mail")
    p.mail.add_domain(PROJ, "svc_mail", "mail.acme.test")
    p.mail.remove_domain(PROJ, "svc_mail", "mail.acme.test")
    sent = p.mail.send(
        PROJ,
        "svc_mail",
        {"from": "hi@mail.acme.test", "to": ["u@example.net"], "subject": "Hi", "text": "Body"},
    )
    assert sent.get("id") == "msg_1"
    batch = p.mail.send_batch(
        PROJ,
        "svc_mail",
        {"messages": [{"from": "hi@mail.acme.test", "to": ["u@example.net"], "subject": "Hi", "text": "Body"}]},
    )
    assert batch.get("ids") == ["msg_2"]
    p.mail.action(PROJ, "svc_mail", "list_suppressions")

    assert s.left() == 0
    # Verify exact paths, canonical payloads, and idempotency headers on critical routes
    assert s.calls[4].path == f"/v1/projects/{PROJ}/services/{SVC}/actions/create_branch"
    assert s.calls[4].json == {"name": "feat-1", "parent_db": "main", "ttl_hours": 48}
    assert s.calls[5].json == {"name": "feat-1"}
    assert s.calls[7].json == {"ip_address": "203.0.113.10", "ip_label": "office"}
    assert s.calls[8].json == {"ip_address": "203.0.113.10"}
    assert s.calls[12].json == {"name": "uploads"}
    assert s.calls[13].json == {"bucket": "old"}
    assert s.calls[14].json == {"bucket": "uploads", "prefix": "a/", "limit": 25, "continuation_token": "tok_1"}
    assert s.calls[15].json == {"bucket": "uploads", "object_key": "a/1.png", "expires_in": 300}
    assert s.calls[16].json == {"bucket": "uploads", "object_key": "a/1.png", "expires_in": 120}
    assert s.calls[17].path == f"/v1/projects/{PROJ}/services/{SVC}/sts-rules"
    assert s.calls[18].method == "POST"
    assert s.calls[19].path == f"/v1/projects/{PROJ}/services/{SVC}/sts-rules/rule_1"
    assert s.calls[19].method == "DELETE"
    assert s.calls[25].json == {"user_id": "u1"}
    assert s.calls[32].json == {"confirm": True}
    assert s.calls[35].json == {"snapshot_id": "snap_1", "confirm": True}
    assert s.calls[39].json == {"name": "products"}
    assert s.calls[40].json == {"name": "products"}
    assert s.calls[41].json == {"index": "products", "query": "laptop", "limit": 10, "offset": 5}
    assert s.calls[51].path == f"/v1/projects/{PROJ}/secret-exports"
    assert "idempotency-key" in s.calls[51].headers
    assert s.calls[53].path == f"/v1/projects/{PROJ}/secret-exports/exp_1/retry"
    assert s.calls[69].path == f"/v1/projects/{PROJ}/services/svc_mail/mail/send"
    assert "idempotency-key" in s.calls[69].headers
    assert s.calls[70].path == f"/v1/projects/{PROJ}/services/svc_mail/mail/send/batch"
    assert "idempotency-key" not in s.calls[70].headers


def test_dns_api_keys_cloudshell_and_unified_impulse(monkeypatch: pytest.MonkeyPatch) -> None:
    zone = {
        "id": "zone_1",
        "org_id": "org_1",
        "name": "acme.test",
        "authority": "platform_route53",
        "ns_status": "verified",
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }
    record = {"id": "rec_1", "type": "A", "host": "app", "value": "203.0.113.5", "ttl": 300, "locked": False}
    pinned_key = {
        "key_id": "key_env_1",
        "org_id": "org_1",
        "project_id": PROJ,
        "audience": "platform",
        "environment_id": ENV_ID,
        "scopes": ["project:read", "environment:read", "environment:promote"],
        "name": "staging-ci",
        "created_at": "2026-12-28T10:00:00Z",
    }
    s = scripted(
        json_answer(200, {"zones": [zone], "count": 1}),
        json_answer(200, zone),
        json_answer(201, zone),
        json_answer(200, {"records": [record], "count": 1}),
        json_answer(200, record),
        json_answer(200, {"deleted": True, "record_id": "rec_1"}),
        json_answer(200, {"deleted": True, "zone_id": "zone_1"}),
        # api_keys
        json_answer(200, {"keys": None}),
        json_answer(201, {"token": "impk_pinned", "key": pinned_key}),
        json_answer(200, {"keys": [pinned_key]}),
        json_answer(200, {"key": {**pinned_key, "scopes": ["project:read"]}}),
        empty(204),
        # cloudshell
        json_answer(
            201,
            {
                "session_id": "cs_1234",
                "sandbox_id": "sbx_1234",
                "exec_id": "exe_1234",
                "ws_url": "wss://api.impulse.test/v1/cloudshell/ws",
                "ticket": "ics_ticket",
                "expires_at": "2026-12-28T10:20:00Z",
                "idle_timeout_seconds": 900,
            },
        ),
        json_answer(200, {"deleted": True, "session_id": "cs_1234"}),
    )
    p = platform_client(s)

    assert (p.dns.list_zones(org_id="org_1"))[0]["name"] == "acme.test"
    assert (p.dns.get_zone("zone_1"))["id"] == "zone_1"
    assert (p.dns.create_zone({"name": "acme.test"}))["id"] == "zone_1"
    assert (p.dns.list_records("zone_1"))[0]["host"] == "app"
    assert (p.dns.upsert_record("zone_1", {"type": "A", "host": "app", "value": "203.0.113.5", "ttl": 300}))["id"] == "rec_1"
    assert (p.dns.delete_record("zone_1", "rec_1", force=True))["deleted"] is True
    assert (p.dns.delete_zone("zone_1", org_id="org_1", force=True))["deleted"] is True

    assert p.api_keys.list() == []
    created_key = p.api_keys.create(
        {"name": "staging-ci", "project_id": PROJ, "environment_id": ENV_ID, "scopes": ["project:read", "environment:read", "environment:promote"]}
    )
    assert created_key["token"] == "impk_pinned"
    assert created_key["key"].get("environment_id") == ENV_ID
    assert len(p.api_keys.list(project_id=PROJ, environment_id=ENV_ID)) == 1
    assert (p.api_keys.update("key_env_1", {"scopes": ["project:read"], "reason": "trim"}))["scopes"] == ["project:read"]
    p.api_keys.revoke("key_env_1", reason="rotated")

    sess = p.cloudshell.create_session(PROJ, {"rows": 30, "cols": 120, "origin": "https://my.impulse.host"})
    assert sess["session_id"] == "cs_1234"
    assert (p.cloudshell.close_session(PROJ, "cs_1234"))["deleted"] is True
    assert s.left() == 0

    # Unified Impulse facade
    monkeypatch.delenv("COMPUTE_API_KEY", raising=False)
    s_only = scripted(json_answer(200, {"projects": [SAMPLE_PROJECT]}))
    hc_only = httpx.Client(transport=httpx.MockTransport(s_only.handler))
    with Impulse(platform_api_key="impk_only", platform_base_url=BASE, http_client=hc_only) as imp_only:
        assert imp_only.compute is None
        assert (imp_only.platform.projects.list())[0]["id"] == PROJ

    s_both = scripted(json_answer(200, {"projects": [SAMPLE_PROJECT]}), json_answer(201, SANDBOX))
    hc_both = httpx.Client(transport=httpx.MockTransport(s_both.handler))
    with Impulse(
        platform_api_key="impk_both",
        platform_base_url=BASE,
        compute_api_key="ck_both",
        compute_base_url="https://api.impulse.test/compute/v1",
        http_client=hc_both,
    ) as imp_both:
        assert imp_both.compute is not None
        projects: List[Any] = imp_both.platform.projects.list()
        sbx = imp_both.compute.sandboxes.create(template="base")
        assert projects[0]["slug"] == "acme-app"
        assert sbx.id == SANDBOX["id"]
        assert s_both.calls[0].headers["authorization"] == "Bearer impk_both"
        assert s_both.calls[1].headers["authorization"] == "Bearer ck_both"


def test_messaging_cdc_streams_and_postgres_cdc() -> None:
    sample_topic = {
        "topic_id": "top_1",
        "name": "orders.events",
        "description": "Order lifecycle events",
        "retention_max_age_seconds": 86400,
        "retention_max_bytes": 1048576,
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }
    sample_sub = {
        "subscription_id": "sub_1",
        "topic_id": "top_1",
        "name": "orders-hook",
        "endpoint_url": "https://hooks.acme.test/orders",
        "status": "active",
        "created_at": "2026-12-28T10:00:00Z",
    }
    sample_delivery = {
        "delivery_id": "del_1",
        "topic_id": "top_1",
        "subscription_id": "sub_1",
        "message_id": "msg_1",
        "state": "dead_lettered",
        "attempt_count": 5,
        "last_status_code": 500,
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:05:00Z",
    }
    sample_key = {
        "key_id": "key_1",
        "label": "ci-publisher",
        "prefix": "imsg_abc",
        "permissions": ["publish", "topics:read"],
        "status": "active",
        "created_at": "2026-12-28T10:00:00Z",
        "revoked_at": None,
    }
    sample_stream = {
        "id": "cdc_1",
        "org_id": "org_1",
        "project_id": PROJ,
        "source_service_id": SVC,
        "target_service_id": "svc_rt",
        "sink_kind": "realtime",
        "publication_name": "impulse_cdc_orders_rt",
        "slot_name": "orders_rt",
        "tables": ["public.orders"],
        "config": {"channel_scope": "owner_column", "owner_column": "user_id", "allowed_columns": ["id", "status"]},
        "status": "pending",
        "created_at": "2026-12-28T10:00:00Z",
        "updated_at": "2026-12-28T10:00:00Z",
    }

    s = scripted(
        # messaging (17)
        ok_action("service_health", {"health": "healthy", "service_status": "active", "plane_reachable": True}),
        ok_action("get_usage", {"range": "7d"}),
        ok_action("list_topics", {"topics": [sample_topic], "next_cursor": "cur_2"}),
        ok_action("create_topic", {"topic": sample_topic}),
        ok_action("update_topic", {"topic": {**sample_topic, "description": "Updated"}}),
        ok_action("delete_topic", {"topic_id": "top_1", "deleted": True, "operation_id": "op_1"}),
        ok_action("list_subscriptions", {"topic_id": "top_1", "subscriptions": [sample_sub], "next_cursor": None}),
        ok_action("create_subscription", {"subscription": sample_sub, "signing_secret": "whsec_123"}),
        ok_action("delete_subscription", {"subscription_id": "sub_1", "deleted": True}),
        ok_action("publish_message", {"topic_id": "top_1", "message_id": "msg_1", "published_at": "2026-12-28T10:00:00Z"}),
        ok_action("list_deliveries", {"deliveries": [sample_delivery], "next_cursor": None}),
        ok_action("list_dead_letters", {"dead_letters": [sample_delivery], "next_cursor": None}),
        ok_action("redrive_dead_letters", {"subscription_id": "sub_1", "redrive_id": "red_1", "status": "accepted", "queued_count": 1}),
        ok_action("list_https_keys", {"keys": [sample_key]}),
        ok_action("create_https_key", {"key": sample_key, "key_secret": "imsg_secret_once"}),
        ok_action("revoke_https_key", {"key_id": "key_1", "revoked": True}),
        ok_action("list_native_credentials", {"credentials": []}),
        # cdc_streams (3)
        json_answer(200, {"streams": [sample_stream]}),
        json_answer(201, sample_stream),
        empty(204),
        # postgres CDC (4)
        ok_action("cdc_status", {"wal_level": "logical", "wal_logical": True, "slots": []}),
        ok_action("cdc_logical_enable", {"wal_level": "logical", "restarted": True}),
        ok_action("cdc_configure_publication", {"configured": True, "publication": "impulse_realtime_pub"}),
        ok_action("cdc_drop_slot", {"slot_name": "impulse_realtime_cdc_1", "dropped": True}),
    )
    p = platform_client(s)

    assert (p.messaging.health(PROJ, "svc_msg"))["result"]["health"] == "healthy"
    assert (p.messaging.get_usage(PROJ, "svc_msg", {"range": "7d"}))["result"]["range"] == "7d"
    assert (p.messaging.list_topics(PROJ, "svc_msg", {"limit": 25, "cursor": "cur_1"}))["result"]["topics"][0]["topic_id"] == "top_1"
    p.messaging.create_topic(
        PROJ,
        "svc_msg",
        {"name": "orders.events", "description": "Order lifecycle events", "retention_max_age_seconds": 86400, "retention_max_bytes": 1048576},
    )
    p.messaging.update_topic(PROJ, "svc_msg", {"topic_id": "top_1", "description": "Updated"})
    p.messaging.delete_topic(PROJ, "svc_msg", "top_1")
    assert (p.messaging.list_subscriptions(PROJ, "svc_msg", {"topic_id": "top_1", "limit": 10}))["result"]["subscriptions"][0]["subscription_id"] == "sub_1"
    created_sub = p.messaging.create_subscription(
        PROJ,
        "svc_msg",
        {
            "topic_id": "top_1",
            "name": "orders-hook",
            "endpoint_url": "https://hooks.acme.test/orders",
            "metadata_filter": {"env": "prod"},
            "max_attempts": 5,
            "timeout_seconds": 15,
            "idempotency_key": "idem-sub-1",
        },
    )
    assert created_sub["result"]["signing_secret"] == "whsec_123"
    p.messaging.delete_subscription(PROJ, "svc_msg", "sub_1")
    pub = p.messaging.publish(
        PROJ,
        "svc_msg",
        {
            "topic_id": "top_1",
            "payload": {"order_id": 42},
            "content_type": "application/json",
            "metadata": {"env": "prod"},
            "idempotency_key": "idem-pub-1",
        },
    )
    assert pub["result"]["message_id"] == "msg_1"
    p.messaging.list_deliveries(PROJ, "svc_msg", {"topic_id": "top_1", "subscription_id": "sub_1", "state": "dead_lettered", "limit": 50})
    assert (p.messaging.list_dead_letters(PROJ, "svc_msg", {"topic_id": "top_1", "subscription_id": "sub_1", "limit": 20}))["result"]["dead_letters"][0]["delivery_id"] == "del_1"
    redrive = p.messaging.redrive_dead_letters(
        PROJ,
        "svc_msg",
        {"subscription_id": "sub_1", "delivery_ids": ["del_1"], "limit": 100, "idempotency_key": "idem-redrive-1"},
    )
    assert redrive["result"]["queued_count"] == 1
    assert (p.messaging.list_https_keys(PROJ, "svc_msg", {"include_revoked": True}))["result"]["keys"][0]["key_id"] == "key_1"
    new_key = p.messaging.create_https_key(
        PROJ,
        "svc_msg",
        {
            "label": "ci-publisher",
            "permissions": ["messaging:publish", "messaging:read", "messaging:manage", "publish", "topics:read"],
            "idempotency_key": "idem-key-1",
        },
    )
    assert new_key["result"]["key_secret"] == "imsg_secret_once"
    p.messaging.revoke_https_key(PROJ, "svc_msg", {"key_id": "key_1", "idempotency_key": "idem-rev-1"})
    p.messaging.action(PROJ, "svc_msg", "list_native_credentials", {"include_terminal": True})

    streams = p.cdc_streams.list(PROJ)
    assert streams[0]["slot_name"] == "orders_rt"
    created_stream = p.cdc_streams.create(
        PROJ,
        {
            "source_service_id": SVC,
            "target_service_id": "svc_rt",
            "sink_kind": "realtime",
            "slot_name": "orders_rt",
            "tables": ["public.orders"],
            "config": {"channel_scope": "owner_column", "owner_column": "user_id", "allowed_columns": ["id", "status"]},
        },
    )
    assert created_stream["id"] == "cdc_1"
    p.cdc_streams.delete(PROJ, "cdc_1")

    assert (p.postgres.cdc_status(PROJ, SVC))["result"]["wal_logical"] is True
    assert (
        p.postgres.cdc_logical_enable(
            PROJ,
            SVC,
            {"consent_restart": True, "max_slot_wal_keep_size_mb": 4096, "max_replication_slots": 12, "max_wal_senders": 12},
        )
    )["result"]["restarted"] is True
    assert (
        p.postgres.cdc_configure_publication(
            PROJ,
            SVC,
            {"kind": "realtime", "tables": ["public.orders"], "replica_identity_full": True},
        )
    )["result"]["publication"] == "impulse_realtime_pub"
    assert (p.postgres.cdc_drop_slot(PROJ, SVC, "impulse_realtime_cdc_1"))["result"]["dropped"] is True

    assert s.calls[3].path == f"/v1/projects/{PROJ}/services/svc_msg/actions/create_topic"
    assert s.calls[5].json == {"topic_id": "top_1"}
    assert s.calls[8].json == {"subscription_id": "sub_1"}
    assert s.calls[17].path == f"/v1/projects/{PROJ}/cdc-streams"
    assert s.calls[18].method == "POST"
    assert s.calls[19].path == f"/v1/projects/{PROJ}/cdc-streams/cdc_1"
    assert s.calls[19].method == "DELETE"
    assert s.calls[20].path == f"/v1/projects/{PROJ}/services/{SVC}/actions/cdc_status"
    assert s.calls[21].json == {
        "consent_restart": True,
        "max_slot_wal_keep_size_mb": 4096,
        "max_replication_slots": 12,
        "max_wal_senders": 12,
    }
    assert s.calls[22].json == {"kind": "realtime", "tables": ["public.orders"], "replica_identity_full": True}
    assert s.calls[23].json == {"slot_name": "impulse_realtime_cdc_1"}
    assert s.left() == 0
