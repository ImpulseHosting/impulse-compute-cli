"""A scripted API: each call takes the next answer queued for its path, and is recorded."""

from __future__ import annotations

import asyncio
import base64
import json
import threading
import time
from dataclasses import dataclass
from typing import Any, AsyncIterator, Callable, Dict, Iterator, List, Mapping, Optional, Sequence, Union

import httpx

BASE = "https://api.test/compute/v1"
SBX = "sbx_01jz0000000000000000000000"
EXE = "exe_01jz0000000000000000000000"

SANDBOX: Dict[str, Any] = {
    "id": SBX,
    "name": "demo",
    "template": "base",
    "state": "running",
    "expires_at": "2026-11-01T12:00:00Z",
    "created_at": "2026-11-01T11:00:00Z",
}

Answer = Union[httpx.Response, Exception, Callable[[httpx.Request], httpx.Response]]


@dataclass
class Call:
    method: str
    url: httpx.URL
    headers: httpx.Headers
    body: bytes
    #: The read timeout the client gave the request, in seconds.
    read_timeout: Optional[float] = None

    @property
    def json(self) -> Any:
        return json.loads(self.body) if self.body else None

    @property
    def path(self) -> str:
        return self.url.path


class Script:
    """Answers queued by path: a call takes the next answer of the longest key its path ends with."""

    def __init__(self, routes: Mapping[str, Sequence[Answer]]) -> None:
        self.routes = {k: list(v) for k, v in routes.items()}
        self.keys = sorted(self.routes, key=len, reverse=True)
        self.calls: List[Call] = []
        self.lock = threading.Lock()

    def handler(self, request: httpx.Request) -> httpx.Response:
        with self.lock:
            timeout = request.extensions.get("timeout", {})
            self.calls.append(Call(request.method, request.url, request.headers, request.content, timeout.get("read")))
            key = next((k for k in self.keys if request.url.path.endswith(k)), None)
            queue = self.routes.get(key, []) if key is not None else []
            if not queue:
                raise AssertionError(f"no answer scripted for {request.method} {request.url.path}")
            answer = queue.pop(0)
        if isinstance(answer, Exception):
            raise answer
        if callable(answer) and not isinstance(answer, httpx.Response):
            return answer(request)
        return answer

    def left(self) -> int:
        return sum(len(q) for q in self.routes.values())


def scripted(*answers: Answer) -> Script:
    return Script({"": answers})


def routed(routes: Mapping[str, Sequence[Answer]]) -> Script:
    return Script(routes)


def json_answer(status: int, value: Any, headers: Optional[Mapping[str, str]] = None) -> httpx.Response:
    return httpx.Response(status, json=value, headers=dict(headers or {}))


def problem(status: int, code: str, extra: Optional[Mapping[str, Any]] = None, headers: Optional[Mapping[str, str]] = None) -> httpx.Response:
    body = {"type": "about:blank", "title": code.replace("_", " "), "status": status, "code": code, **(extra or {})}
    return httpx.Response(status, content=json.dumps(body).encode(), headers={"Content-Type": "application/problem+json", **(headers or {})})


def empty(status: int = 204) -> httpx.Response:
    return httpx.Response(status)


class Chunks(httpx.SyncByteStream, httpx.AsyncByteStream):
    """A body of these chunks; then, while until is unset (at most 10 s) or for hold seconds, a keep-alive every 10 ms;
    then the chunks of after; then (cut) a broken connection, or its end. It records being closed."""

    def __init__(
        self,
        chunks: Sequence[Union[str, bytes]],
        cut: bool = False,
        until: Optional[threading.Event] = None,
        after: Sequence[Union[str, bytes]] = (),
        hold: float = 0.0,
    ) -> None:
        self.chunks = [c.encode() if isinstance(c, str) else c for c in chunks]
        self.after = [c.encode() if isinstance(c, str) else c for c in after]
        self.cut = cut
        self.until = until
        self.hold = hold
        self.closed = False

    def _holding(self, began: float) -> bool:
        if self.until is not None:
            return not self.until.is_set() and time.monotonic() - began < 10
        return time.monotonic() - began < self.hold

    def __iter__(self) -> Iterator[bytes]:
        yield from self.chunks
        began = time.monotonic()
        while self._holding(began):
            yield b": keep-alive\n\n"
            time.sleep(0.01)
        yield from self.after
        if self.cut:
            raise httpx.ReadError("connection reset")

    async def __aiter__(self) -> AsyncIterator[bytes]:
        for c in self.chunks:
            yield c
        began = time.monotonic()
        while self._holding(began):
            yield b": keep-alive\n\n"
            await asyncio.sleep(0.01)
        for c in self.after:
            yield c
        if self.cut:
            raise httpx.ReadError("connection reset")

    def close(self) -> None:
        self.closed = True

    async def aclose(self) -> None:
        self.closed = True


def streamed(
    chunks: Sequence[Union[str, bytes]],
    *,
    cut: bool = False,
    until: Optional[threading.Event] = None,
    after: Sequence[Union[str, bytes]] = (),
    hold: float = 0.0,
    status: int = 200,
    content_type: str = "text/event-stream",
) -> httpx.Response:
    body = Chunks(chunks, cut, until, after, hold)
    response = httpx.Response(status, stream=body, headers={"Content-Type": content_type})
    setattr(response, "_chunks", body)  # the client wraps response.stream in its own
    return response


def closed(response: httpx.Response) -> bool:
    """Whether a streamed answer's body was closed."""
    body = getattr(response, "_chunks", None)
    return isinstance(body, Chunks) and body.closed


def record(seq: int, stream: str, text: Union[str, bytes]) -> str:
    data = text.encode() if isinstance(text, str) else text
    return f"id: {seq}\nevent: {stream}\ndata: {base64.b64encode(data).decode()}\n\n"


def exit_event(**exec: Any) -> str:
    return f"event: exit\ndata: {json.dumps(exec_info(**exec))}\n\n"


def exec_info(**extra: Any) -> Dict[str, Any]:
    return {"id": EXE, "state": "running", "created_at": "2026-11-01T11:00:00Z", **extra}
