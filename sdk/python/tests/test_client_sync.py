"""The sync client's tests.

Made from test_client_async.py by scripts/unasync.py: edit that file, then run it.
"""

from __future__ import annotations

import base64
import io
import json
import re
import sys
import threading
import time
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any, Dict, List, cast

import httpx
import pytest

from impulse_compute import (
    PREVIEW_TOKEN_HEADER,
    Compute,
    Sandbox,
    CommandExitError,
    ComputeConnectionError,
    ComputeError,
    DisconnectedError,
    ImpulseComputeError,
    OperationFailedError,
    OperationTimeoutError,
    __version__,
)
from impulse_compute._support_sync import Flag, alongside, sleep

from .support import (
    BASE,
    EXE,
    SANDBOX,
    SBX,
    Script,
    closed,
    empty,
    exec_info,
    exit_event,
    json_answer,
    problem,
    record,
    routed,
    scripted,
    streamed,
)

SBX_PATH = f"/compute/v1/sandboxes/{SBX}"


def compute(script: Script, **options: Any) -> Compute:
    client = httpx.Client(transport=httpx.MockTransport(script.handler))
    return Compute(api_key="ck_test", base_url=BASE, http_client=client, **options)


def sandbox(script: Script, max_retries: int = 2) -> Sandbox:
    c = compute(script, max_retries=max_retries)
    return Sandbox(c.api, c._transport, cast(Any, dict(SANDBOX)))


# The transport.


def test_sends_the_key_a_request_id_and_a_user_agent_and_an_idempotency_key_only_on_a_change() -> None:
    s = scripted(json_answer(200, SANDBOX), json_answer(201, SANDBOX))
    c = compute(s)
    c.api.get_sandbox("demo")
    c.api.create_sandbox({"template": "base"})
    get, post = s.calls
    assert get.method == "GET"
    assert str(get.url) == f"{BASE}/sandboxes/demo"
    assert get.headers["authorization"] == "Bearer ck_test"
    assert re.fullmatch(r"[A-Za-z0-9._:-]{8,64}", get.headers["x-request-id"])
    assert get.headers["user-agent"] == f"impulse-compute-python/{__version__}"
    assert get.headers["accept"] == "application/json"
    assert "idempotency-key" not in get.headers
    assert post.method == "POST"
    assert re.fullmatch(r"[\x21-\x7e]{16,128}", post.headers["idempotency-key"])
    assert post.headers["content-type"] == "application/json"
    assert post.json == {"template": "base"}
    assert get.headers["x-request-id"] != post.headers["x-request-id"]


def test_keeps_a_calls_idempotency_key_and_request_id_across_its_retries() -> None:
    s = scripted(
        problem(503, "service_unavailable", {"retryable": True}, {"Retry-After": "0"}),
        httpx.ConnectError("connection refused"),
        json_answer(201, SANDBOX),
    )
    sbx = compute(s).api.create_sandbox({})
    assert sbx["id"] == SBX
    assert len(s.calls) == 3
    assert len({c.headers["idempotency-key"] for c in s.calls}) == 1
    assert len({c.headers["x-request-id"] for c in s.calls}) == 1


def test_uses_the_callers_idempotency_key() -> None:
    s = scripted(json_answer(201, SANDBOX))
    compute(s).api.create_sandbox({}, idempotency_key="my-key-0123456789abcdef")
    assert s.calls[0].headers["idempotency-key"] == "my-key-0123456789abcdef"


def test_waits_a_retry_after_of_up_to_a_minute_and_no_more(monkeypatch: pytest.MonkeyPatch) -> None:
    waited: List[float] = []

    def wait(seconds: float) -> None:
        waited.append(seconds)

    monkeypatch.setattr("impulse_compute._transport_sync.sleep", wait)
    s = scripted(problem(503, "service_unavailable", {"retryable": True}, {"Retry-After": "60"}), json_answer(200, SANDBOX))
    compute(s).api.get_sandbox("demo")
    assert waited == [60.0]
    t = scripted(problem(503, "service_unavailable", {"retryable": True}, {"Retry-After": "61"}))
    with pytest.raises(ComputeError):
        compute(t).api.get_sandbox("demo")
    assert len(t.calls) == 1
    assert waited == [60.0]


def test_follows_retry_after_and_leaves_a_wait_over_a_minute_to_the_caller() -> None:
    s = scripted(problem(429, "rate_limited", {"retryable": True}, {"Retry-After": "0"}), json_answer(200, SANDBOX))
    compute(s).api.get_sandbox("demo")
    assert len(s.calls) == 2

    t = scripted(problem(429, "rate_limited", {"retryable": True, "retry_after": 120}, {"Retry-After": "120"}))
    with pytest.raises(ComputeError) as e:
        compute(t).api.get_sandbox("demo")
    assert e.value.code == "rate_limited"
    assert e.value.retry_after == 120
    assert len(t.calls) == 1


def test_never_retries_what_the_api_marks_not_retryable_whatever_its_status() -> None:
    s = scripted(problem(429, "quota_exceeded", {"retryable": False, "limit": {"name": "sandboxes", "value": 5}}))
    with pytest.raises(ComputeError) as e:
        compute(s).api.create_sandbox({})
    assert e.value.code == "quota_exceeded"
    assert e.value.limit == {"name": "sandboxes", "value": 5}
    assert len(s.calls) == 1


