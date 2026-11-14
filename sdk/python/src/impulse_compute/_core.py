"""What the sync and the async client share: settings, requests, retries, problems and conversions."""

from __future__ import annotations

import base64
import hashlib
import json
import os
import random
import re
import uuid
from datetime import datetime, timedelta, timezone
from email.utils import parsedate_to_datetime
from typing import IO, Any, AsyncIterable, Dict, Iterable, List, Mapping, Optional, Tuple, Union

import httpx

from ._errors import ComputeError, ImpulseComputeError
from ._generated import ExposedPort, FileEntry
from ._models import FileInfo, Preview
from ._version import __version__

#: The Compute API's public address.
DEFAULT_BASE_URL = "https://api.impulse.host/compute/v1"
DEFAULT_TIMEOUT = 60.0
DEFAULT_MAX_RETRIES = 2
USER_AGENT = f"impulse-compute-python/{__version__}"

RETRY_STATUSES = frozenset({429, 502, 503, 504})
#: A wait past this is the caller's to make: the error says how long.
MAX_RETRY_AFTER = 60.0
#: How long a file transfer may take by default: they can be large.
TRANSFER_TIMEOUT = 600.0
#: How long an output stream may be quiet (the API sends a keep-alive well within it) before it is resumed.
STREAM_IDLE = 90.0
#: The API's longest wait for a command, in seconds.
MAX_WAIT = 3600
#: How long past a command's timeout the API may take to answer a start that waits, in seconds: resuming a suspended
#: sandbox, reaching its guest, and its grace for the output.
WAIT_GRACE = 150

#: A body of bytes: text is sent as UTF-8. A file or an iterator is sent once, never retried.
Body = Union[str, bytes, bytearray, memoryview, IO[bytes], Iterable[bytes], AsyncIterable[bytes]]
#: A duration: a string such as "30m" as it is, a number of seconds, or a timedelta.
Duration = Union[str, int, float, timedelta]


def settings(api_key: Optional[str], base_url: Optional[str]) -> Tuple[str, str]:
    """The API key and base URL, from the environment where not given."""
    key = api_key if api_key is not None else os.environ.get("COMPUTE_API_KEY")
    if not key:
        raise ImpulseComputeError("no API key: pass api_key, or set COMPUTE_API_KEY")
    url = base_url if base_url is not None else os.environ.get("COMPUTE_API_URL") or DEFAULT_BASE_URL
    return key, url.rstrip("/")


def new_id() -> str:
    return str(uuid.uuid4())


def params(query: Optional[Mapping[str, Any]]) -> Dict[str, str]:
    """A query's values as strings, absent ones left out."""
    out: Dict[str, str] = {}
    for k, v in (query or {}).items():
        if v is None:
            continue
        out[k] = ("true" if v else "false") if isinstance(v, bool) else str(v)
    return out


def encode_body(body: Any, kind: str) -> Tuple[Any, Optional[str], bool]:
    """A request's content, its type, and whether it may be sent again."""
    if kind == "json":
        if body is None:
            return None, None, True
        return json.dumps(body, separators=(",", ":"), ensure_ascii=False).encode(), "application/json", True
    if kind == "binary":
        if isinstance(body, str):
            return body.encode(), "application/octet-stream", True
        if isinstance(body, (bytes, bytearray, memoryview)):
            return bytes(body), "application/octet-stream", True
        return body, "application/octet-stream", False
    return None, None, True


def backoff(attempt: int) -> float:
    """The wait before retry number attempt (from 1): 0.5 s doubling, with jitter, at most 8 s."""
    base = min(8.0, 0.5 * 2.0 ** max(0, attempt - 1))
    return min(8.0, base * (0.75 + random.random() * 0.5))


def retry_wait(response: httpx.Response, error: ComputeError, attempt: int) -> Optional[float]:
    """How long to wait before retrying an error answer, or None when it is not retried."""
    marked = (error.problem or {}).get("retryable")
    if marked is False or (not marked and response.status_code not in RETRY_STATUSES):
        return None
    after: Optional[float] = None
    h = response.headers.get("Retry-After", "").strip()
    if h:
        try:
            after = max(0.0, float(h))
        except ValueError:
            try:
                at = parsedate_to_datetime(h)
                after = max(0.0, (at - datetime.now(timezone.utc)).total_seconds())
            except (TypeError, ValueError):
                after = None
    if after is None and error.retry_after is not None:
        after = error.retry_after
    if after is None:
        return backoff(attempt)
    return after if after <= MAX_RETRY_AFTER else None


