"""Makes the sync client from the async one: _transport_async.py, _client_async.py and their tests become
_transport_sync.py, _client_sync.py and test_client_sync.py. With --check, fails when one differs from what it would
write.

Run from sdk/python: python scripts/unasync.py [--check]
"""

from __future__ import annotations

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent

# Whole words, in order: the specific before the general.
WORDS = [
    ("_support_async", "_support_sync"),
    ("_transport_async", "_transport_sync"),
    ("_client_async", "_client_sync"),
    ("_platform_async", "_platform_sync"),
    ("AsyncPlatformTransport", "SyncPlatformTransport"),
    ("AsyncTransport", "SyncTransport"),
    ("AsyncApi", "Api"),
    ("AsyncIterator", "Iterator"),
    ("AsyncIterable", "Iterable"),
    ("StopAsyncIteration", "StopIteration"),
    ("__aenter__", "__enter__"),
    ("__aexit__", "__exit__"),
    ("__aiter__", "__iter__"),
    ("__anext__", "__next__"),
    ("aclose", "close"),
    ("aread", "read"),
    ("aiter_bytes", "iter_bytes"),
]
PATTERNS = [
    (re.compile(r"\bAsync([A-Z]\w*)"), r"\1"),
    (re.compile(r"\basync (def|for|with)\b"), r"\1"),
    (re.compile(r"\bawait "), ""),
]
# Each file's docstring opening, as written and as made: kept out of the rewriting.
HEADERS = {
    "src/impulse_compute/_transport_async.py": (
        "Sends the API's calls: authentication, request IDs, idempotency keys, retries and errors.\n\n"
        "The sync transport (_transport_sync) is made from this one by scripts/unasync.py: edit this file, then run it.",
        "Sends the API's calls: authentication, request IDs, idempotency keys, retries and errors.\n\n"
        "Made from _transport_async.py by scripts/unasync.py: edit that file, then run it.",
    ),
    "src/impulse_compute/_client_async.py": (
        "The async client and its helpers.\n\n"
        "The sync client (_client_sync) is made from this one by scripts/unasync.py: edit this file, then run it.",
        "The sync client and its helpers.\n\nMade from _client_async.py by scripts/unasync.py: edit that file, then run it.",
    ),
    "src/impulse_compute/_platform_async.py": (
        "The async Impulse Platform v1 API client and unified Impulse facade.\n\n"
        "The sync client (_platform_sync) is made from this one by scripts/unasync.py: edit this file, then run it.",
        "The sync Impulse Platform v1 API client and unified Impulse facade.\n\n"
        "Made from _platform_async.py by scripts/unasync.py: edit that file, then run it.",
    ),
    "tests/test_client_async.py": (
        "The async client's tests.\n\n"
        "The sync client's (test_client_sync) are made from these by scripts/unasync.py: edit this file, then run it.",
        "The sync client's tests.\n\nMade from test_client_async.py by scripts/unasync.py: edit that file, then run it.",
    ),
    "tests/test_platform_async.py": (
        "The async Platform client and unified Impulse facade tests.\n\n"
        "The sync tests (test_platform_sync) are made from these by scripts/unasync.py: edit this file, then run it.",
        "The sync Platform client and unified Impulse facade tests.\n\n"
        "Made from test_platform_async.py by scripts/unasync.py: edit that file, then run it.",
    ),
}


def unasync(name: str, text: str) -> str:
    before, after = HEADERS[name]
    if before not in text:
        raise SystemExit(f"{name}: its docstring does not open as this script expects")
    text = text.replace(before, "\0")
    for old, new in WORDS:
        text = re.sub(rf"\b{re.escape(old)}\b", new, text)
    for pattern, new in PATTERNS:
        text = pattern.sub(new, text)
    return text.replace("\0", after)


def main() -> int:
    check = "--check" in sys.argv[1:]
    stale = []
    for name in HEADERS:
        out = ROOT / name.replace("_async", "_sync")
        want = unasync(name, (ROOT / name).read_text())
        if check:
            if not out.exists() or out.read_text() != want:
                stale.append(name.replace("_async", "_sync"))
        else:
            out.write_text(want)
    if stale:
        print(f"stale (run python scripts/unasync.py): {', '.join(stale)}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