def test_retries_a_problem_marked_retryable_whatever_its_status() -> None:
    s = scripted(problem(500, "internal_error", {"retryable": True, "retry_after": 0}), empty())
    compute(s).api.destroy_sandbox("demo")
    assert len(s.calls) == 2


def test_maps_a_problems_fields() -> None:
    s = scripted(
        problem(
            422,
            "invalid_params",
            {
                "detail": "the sandbox refused the path",
                "request_id": "req_from_problem",
                "invalid_params": [{"name": "path", "code": "not_found"}],
                "resource_id": "sbx_x",
                "operation_id": "op_x",
            },
        )
    )
    with pytest.raises(ComputeError) as e:
        compute(s).api.stat_file("demo", path="/nope")
    err = e.value
    assert isinstance(err, ImpulseComputeError)
    assert err.status == 422
    assert err.code == "invalid_params"
    assert err.title == "invalid params"
    assert err.detail == "the sandbox refused the path"
    assert err.request_id == "req_from_problem"
    assert err.invalid_params == [{"name": "path", "code": "not_found"}]
    assert err.path_reason() == "not_found"
    assert err.resource_id == "sbx_x"
    assert err.operation_id == "op_x"
    assert err.retryable is False
    assert err.attempts == 1
    assert "invalid_params: the sandbox refused the path (422, request req_from_problem)" in str(err)


def test_makes_an_answer_that_is_not_a_problem_an_unexpected_response_retried_when_its_status_may_pass() -> None:
    def html() -> httpx.Response:
        return httpx.Response(502, text="<html><body>Bad gateway</body></html>", headers={"Content-Type": "text/html"})

    s = scripted(html(), html(), html())
    with pytest.raises(ComputeError) as e:
        compute(s).api.get_sandbox("demo")
    assert e.value.code == "unexpected_response"
    assert e.value.status == 502
    assert e.value.attempts == 3
    assert e.value.retryable is True
    assert "Bad gateway" in (e.value.detail or "")


def test_gives_up_on_a_connection_that_fails_after_its_retries() -> None:
    s = scripted(httpx.ConnectError("refused"), httpx.ConnectError("refused"))
    with pytest.raises(ComputeConnectionError) as e:
        compute(s, max_retries=1).api.get_sandbox("demo")
    assert e.value.attempts == 2
    assert e.value.timed_out is False


def test_times_out_a_call_with_no_answer() -> None:
    s = scripted(httpx.ReadTimeout("no answer"))
    with pytest.raises(ComputeConnectionError) as e:
        compute(s, max_retries=0).api.get_sandbox("demo")
    assert e.value.timed_out is True


def test_makes_again_a_call_whose_answer_was_cut_with_the_same_idempotency_key() -> None:
    s = scripted(streamed(['{"id":"sbx_'], cut=True, content_type="application/json"), json_answer(201, SANDBOX))
    sbx = compute(s).api.create_sandbox({})
    assert sbx["name"] == "demo"
    assert len(s.calls) == 2
    assert s.calls[0].headers["idempotency-key"] == s.calls[1].headers["idempotency-key"]


def test_sends_a_stream_once_never_retried() -> None:
    def body() -> Any:
        yield b"\x01\x02\x03"

    s = scripted(problem(503, "service_unavailable", {"retryable": True, "retry_after": 0}))
    with pytest.raises(ComputeError):
        compute(s).api.write_file("demo", body(), path="/f")
    assert len(s.calls) == 1
    assert s.calls[0].body == b"\x01\x02\x03"


def test_builds_a_query_absent_values_left_out_the_rest_escaped() -> None:
    s = scripted(json_answer(200, {"items": [], "next_cursor": None}), empty())
    c = compute(s)
    c.api.list_sandboxes(label="team=a b", cursor=None, limit=5)
    c.api.delete_file("demo", path="/tmp/a+b", recursive=True)
    assert s.calls[0].url.params.get("label") == "team=a b"
    assert s.calls[0].url.params.get("limit") == "5"
    assert "cursor" not in s.calls[0].url.params
    assert s.calls[1].url.params.get("path") == "/tmp/a+b"
    assert s.calls[1].url.params.get("recursive") == "true"


def test_escapes_path_parameters() -> None:
    s = scripted(json_answer(200, SANDBOX))
    compute(s).api.get_sandbox("a/b?c")
    assert s.calls[0].url.raw_path.decode() == "/compute/v1/sandboxes/a%2Fb%3Fc"


