"""What the sync client waits with (the async client's is _support_async)."""

from __future__ import annotations

import threading
import time
from typing import IO, Callable, Iterator, TypeVar

T = TypeVar("T")

#: Set once, read any time.
Flag = threading.Event


def sleep(seconds: float) -> None:
    time.sleep(seconds)


def alongside(background: Callable[[], None], main: Callable[[], T], stop: Flag) -> T:
    """Runs background on a thread of its own while main runs here, and returns main's result once both are done.

    When main fails (or is interrupted), stop is set for background to see, and the failure is raised at once.
    """
    t = threading.Thread(target=background, daemon=True)
    t.start()
    try:
        result = main()
    except BaseException:
        stop.set()
        raise
    t.join()
    return result


class Lock:
    def __init__(self) -> None:
        self._lock = threading.RLock()

    def __enter__(self) -> None:
        self._lock.acquire()

    def __exit__(self, *exc: object) -> None:
        self._lock.release()


def file_chunks(f: IO[bytes], size: int = 1 << 16) -> Iterator[bytes]:
    """A file's bytes, a chunk at a time."""
    while True:
        chunk = f.read(size)
        if not chunk:
            return
        yield chunk
