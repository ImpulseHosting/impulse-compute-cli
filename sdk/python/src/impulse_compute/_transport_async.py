"""Sends the API's calls: authentication, request IDs, idempotency keys, retries and errors.

The sync transport (_transport_sync) is made from this one by scripts/unasync.py: edit this file, then run it.
"""

from __future__ import annotations

import json
from typing import Any, Dict, Mapping, Optional

import httpx

from . import _core
from ._errors import ComputeConnectionError
from ._support_async import sleep


class AsyncTransport:
    """How the client reaches the API."""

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
        self._api_key, self.base_url = _core.settings(api_key, base_url)
        self.timeout = timeout
        self.max_retries = max_retries
        self._own = http_client is None
        self._client = http_client if http_client is not None else httpx.AsyncClient(timeout=timeout)
        self._headers: Dict[str, str] = dict(headers or {})

    async def aclose(self) -> None:
        """Closes the HTTP client, when the transport made it."""
        if self._own:
            await self._client.aclose()

    async def request(
        self,
        *,
        operation: str,
        method: str,
        path: str,
        query: Optional[Mapping[str, Any]],
        body: Any,
        body_kind: str,
        mutation: bool,
        result: str,
        headers: Optional[Mapping[str, Optional[str]]],
        idempotency_key: Optional[str],
        timeout: Optional[float],
        extra_headers: Optional[Mapping[str, str]],
    ) -> Any:
        """Makes a call, retrying what may be retried, and answers as result says (``raw``: the open response)."""
        url = self.base_url + path
        request_id = _core.new_id()
        h: Dict[str, str] = dict(self._headers)
        h["Authorization"] = f"Bearer {self._api_key}"
        h["X-Request-Id"] = request_id
        h["User-Agent"] = _core.USER_AGENT
        if result != "raw":
            h["Accept"] = "application/json"
        if mutation:
            h["Idempotency-Key"] = idempotency_key or _core.new_id()
        for k, v in (headers or {}).items():
            if v is not None:
                h[k] = v
        content, content_type, again = _core.encode_body(body, body_kind)
        if content_type:
            h["Content-Type"] = content_type
        h.update(extra_headers or {})
        retries = self.max_retries if again else 0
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
                failure = ComputeConnectionError(
                    f"{operation}: no answer within {limit.read} s" if timed_out else f"{operation}: {e or type(e).__name__}",
                    request_id=request_id,
                    attempts=attempt,
                    timed_out=timed_out,
                )
                if attempt > retries:
                    raise failure from e
                await sleep(_core.backoff(attempt))
                continue
            if resp.is_success and result == "raw":
                return resp  # the caller reads it, then closes it
            try:
                raw = await resp.aread()
            except httpx.TransportError as e:
                await resp.aclose()
                if not resp.is_success:
                    raw = b""  # cut: the status says what there is to say
                else:
                    # The answer was cut: the call is safe to make again (a change, by its idempotency key).
                    timed_out = isinstance(e, httpx.TimeoutException)
                    failure = ComputeConnectionError(
                        f"{operation}: the answer did not arrive within {limit.read} s" if timed_out else f"{operation}: the answer was cut: {e}",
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
                if result == "empty":
                    return None
                try:
                    return json.loads(raw)
                except ValueError:
                    raise _core.unexpected(resp, request_id, attempt, raw) from None
            error = _core.error_of(resp, request_id, attempt, raw)
            wait = _core.retry_wait(resp, error, attempt)
            if attempt > retries or wait is None:
                raise error
            await sleep(wait)