def error_of(response: httpx.Response, request_id: str, attempts: int, raw: bytes) -> ComputeError:
    """The error an answer that is not a success makes."""
    rid = response.headers.get("X-Request-Id") or request_id
    if "json" in response.headers.get("Content-Type", "").lower():
        try:
            p = json.loads(raw)
        except ValueError:
            p = None
        if isinstance(p, dict) and isinstance(p.get("code"), str) and isinstance(p.get("title"), str):
            return ComputeError.from_problem(p, response.status_code, rid, attempts)
    return unexpected(response, rid, attempts, raw)


def unexpected(response: httpx.Response, request_id: str, attempts: int, raw: bytes) -> ComputeError:
    snippet = " ".join(raw.decode("utf-8", "replace").split())[:200]
    status = response.status_code
    return ComputeError(
        status=status,
        code="unexpected_response",
        title=f"an answer that is not the API's ({status} {response.reason_phrase})".strip(),
        detail=f"an answer that is not the API's ({status}): {snippet}" if snippet else None,
        request_id=response.headers.get("X-Request-Id") or request_id,
        retryable=status in RETRY_STATUSES,
        attempts=attempts,
    )


def duration(value: Optional[Duration]) -> Optional[str]:
    """A duration as the API writes one."""
    if value is None or isinstance(value, str):
        return value
    seconds = value.total_seconds() if isinstance(value, timedelta) else float(value)
    if seconds < 0 or seconds != seconds:
        raise ValueError(f"a duration is at least 0 seconds: {value!r}")
    whole = int(seconds)
    return f"{whole if whole == seconds else whole + 1}s"


def timeout_seconds(value: Optional[float]) -> Optional[int]:
    """Whole seconds of a command's timeout, at least 1."""
    if value is None:
        return None
    if not value > 0:
        raise ValueError(f"a timeout is more than 0 seconds: {value!r}")
    whole = int(value)
    return max(1, whole if whole == value else whole + 1)


_RFC3339 = re.compile(r"^(\d{4}-\d{2}-\d{2})[Tt ](\d{2}:\d{2}:\d{2})(?:\.(\d+))?([Zz]|[+-]\d{2}:\d{2})$")


def parse_time(value: str) -> datetime:
    """An RFC 3339 time (to the microsecond)."""
    m = _RFC3339.match(value)
    if not m:
        raise ValueError(f"not an RFC 3339 time: {value!r}")
    frac = (m.group(3) or "")[:6].ljust(6, "0")
    zone = "+00:00" if m.group(4) in ("Z", "z") else m.group(4)
    return datetime.fromisoformat(f"{m.group(1)}T{m.group(2)}.{frac}{zone}")


def maybe_time(value: Optional[str]) -> Optional[datetime]:
    return parse_time(value) if value else None


def b64encode(data: bytes) -> str:
    return base64.b64encode(data).decode("ascii")


def b64decode(text: str) -> bytes:
    return base64.b64decode(text)


def content_digest(data: bytes) -> str:
    """A Content-Digest header (RFC 9530) of data: its SHA-256."""
    return f"sha-256=:{b64encode(hashlib.sha256(data).digest())}:"


def argv(cmd: Union[str, Iterable[str]]) -> List[str]:
    """A command as the API runs it: a string under /bin/sh -c, a list as it is."""
    command = ["/bin/sh", "-c", cmd] if isinstance(cmd, str) else list(cmd)
    if not command:
        raise ValueError("a command needs at least a program to run")
    return command


def file_info(e: FileEntry) -> FileInfo:
    return FileInfo(
        name=e["name"],
        path=e["path"],
        type=e["type"],
        size=e["size_bytes"],
        mode=e["mode"],
        uid=e["uid"],
        gid=e["gid"],
        owner=e["owner"],
        group=e["group"],
        modified_at=parse_time(e["modified_at"]),
        symlink_target=e["symlink_target"],
    )


def preview(p: ExposedPort) -> Preview:
    return Preview(
        port=p["port"],
        url=p["url"],
        public=p["public"],
        created_at=parse_time(p["created_at"]),
        access_token=p.get("access_token"),
        token_expires_at=maybe_time(p.get("token_expires_at")),
    )


def token_lost(err: BaseException) -> bool:
    """A retry of the SDK's own was told its first attempt minted the token: the answer carrying it was lost."""
    return isinstance(err, ComputeError) and err.code == "secret_already_issued" and err.attempts > 1


#: Codes of a stream's error event that resuming it cannot mend.
FINAL_STREAM_CODES = frozenset({"unauthenticated", "permission_denied", "resource_not_found"})
#: Output kept of each stream for a result, as the API keeps for a command that waits.
KEEP = 1 << 20
#: The most one write of input carries.
MAX_INPUT = 512 << 10
