"""Shared pure helpers for the sync and async Impulse Platform v1 API clients."""

from __future__ import annotations

import ipaddress
import json
import os
import re
from datetime import datetime, timezone
from email.utils import parsedate_to_datetime
from typing import Any, Mapping, Optional, Tuple
from urllib.parse import quote, urlsplit

import httpx

from . import _core
from ._errors import ImpulseComputeError, PlatformError
from ._version import __version__

#: The Impulse Platform API's public origin.
DEFAULT_PLATFORM_BASE_URL = "https://api.impulse.host"
PLATFORM_USER_AGENT = f"impulse-platform-python/{__version__}"

_GUARANTEED_IDEMPOTENT_POST_PATTERNS = (
    re.compile(r"^/v1/api-keys$"),
    re.compile(r"^/v1/projects/[^/]+/secret-exports$"),
    re.compile(r"^/v1/projects/[^/]+/services/[^/]+/mail/send$"),
)


def is_guaranteed_idempotent_post_path(path: str) -> bool:
    """Reports whether a POST path enforces server-side Idempotency-Key deduplication."""
    return any(p.match(path) is not None for p in _GUARANTEED_IDEMPOTENT_POST_PATTERNS)


def check_platform_base_url(raw: str) -> str:
    """Validates that a Platform API base URL uses HTTPS or a loopback HTTP host."""
    parsed = urlsplit(raw)
    if not parsed.scheme or not parsed.netloc:
        raise ImpulseComputeError(f"invalid Platform base URL: {raw}")
    scheme = parsed.scheme.lower()
    if scheme == "https":
        return raw.rstrip("/")
    if scheme == "http":
        host = (parsed.hostname or "").lower()
        if _is_loopback_host(host):
            return raw.rstrip("/")
        raise ImpulseComputeError(
            f"Platform base URL {raw} uses plain http: Bearer tokens may only be sent over https (or to loopback)"
        )
    raise ImpulseComputeError(f"Platform base URL {raw} must use https (or http on loopback)")


def _is_loopback_host(host: str) -> bool:
    if host == "localhost":
        return True
    try:
        return ipaddress.ip_address(host).is_loopback
    except ValueError:
        return False


def platform_settings(api_key: Optional[str], base_url: Optional[str]) -> Tuple[str, str]:
    """Resolves Platform API key and validated base URL from arguments or environment."""
    key = api_key if api_key is not None else os.environ.get("IMPULSE_PLATFORM_API_KEY")
    if not key:
        raise ImpulseComputeError("no Platform API key: pass api_key, or set IMPULSE_PLATFORM_API_KEY")
    raw_url = base_url if base_url is not None else os.environ.get("IMPULSE_PLATFORM_API_URL") or DEFAULT_PLATFORM_BASE_URL
    return key, check_platform_base_url(raw_url)


def quote_segment(segment: str) -> str:
    return quote(segment, safe="")


def _status_code_name(status: int) -> str:
    return {
        400: "bad_request",
        401: "unauthenticated",
        403: "forbidden",
        404: "not_found",
        409: "conflict",
        422: "unprocessable_entity",
        429: "rate_limited",
        501: "not_implemented",
        502: "bad_gateway",
        503: "service_unavailable",
        504: "gateway_timeout",
    }.get(status, f"http_{status}")


def _first_non_empty(*values: Any) -> Optional[str]:
    for v in values:
        if isinstance(v, str) and v.strip():
            return v
    return None


def decode_platform_error(response: httpx.Response, request_id: str, attempts: int, raw: bytes) -> PlatformError:
    """Decodes Platform `{error, code?}`, RFC 7807 Problem, or non-JSON responses into PlatformError."""
    rid = response.headers.get("X-Request-Id") or request_id
    ct = response.headers.get("Content-Type", "").lower()
    trimmed = raw.lstrip()
    if "json" in ct or trimmed.startswith(b"{"):
        try:
            parsed = json.loads(raw)
        except ValueError:
            parsed = None
        if isinstance(parsed, dict):
            msg = _first_non_empty(
                parsed.get("detail"),
                parsed.get("error"),
                parsed.get("message"),
                parsed.get("title"),
            )
            raw_code = parsed.get("code")
            code = raw_code.strip() if isinstance(raw_code, str) and raw_code.strip() else _status_code_name(response.status_code)
            if msg is not None or isinstance(raw_code, str):
                raw_title = parsed.get("title")
                title = raw_title if isinstance(raw_title, str) and raw_title else code.replace("_", " ")
                raw_retryable = parsed.get("retryable")
                retryable = raw_retryable if isinstance(raw_retryable, bool) else response.status_code in _core.RETRY_STATUSES
                raw_after = parsed.get("retry_after")
                retry_after = float(raw_after) if isinstance(raw_after, (int, float)) and not isinstance(raw_after, bool) else None
                prob_rid = parsed.get("request_id")
                final_rid = prob_rid if isinstance(prob_rid, str) and prob_rid else rid
                return PlatformError(
                    status=response.status_code,
                    code=code,
                    title=title,
                    detail=msg,
                    request_id=final_rid,
                    retryable=retryable,
                    retry_after=retry_after,
                    problem=parsed,
                    attempts=attempts,
                )
    return unexpected_platform_error(response, rid, attempts, raw)


def unexpected_platform_error(response: httpx.Response, request_id: str, attempts: int, raw: bytes) -> PlatformError:
    snippet = " ".join(raw.decode("utf-8", "replace").split())[:200]
    status = response.status_code
    return PlatformError(
        status=status,
        code="unexpected_response",
        title=f"an answer that is not the API's ({status} {response.reason_phrase})".strip(),
        detail=f"an answer that is not the API's ({status}): {snippet}" if snippet else None,
        request_id=response.headers.get("X-Request-Id") or request_id,
        retryable=status in _core.RETRY_STATUSES,
        attempts=attempts,
    )


def platform_retry_wait(response: httpx.Response, error: PlatformError, attempt: int) -> Optional[float]:
    """Seconds to wait before retrying a failed Platform call, or None when not retried."""
    marked = (error.problem or {}).get("retryable")
    if marked is False or (not marked and response.status_code not in _core.RETRY_STATUSES):
        return None
    after: Optional[float] = None
    h = response.headers.get("Retry-After", "").strip()
    if h:
        try:
            after = max(0.0, float(h))
        except ValueError:
            try:
                at = parsedate_to_datetime(h)
                if at.tzinfo is None:
                    at = at.replace(tzinfo=timezone.utc)
                after = max(0.0, (at - datetime.now(timezone.utc)).total_seconds())
            except (TypeError, ValueError):
                after = None
    if after is None and error.retry_after is not None:
        after = error.retry_after
    if after is None:
        return _core.backoff(attempt)
    return after if after <= _core.MAX_RETRY_AFTER else None


def clean_mapping(values: Mapping[str, Any]) -> Mapping[str, Any]:
    return {k: v for k, v in values.items() if v is not None}
