"""What the async client waits with (the sync client's is _support_sync)."""

from __future__ import annotations

import asyncio
from typing import IO, AsyncIterator, Awaitable, Callable, TypeVar

T = TypeVar("T")


async def sleep(seconds: float) -> None:
    await asyncio.sleep(seconds)


class Flag:
    """Set once, read any time (the sync client's is a threading.Event)."""

    def __init__(self) -> None:
        self._set = False

    def set(self) -> None:
        self._set = True

    def is_set(self) -> bool:
        return self._set


async def alongside(background: Callable[[], Awaitable[None]], main: Callable[[], Awaitable[T]], stop: Flag) -> T:
    """Runs background while main runs, and returns main's result once both are done.

    When main fails, stop is set, background's task is cancelled, and the failure is raised at once.
    """
    task = asyncio.ensure_future(background())
    try:
        result = await main()
    except BaseException:
        stop.set()
        task.cancel()
        raise
    await task
    return result


class Lock:
    def __init__(self) -> None:
        self._lock = asyncio.Lock()

    async def __aenter__(self) -> None:
        await self._lock.acquire()

    async def __aexit__(self, *exc: object) -> None:
        self._lock.release()


async def file_chunks(f: IO[bytes], size: int = 1 << 16) -> AsyncIterator[bytes]:
    """A file's bytes, a chunk at a time."""
    while True:
        chunk = f.read(size)
        if not chunk:
            return
        yield chunk