def test_reads_its_key_and_address_from_the_environment(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("COMPUTE_API_KEY", raising=False)
    monkeypatch.delenv("COMPUTE_API_URL", raising=False)
    with pytest.raises(ImpulseComputeError, match="COMPUTE_API_KEY"):
        Compute()
    monkeypatch.setenv("COMPUTE_API_KEY", "ck_env")
    monkeypatch.setenv("COMPUTE_API_URL", "https://elsewhere.test/v1//")
    s = scripted(json_answer(200, SANDBOX))
    c = Compute(http_client=httpx.Client(transport=httpx.MockTransport(s.handler)))
    c.api.get_sandbox("demo")
    assert str(s.calls[0].url) == "https://elsewhere.test/v1/sandboxes/demo"
    assert s.calls[0].headers["authorization"] == "Bearer ck_env"
    monkeypatch.delenv("COMPUTE_API_URL")
    t = scripted(json_answer(200, SANDBOX))
    Compute(http_client=httpx.Client(transport=httpx.MockTransport(t.handler))).api.get_sandbox("demo")
    assert str(t.calls[0].url) == "https://api.impulse.host/compute/v1/sandboxes/demo"


def test_sends_the_clients_headers_and_a_calls_own() -> None:
    s = scripted(json_answer(200, SANDBOX))
    compute(s, headers={"X-Team": "a"}).api.get_sandbox("demo", extra_headers={"X-Trace": "t1"})
    assert s.calls[0].headers["x-team"] == "a"
    assert s.calls[0].headers["x-trace"] == "t1"


def test_closes_only_the_client_it_made() -> None:
    mine = httpx.Client(transport=httpx.MockTransport(scripted().handler))
    with Compute(api_key="ck_test", http_client=mine):
        pass
    assert not mine.is_closed
    c = Compute(api_key="ck_test")
    c.close()
    assert c._transport._client.is_closed


def test_is_the_version_the_package_says() -> None:
    pyproject = (Path(__file__).resolve().parent.parent / "pyproject.toml").read_text()
    assert f'version = "{__version__}"' in pyproject


# Commands.


def test_run_waits_in_one_call_a_string_under_bin_sh() -> None:
    s = scripted(json_answer(201, exec_info(state="exited", exit_code=0, stdout="hi\n", stderr="", truncated=False)))
    r = sandbox(s).commands.run("echo hi", cwd="/srv", env={"A": "1"}, user="app", timeout=10)
    assert s.calls[0].json == {
        "command": ["/bin/sh", "-c", "echo hi"],
        "cwd": "/srv",
        "env": {"A": "1"},
        "user": "app",
        "wait": True,
        "timeout_seconds": 10,
    }
    assert s.calls[0].path == f"{SBX_PATH}/exec"
    assert (r.exit_code, r.stdout, r.stderr, r.state, r.truncated) == (0, "hi\n", "", "exited", False)


def test_run_runs_a_list_as_it_is() -> None:
    s = scripted(json_answer(201, exec_info(state="exited", exit_code=0, stdout="", stderr="")))
    sandbox(s).commands.run(["ls", "-la", "a b"])
    assert s.calls[0].json["command"] == ["ls", "-la", "a b"]


def test_run_gives_a_command_that_waits_as_long_as_it_may_run_past_the_clients_timeout() -> None:
    s = scripted(json_answer(201, exec_info(state="exited", exit_code=0, stdout="", stderr="")))
    sandbox(s).commands.run("true", timeout=1000)
    assert s.calls[0].read_timeout == 1000 + 150


def test_run_streams_a_command_longer_than_the_api_waits_for_one() -> None:
    s = scripted(json_answer(201, exec_info()), streamed([record(1, "stdout", "x"), exit_event(state="exited", exit_code=0)]))
    r = sandbox(s).commands.run("long", timeout=7200)
    assert s.calls[0].json == {"command": ["/bin/sh", "-c", "long"], "timeout_seconds": 7200}
    assert r.stdout == "x"


def test_run_keeps_up_to_1_mib_of_each_stream_and_says_so_past_it() -> None:
    big = "y" * (700 * 1024)
    s = scripted(json_answer(201, exec_info()), streamed([record(1, "stdout", big), record(2, "stdout", big), exit_event(state="exited", exit_code=0)]))
    seen: List[str] = []
    r = sandbox(s).commands.run("x", on_stdout=seen.append)
    assert len(r.stdout) == 1 << 20
    assert len("".join(seen)) == 2 * len(big)
    assert r.truncated is True


def test_run_says_truncated_when_a_retrys_answer_has_lost_the_output_to_its_first_attempt() -> None:
    s = scripted(httpx.ConnectError("refused"), json_answer(201, exec_info(state="exited", exit_code=0, stdout=None, stderr=None)))
    r = sandbox(s).commands.run("true")
    assert r.truncated is True
    assert r.stdout == ""
    assert s.calls[0].headers["idempotency-key"] == s.calls[1].headers["idempotency-key"]


def test_run_leaves_a_non_zero_exit_to_the_result_unless_checked() -> None:
    def failed() -> httpx.Response:
        return json_answer(201, exec_info(state="exited", exit_code=3, stdout="", stderr="boom\n"))

    s = scripted(failed(), failed())
    sb = sandbox(s)
    assert (sb.commands.run("exit 3")).exit_code == 3
    with pytest.raises(CommandExitError, match="exited 3: boom") as e:
        sb.commands.run("exit 3", check=True)
    assert e.value.exit_code == 3


def test_run_streams_output_to_callbacks_and_keeps_it_for_the_result() -> None:
    s = scripted(
        json_answer(201, exec_info()),
        streamed(
            [
                record(1, "stdout", "hel"),
                ": keep-alive\n\n",
                record(2, "stderr", "warn\n"),
                record(3, "stdout", "lo\n"),
                exit_event(state="exited", exit_code=0),
            ]
        ),
    )
    out: List[str] = []
    err: List[str] = []
    r = sandbox(s).commands.run("x", on_stdout=out.append, on_stderr=err.append, request_timeout=2)
    assert "wait" not in s.calls[0].json
    assert s.calls[1].path == f"{SBX_PATH}/exec/{EXE}/output"
    # A quiet stream sends a keep-alive within half a minute: its own idle limit, not the request's.
    assert (s.calls[0].read_timeout, s.calls[1].read_timeout) == (2, 90)
    assert "last-event-id" not in s.calls[1].headers
    assert out == ["hel", "lo\n"]
    assert err == ["warn\n"]
    assert (r.stdout, r.stderr, r.exit_code, r.truncated) == ("hello\n", "warn\n", 0, False)


def test_run_decodes_text_split_across_records() -> None:
    b = "é".encode()
    s = scripted(json_answer(201, exec_info()), streamed([record(1, "stdout", b[:1]), record(2, "stdout", b[1:]), exit_event(state="exited", exit_code=0)]))
    out: List[str] = []
    r = sandbox(s).commands.run("x", on_stdout=out.append)
    assert "".join(out) == "é"
    assert r.stdout == "é"


def test_run_resumes_a_cut_stream_after_the_last_record_and_says_truncated_after_a_gap() -> None:
    s = scripted(
        json_answer(201, exec_info()),
        streamed([record(1, "stdout", "a")], cut=True),
        streamed(['event: gap\ndata: {"after_seq":1,"next_seq":3}\n\n', record(3, "stdout", "c"), exit_event(state="exited", exit_code=0)]),
    )
    r = sandbox(s).commands.run("x", on_stdout=lambda t: None)
    assert s.calls[2].headers["last-event-id"] == "1"
    assert r.stdout == "ac"
    assert r.truncated is True


def test_run_resumes_after_an_error_event_that_a_new_stream_can_mend() -> None:
    s = scripted(
        json_answer(201, exec_info()),
        streamed([record(1, "stdout", "a"), 'event: error\ndata: {"code":"lifecycle_conflict","message":"the sandbox was suspended"}\n\n']),
        # A record read already, sent again, is not taken twice.
        streamed([record(1, "stdout", "a"), record(2, "stdout", "b"), exit_event(state="exited", exit_code=0)]),
    )
    r = sandbox(s).commands.run("x", on_stdout=lambda t: None)
    assert r.stdout == "ab"
    assert s.calls[2].headers["last-event-id"] == "1"


def test_run_stops_at_an_error_event_no_new_stream_can_mend() -> None:
    s = scripted(json_answer(201, exec_info()), streamed(['event: error\ndata: {"code":"unauthenticated","message":"the key was revoked"}\n\n']))
    with pytest.raises(ComputeError) as e:
        sandbox(s).commands.run("x", on_stdout=lambda t: None)
    assert (e.value.code, e.value.status, e.value.detail) == ("unauthenticated", 401, "the key was revoked")


def test_run_stops_a_stream_that_keeps_failing_at_once_after_its_retries() -> None:
    s = scripted(json_answer(201, exec_info()), streamed([], cut=True), streamed([], cut=True))
    with pytest.raises(ComputeConnectionError, match="cut"):
        sandbox(s, max_retries=1).commands.run("x", on_stdout=lambda t: None)
    assert len(s.calls) == 3


def test_run_writes_input_whole_the_rest_again_when_the_command_took_part_then_closes_it() -> None:
    s = routed(
        {
            "/exec": [json_answer(201, exec_info(stdin=True))],
            "/output": [streamed([record(1, "stdout", "done\n"), exit_event(state="exited", exit_code=0)])],
            "/input": [
                json_answer(200, {"accepted": 3, "written": 3, "closed": False}),
                json_answer(200, {"accepted": 2, "written": 5, "closed": False}),
                json_answer(200, {"accepted": 0, "written": 5, "closed": True}),
            ],
        }
    )
    r = sandbox(s).commands.run("cat", stdin="hello")
    assert s.calls[0].json["stdin"] is True
    writes = [c.json for c in s.calls if c.path.endswith("/input")]
    assert writes == [{"data": base64.b64encode(b"hello").decode()}, {"data": base64.b64encode(b"lo").decode()}, {"close": True}]
    assert r.stdout == "done\n"
    assert not [c for c in s.calls if c.path.endswith("/signal")], "a command whose input was written is never signalled"


def test_run_ends_a_command_whose_input_cannot_be_written_and_says_why() -> None:
    killed = threading.Event()

    def signal(request: httpx.Request) -> httpx.Response:
        if json.loads(request.content)["signal"] == "KILL":
            killed.set()
        return empty()

    s = routed(
        {
            "/exec": [json_answer(201, exec_info(stdin=True))],
            "/output": [streamed([], until=killed, after=[exit_event(state="killed", signal="KILL")])],
            "/input": [problem(403, "permission_denied", {"detail": "the key may not"})],
            "/signal": [signal],
        }
    )
    with pytest.raises(ComputeError) as e:
        sandbox(s).commands.run("cat", stdin="x")
    assert e.value.code == "permission_denied"
    assert killed.is_set()


def test_run_stops_writing_input_when_the_output_cannot_be_read() -> None:
    def stall() -> httpx.Response:
        return json_answer(200, {"accepted": 0, "written": 0, "closed": False})

    s = routed(
        {
            "/exec": [json_answer(201, exec_info(stdin=True))],
            "/output": [streamed(['event: error\ndata: {"code":"unauthenticated","message":"the key was revoked"}\n\n'])],
            "/input": [stall() for _ in range(50)],
        }
    )
    began = time.monotonic()
    with pytest.raises(ComputeError) as e:
        sandbox(s).commands.run("cat", stdin="x")
    assert e.value.code == "unauthenticated"
    assert time.monotonic() - began < 1.5, "the run waited for its input's writer"
    writes = len([c for c in s.calls if c.path.endswith("/input")])
    sleep(1.5)
    assert len([c for c in s.calls if c.path.endswith("/input")]) <= writes + 1, "input written after the read failed"
    assert not [c for c in s.calls if c.path.endswith("/signal")]


def test_run_ignores_input_refused_because_the_command_ended() -> None:
    s = routed(
        {
            "/exec": [json_answer(201, exec_info(stdin=True))],
            "/output": [streamed([exit_event(state="exited", exit_code=0)])],
            "/input": [problem(409, "lifecycle_conflict", {"detail": "the command has ended"})],
        }
    )
    r = sandbox(s).commands.run("true", stdin="unread")
    assert r.exit_code == 0


def test_start_reads_events_by_iteration_and_the_result_after() -> None:
    s = scripted(
        json_answer(201, exec_info(tty=True, stdin=True)),
        streamed([record(1, "tty", "$ "), exit_event(state="killed", signal="KILL", exit_code=None)]),
    )
    h = sandbox(s).commands.start("bash", tty={"rows": 30, "cols": 100}, stdin=True, timeout=1.5)
    assert s.calls[0].json == {"command": ["/bin/sh", "-c", "bash"], "stdin": True, "tty": True, "tty_size": {"rows": 30, "cols": 100}, "timeout_seconds": 2}
    types = []
    for ev in h:
        types.append(ev.type)
    assert types == ["stdout", "exit"]
    r = h.wait()
    assert (r.stdout, r.state, r.signal, r.exit_code) == ("$ ", "killed", "KILL", None)


def test_start_leaves_the_stream_to_wait_when_an_iteration_stops_early() -> None:
    s = scripted(json_answer(201, exec_info()), streamed([record(1, "stdout", "a"), record(2, "stdout", "b"), exit_event(state="exited", exit_code=0)]))
    h = sandbox(s).commands.start("x")
    for ev in h:
        assert ev.type == "stdout"
        break
    r = h.wait()
    assert len(s.calls) == 2
    assert (r.stdout, r.truncated) == ("ab", False)


def test_start_resumes_after_the_last_record_read_once_disconnected() -> None:
    s = scripted(
        json_answer(201, exec_info()),
        streamed([record(1, "stdout", "a"), record(2, "stdout", "b")]),
        streamed(['event: gap\ndata: {"after_seq":1,"next_seq":3}\n\n', record(3, "stdout", "c"), exit_event(state="exited", exit_code=0)]),
    )
    h = sandbox(s).commands.start("x")
    for ev in h:
        assert ev.type == "stdout"
        break
    h.disconnect()
    r = h.wait()
    assert s.calls[2].headers["last-event-id"] == "1"
    assert (r.stdout, r.truncated) == ("ac", True)


def test_start_signals_resizes_and_closes_input() -> None:
    s = scripted(json_answer(201, exec_info(tty=True, stdin=True)), empty(), empty(), json_answer(200, {"accepted": 0, "written": 0, "closed": True}))
    h = sandbox(s).commands.start("bash", tty=True, stdin=True)
    h.kill("INT")
    h.resize(50, 132)
    h.close_stdin()
    assert [(c.path.rsplit("/", 1)[1], c.json) for c in s.calls[1:]] == [
        ("signal", {"signal": "INT"}),
        ("resize", {"rows": 50, "cols": 132}),
        ("input", {"close": True}),
    ]
    assert "tty_size" not in s.calls[0].json


def test_disconnect_ends_a_wait_under_way_and_a_later_wait_resumes() -> None:
    first = streamed([record(1, "stdout", "a")], hold=5)
    s = scripted(json_answer(201, exec_info()), first, streamed([record(2, "stdout", "b"), exit_event(state="exited", exit_code=0)]))
    seen = Flag()
    h = sandbox(s).commands.start("x", on_stdout=lambda t: seen.set())

    def disconnect() -> None:
        while not seen.is_set():
            sleep(0.005)
        h.disconnect()

    began = time.monotonic()
    with pytest.raises(DisconnectedError):
        alongside(disconnect, h.wait, Flag())
    # At the stream's next keep-alive, not once it ends (it would have sent them for 5 s).
    assert time.monotonic() - began < 2
    assert closed(first)
    r = h.wait()
    assert s.calls[2].headers["last-event-id"] == "1"
    assert r.stdout == "ab"


def test_disconnect_closes_a_stream_no_read_is_waiting_on() -> None:
    first = streamed([record(1, "stdout", "a")], hold=5)
    s = scripted(json_answer(201, exec_info()), first, streamed([record(2, "stdout", "b"), exit_event(state="exited", exit_code=0)]))
    h = sandbox(s).commands.start("x")
    for ev in h:
        break
    h.disconnect()
    assert closed(first)
    r = h.wait()
    assert (r.stdout, s.calls[2].headers["last-event-id"]) == ("ab", "1")


def test_wait_lets_go_of_the_stream_once_the_command_has_ended() -> None:
    out = streamed([exit_event(state="exited", exit_code=0)], hold=5)
    s = scripted(json_answer(201, exec_info()), out)
    h = sandbox(s).commands.start("x")
    h.wait()
    assert closed(out)


def test_wait_again_after_a_wait_that_failed_after_the_last_record_read() -> None:
    s = scripted(
        json_answer(201, exec_info()),
        # A cut after output resumes at once; one with none, with no retries left, fails the wait.
        streamed([record(1, "stdout", "a")], cut=True),
        streamed([], cut=True),
        streamed([record(2, "stdout", "b"), exit_event(state="exited", exit_code=0)]),
    )
    h = sandbox(s, max_retries=0).commands.start("x")
    with pytest.raises(ComputeConnectionError, match="cut"):
        h.wait()
    r = h.wait()
    assert [c.headers.get("last-event-id") for c in s.calls[1:]] == [None, "1", "1"]
    assert r.stdout == "ab"


def test_connect_reads_a_command_already_started() -> None:
    s = scripted(json_answer(200, exec_info()), streamed([exit_event(state="exited", exit_code=0)]))
    h = sandbox(s).commands.connect(EXE)
    assert h.id == EXE
    assert (h.wait()).exit_code == 0


# Files.


def test_files_write_text_with_its_sha256_and_read_bytes_back() -> None:
    s = scripted(empty(), httpx.Response(200, content=b"hi"))
    sb = sandbox(s)
    sb.files.write("/srv/app/a.txt", "hi", user="app")
    w = s.calls[0]
    assert w.method == "PUT"
    assert w.path == f"{SBX_PATH}/files"
    assert w.url.params.get("path") == "/srv/app/a.txt"
    assert w.url.params.get("user") == "app"
    assert w.headers["content-type"] == "application/octet-stream"
    assert w.headers["content-digest"] == "sha-256=:j0NDRmSPa5bfid2pAcUXaxCm2Dlh3TwayItZstwyeqQ=:"
    assert w.headers["idempotency-key"]
    assert w.body == b"hi"
    assert sb.files.read_text("/srv/app/a.txt") == "hi"


def test_files_write_a_file_as_it_comes_without_a_digest() -> None:
    s = scripted(empty())
    sandbox(s).files.write("/f", io.BytesIO(b"\x00" * 70000))
    assert "content-digest" not in s.calls[0].headers
    assert s.calls[0].body == b"\x00" * 70000


def test_files_read_a_file_again_when_its_transfer_was_cut() -> None:
    def cut() -> httpx.Response:
        return streamed(["par"], cut=True, content_type="application/octet-stream")

    s = scripted(cut(), httpx.Response(200, content=b"whole"))
    assert sandbox(s).files.read_text("/f") == "whole"
    assert len(s.calls) == 2

    t = scripted(cut(), cut())
    with pytest.raises(ComputeConnectionError) as e:
        sandbox(t, max_retries=1).files.read("/f")
    assert e.value.attempts == 2


def test_files_say_whether_a_path_exists() -> None:
    entry = {
        "name": "a",
        "path": "/a",
        "type": "file",
        "size_bytes": 2,
        "mode": 420,
        "uid": 0,
        "gid": 0,
        "owner": "root",
        "group": "root",
        "modified_at": "2026-11-01T10:00:00.123456789Z",
        "symlink_target": None,
    }
    s = scripted(
        json_answer(200, entry),
        problem(422, "invalid_params", {"invalid_params": [{"name": "path", "code": "not_found"}]}),
        problem(422, "invalid_params", {"invalid_params": [{"name": "path", "code": "permission_denied"}]}),
    )
    sb = sandbox(s)
    assert sb.files.exists("/a") is True
    assert sb.files.exists("/b") is False
    with pytest.raises(ComputeError) as e:
        sb.files.exists("/root/c")
    assert e.value.path_reason() == "permission_denied"


def test_files_list_a_directory_as_file_info() -> None:
    s = scripted(
        json_answer(
            200,
            {
                "path": "/srv",
                "entries": [
                    {
                        "name": "l",
                        "path": "/srv/l",
                        "type": "symlink",
                        "size_bytes": 4,
                        "mode": 511,
                        "uid": 1000,
                        "gid": 1000,
                        "owner": "app",
                        "group": "app",
                        "modified_at": "2026-11-01T10:00:00.123456789Z",
                        "symlink_target": "/etc",
                    }
                ],
                "unlisted": 1,
                "partial": False,
            },
        )
    )
    listing = sandbox(s).files.list("/srv")
    assert (listing.path, listing.unlisted, listing.partial) == ("/srv", 1, False)
    e = listing.entries[0]
    assert (e.name, e.type, e.size, e.mode, e.owner, e.symlink_target) == ("l", "symlink", 4, 511, "app", "/etc")
    assert e.modified_at == datetime(2026, 11, 1, 10, 0, 0, 123456, tzinfo=timezone.utc)


def test_files_remove_make_and_rename() -> None:
    s = scripted(empty(), json_answer(201, {"created": True}), json_answer(200, {"created": False}), empty(), empty())
    sb = sandbox(s)
    sb.files.remove("/d", recursive=True)
    assert sb.files.mkdir("/d/e", parents=False) is True
    assert sb.files.mkdir("/d/e") is False
    sb.files.rename("/a", "/b", overwrite=False)
    sb.files.rename("/b", "/c")
    assert s.calls[0].method == "DELETE"
    assert dict(s.calls[0].url.params) == {"path": "/d", "recursive": "true"}
    assert s.calls[1].json == {"path": "/d/e", "parents": False}
    assert s.calls[2].json == {"path": "/d/e"}
    assert s.calls[3].json == {"from": "/a", "to": "/b", "overwrite": False}
    assert s.calls[4].json == {"from": "/b", "to": "/c"}


# Ports.

EXPOSED: Dict[str, Any] = {
    "port": 3000,
    "url": "https://3000-demo.sbx.impulse.run",
    "public": False,
    "created_at": "2026-11-01T11:00:00Z",
    "access_token": "tok_1",
    "token_expires_at": "2026-11-01T12:00:00Z",
}


def test_ports_expose_a_port_with_the_header_its_token_goes_in() -> None:
    s = scripted(json_answer(201, EXPOSED))
    p = sandbox(s).ports.expose(3000, token_ttl=3600)
    assert s.calls[0].json == {"port": 3000, "token_ttl": "3600s"}
    assert p.url == EXPOSED["url"]
    assert p.access_token == "tok_1"
    assert p.token_expires_at == datetime(2026, 11, 1, 12, tzinfo=timezone.utc)
    assert p.headers() == {PREVIEW_TOKEN_HEADER: "tok_1"}
    assert PREVIEW_TOKEN_HEADER == "Impulse-Preview-Token"


def test_ports_recover_a_token_a_retry_was_told_was_already_issued_by_rotating_it() -> None:
    s = scripted(httpx.ConnectError("refused"), problem(409, "secret_already_issued"), json_answer(200, {**EXPOSED, "access_token": "tok_2"}))
    p = sandbox(s).ports.expose(3000, token_ttl="1h")
    assert p.access_token == "tok_2"
    assert s.calls[2].path == f"{SBX_PATH}/ports/3000/actions/rotate-token"
    assert s.calls[2].json == {"token_ttl": "1h"}
    assert s.calls[2].headers["idempotency-key"] != s.calls[1].headers["idempotency-key"]


def test_ports_never_recover_on_a_first_attempt() -> None:
    s = scripted(problem(409, "secret_already_issued"))
    with pytest.raises(ComputeError) as e:
        sandbox(s).ports.expose(3000)
    assert e.value.code == "secret_already_issued"
    assert len(s.calls) == 1


def test_ports_list_rotate_and_unexpose() -> None:
    pub = {"port": 8080, "url": "https://8080-demo.sbx.impulse.run", "public": True, "created_at": "2026-11-01T11:00:00Z"}
    s = scripted(json_answer(200, {"items": [pub]}), json_answer(200, {**EXPOSED, "access_token": "tok_3"}), empty())
    sb = sandbox(s)
    (p,) = sb.ports.list()
    assert (p.public, p.access_token, p.headers()) == (True, None, {})
    assert (sb.ports.rotate_token(3000)).access_token == "tok_3"
    assert s.calls[1].json == {}
    sb.ports.unexpose(3000)
    assert s.calls[2].method == "DELETE"


# Sandboxes.


def test_sandboxes_create_one_from_the_apis_fields() -> None:
    s = scripted(json_answer(201, SANDBOX))
    sb = compute(s).sandboxes.create(
        template="node",
        name="demo",
        ttl=timedelta(seconds=90.5),
        idle_suspend=False,
        vcpu=2,
        memory_mb=1024,
        env={"A": "1"},
        secrets=["DB_URL"],
        firewall_policy="open",
        labels={"team": "a"},
        idempotency_key="create-demo-0123456789",
    )
    assert s.calls[0].json == {
        "template": "node",
        "name": "demo",
        "ttl": "91s",
        "idle_suspend": None,
        "vcpu": 2,
        "memory_mb": 1024,
        "env": {"A": "1"},
        "secrets": ["DB_URL"],
        "firewall_policy": "open",
        "labels": {"team": "a"},
    }
    assert s.calls[0].headers["idempotency-key"] == "create-demo-0123456789"
    assert (sb.id, sb.state) == (SBX, "running")
    assert sb.expires_at == datetime(2026, 11, 1, 12, tzinfo=timezone.utc)

    t = scripted(json_answer(201, SANDBOX))
    compute(t).sandboxes.create(ttl=600, idle_suspend="5m")
    assert t.calls[0].json == {"ttl": "600s", "idle_suspend": "5m"}


def test_sandboxes_create_a_scoped_one() -> None:
    scoped = {
        **SANDBOX,
        "bindings": [{"binding": "agent-data", "prefix": "runs/1/", "access": "read_only", "generation": "3"}],
        "act_as": {"auth_binding": "users", "user_id": "user-1", "expires_at": "2026-11-01T11:30:00Z"},
    }
    s = scripted(json_answer(201, scoped), json_answer(201, SANDBOX))
    c = compute(s)
    sb = c.sandboxes.create(
        grant={"binding": "agent-data", "prefix": "runs/1/"},
        act_as={"auth_binding": "users", "user_access_token": "eyJ.token"},
    )
    assert s.calls[0].json == {
        "bindings": [{"binding": "agent-data", "prefix": "runs/1/"}],
        "act_as": {"auth_binding": "users", "user_access_token": "eyJ.token"},
    }
    assert sb.grant == scoped["bindings"][0]
    assert sb.act_as == scoped["act_as"]
    c.sandboxes.create(grant={"binding": "agent-data", "prefix": "runs/2/", "access": "read_write"})
    assert s.calls[1].json == {"bindings": [{"binding": "agent-data", "prefix": "runs/2/", "access": "read_write"}]}


def test_sandboxes_replace_and_drop_what_it_acts_as() -> None:
    acting = {**SANDBOX, "act_as": {"auth_binding": "users", "user_id": "user-1", "expires_at": "2026-11-01T11:30:00Z"}}
    s = scripted(
        json_answer(200, acting),
        json_answer(200, {**acting, "act_as": {**acting["act_as"], "expires_at": "2026-11-01T11:50:00Z"}}),
        json_answer(200, {**acting, "act_as": {**acting["act_as"], "expires_at": None}}),
        json_answer(200, acting),
    )
    sb = compute(s).sandboxes.get("demo")
    sb.replace_act_as("eyJ.fresh", idempotency_key="replace-0123456789abcdef")
    assert s.calls[1].json == {"auth_binding": "users", "user_access_token": "eyJ.fresh"}
    assert s.calls[1].headers["idempotency-key"] == "replace-0123456789abcdef"
    assert sb.act_as is not None and sb.act_as["expires_at"] == "2026-11-01T11:50:00Z"
    sb.drop_act_as()
    assert sb.act_as is not None and sb.act_as["expires_at"] is None
    sb.replace_act_as("eyJ.other", auth_binding="staff")
    assert s.calls[3].json == {"auth_binding": "staff", "user_access_token": "eyJ.other"}
    assert [f"{c.method} {c.path.replace(SBX_PATH, '~')}" for c in s.calls] == [
        "GET /compute/v1/sandboxes/demo",
        "PUT ~/act_as",
        "DELETE ~/act_as",
        "PUT ~/act_as",
    ]
    # A sandbox made without act_as: refused before anything is sent.
    none = scripted(json_answer(200, SANDBOX))
    plain = compute(none).sandboxes.get("demo")
    assert (plain.act_as, plain.grant) == (None, None)
    with pytest.raises(TypeError):
        plain.replace_act_as("eyJ.x")
    assert len(none.calls) == 1


def test_sandboxes_list_every_page() -> None:
    one = {**SANDBOX, "id": "sbx_1", "name": "one"}
    two = {**SANDBOX, "id": "sbx_2", "name": "two"}
    s = scripted(json_answer(200, {"items": [one], "next_cursor": "c1"}), json_answer(200, {"items": [two], "next_cursor": None}))
    names = []
    for sb in compute(s).sandboxes.list(label="team=a", page_size=1):
        names.append(sb.name)
    assert names == ["one", "two"]
    assert dict(s.calls[0].url.params) == {"limit": "1", "label": "team=a"}
    assert s.calls[1].url.params.get("cursor") == "c1"


def test_sandboxes_follow_the_sandbox_through_its_life() -> None:
    s = scripted(
        json_answer(200, SANDBOX),
        json_answer(200, {**SANDBOX, "state": "suspended"}),
        json_answer(200, SANDBOX),
        json_answer(200, {**SANDBOX, "expires_at": "2026-11-01T13:00:00Z"}),
        empty(),
    )
    sb = compute(s).sandboxes.get("demo")
    assert (sb.suspend()).state == "suspended"
    assert (sb.resume()).state == "running"
    sb.extend("1h")
    assert s.calls[3].json == {"ttl": "1h"}
    assert sb.expires_at == datetime(2026, 11, 1, 13, tzinfo=timezone.utc)
    sb.destroy()
    assert [f"{c.method} {c.path.replace(SBX_PATH, '~')}" for c in s.calls] == [
        "GET /compute/v1/sandboxes/demo",
        "POST ~/actions/suspend",
        "POST ~/actions/resume",
        "POST ~/actions/extend",
        "DELETE ~",
    ]


def test_sandboxes_raise_the_apis_404() -> None:
    s = scripted(problem(404, "resource_not_found", {"detail": "no such sandbox"}))
    with pytest.raises(ComputeError) as e:
        compute(s).sandboxes.get("gone")
    assert (e.value.status, e.value.code) == (404, "resource_not_found")


# Operations and templates.


def operation(state: str, **extra: Any) -> Dict[str, Any]:
    return {
        "id": "op_1",
        "kind": "template.build",
        "state": state,
        "terminal": state in ("succeeded", "failed"),
        "accepted_at": "2026-11-01T11:00:00Z",
        "updated_at": "2026-11-01T11:00:00Z",
        **extra,
    }


def test_templates_build_one_and_wait_for_it(monkeypatch: pytest.MonkeyPatch) -> None:
    tpl = {"name": "py", "kind": "custom", "state": "ready", "user": "root"}
    s = scripted(json_answer(202, operation("queued")), json_answer(200, operation("running")), json_answer(200, operation("succeeded")), json_answer(200, tpl))
    c = compute(s)
    monkeypatch.setattr(sys.modules[type(c.operations).__module__], "sleep", _no_wait)
    t = c.templates.build("py", upload="upl_1", dockerfile_path="docker/Dockerfile")
    assert s.calls[0].json == {"name": "py", "source": {"upload": "upl_1", "dockerfile_path": "docker/Dockerfile"}}
    assert s.calls[1].path == "/compute/v1/operations/op_1"
    assert t["state"] == "ready"


def test_templates_refuse_a_build_from_both_an_upload_and_an_image_or_neither() -> None:
    c = compute(scripted())
    with pytest.raises(TypeError):
        c.templates.build("x")
    with pytest.raises(TypeError):
        c.templates.build("x", upload="u", image="i")


def test_operations_say_why_one_failed_and_when_a_wait_ran_out() -> None:
    s = scripted(json_answer(200, operation("failed", reason_code="build_failed")))
    with pytest.raises(OperationFailedError) as e:
        compute(s).operations.wait("op_1")
    assert e.value.reason_code == "build_failed"

    t = scripted()
    with pytest.raises(OperationTimeoutError) as late:
        compute(t).operations.wait(cast(Any, operation("running")), timeout=0)
    assert late.value.operation["state"] == "running"


def _no_wait(seconds: float) -> None:
    return None
