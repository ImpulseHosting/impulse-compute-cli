from __future__ import annotations

import asyncio
import inspect
from typing import Any

import pytest

import impulse_compute._core as core


@pytest.hookimpl(tryfirst=True)
def pytest_pyfunc_call(pyfuncitem: Any) -> Any:
    """Runs an async test in an event loop of its own (the sync tests are the same, made from them)."""
    if inspect.iscoroutinefunction(pyfuncitem.obj):
        args = {name: pyfuncitem.funcargs[name] for name in pyfuncitem._fixtureinfo.argnames}
        asyncio.run(pyfuncitem.obj(**args))
        return True
    return None


@pytest.fixture(autouse=True)
def no_backoff(monkeypatch: pytest.MonkeyPatch) -> None:
    """Retries without the waits between them, unless a test says otherwise."""
    monkeypatch.setattr(core, "backoff", lambda attempt: 0.0)
