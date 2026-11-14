"""What only the sync client can do: a callback that calls the handle, on the reading thread."""

from __future__ import annotations

from typing import Any, Optional, cast

import httpx
import pytest

from impulse_compute import CommandHandle, Compute, DisconnectedError, Sandbox

from .support import BASE, SANDBOX, closed, exec_info, exit_event, json_answer, record, scripted, streamed


def test_a_callback_that_disconnects_ends_the_wait_and_a_later_wait_resumes() -> None:
    first = streamed([record(1, "stdout", "a"), record(2, "stdout", "b")], hold=5)
    s = scripted(json_answer(201, exec_info()), first, streamed([record(3, "stdout", "c"), exit_event(state="exited", exit_code=0)]))
    c = Compute(api_key="ck_test", base_url=BASE, http_client=httpx.Client(transport=httpx.MockTransport(s.handler)))
    sb = Sandbox(c.api, c._transport, cast(Any, dict(SANDBOX)))
    h: Optional[CommandHandle] = None

    def on_stdout(text: str) -> None:
        if text == "a" and h is not None:
            h.disconnect()

    h = sb.commands.start("x", on_stdout=on_stdout)
    with pytest.raises(DisconnectedError):
        h.wait()
    assert closed(first)
    r = h.wait()
    assert s.calls[2].headers["last-event-id"] == "1"
    # "b" was on its way when the stream stopped (the API would say so with a gap).
    assert r.stdout == "ac"
