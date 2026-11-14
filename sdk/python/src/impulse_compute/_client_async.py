"""The async client and its helpers.

The sync client (_client_sync) is made from this one by scripts/unasync.py: edit this file, then run it.
"""

from __future__ import annotations

import codecs
import json
import time
from datetime import datetime
from typing import Any, AsyncIterator, Callable, Dict, List, Mapping, Optional, Sequence, Union, cast

import httpx

from . import _core
from ._core import Body, Duration
from ._errors import (
    CommandExitError,
    ComputeConnectionError,
    ComputeError,
    DisconnectedError,
    OperationFailedError,
    OperationTimeoutError,
    status_of,
)
from ._generated import (
    AsyncApi,
    CreateTemplateRequest,
    Environment,
    ExecCreate,
    ExecSession,
    Operation,
    SandboxActAs,
    SandboxBindingRef,
    SandboxCreate,
    SandboxCreateActAs,
    SandboxGrant,
    Template,
)
from ._generated import Sandbox as SandboxInfo
from ._models import CommandEvent, CommandResult, FileInfo, Listing, Preview
from ._sse import EventParser
from ._support_async import Flag, Lock, alongside, file_chunks, sleep
from ._transport_async import AsyncTransport

#: A command: a string runs under /bin/sh -c, a list as it is.
Command = Union[str, Sequence[str]]


class AsyncCompute:
    """The ImpulseCompute client."""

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
        """
        :param api_key: the API key (``COMPUTE_API_KEY`` when not given).
        :param base_url: the API's base URL (``COMPUTE_API_URL`` when not given, else the public API).
        :param timeout: how long a call waits for its answer, in seconds.
        :param max_retries: how many times a call that failed for a passing reason is tried again.
        :param http_client: an httpx client to use in place of the SDK's own.
        :param headers: headers sent with every call.
        """
        self._transport = AsyncTransport(
            api_key=api_key, base_url=base_url, timeout=timeout, max_retries=max_retries, http_client=http_client, headers=headers
        )
        #: One method per API operation, for what the helpers do not cover.
        self.api = AsyncApi(self._transport)
        self.operations = AsyncOperations(self.api)
        self.sandboxes = AsyncSandboxes(self.api, self._transport)
        self.templates = AsyncTemplates(self.api, self.operations)

    async def environment(self, *, request_timeout: Optional[float] = None) -> Environment:
        """The environment the API key belongs to: its plan, limits and egress addresses."""
        return await self.api.get_environment(timeout=request_timeout)

    async def aclose(self) -> None:
        """Closes the client's connections (a client given as http_client is the caller's to close)."""
        await self._transport.aclose()

    async def __aenter__(self) -> AsyncCompute:
        return self

    async def __aexit__(self, *exc: object) -> None:
        await self.aclose()


class AsyncOperations:
    """Operations: the work an asynchronous call started."""

    def __init__(self, api: AsyncApi) -> None:
        self._api = api

    async def get(self, id: str, *, request_timeout: Optional[float] = None) -> Operation:
        return await self._api.get_operation(id, timeout=request_timeout)

    async def wait(self, operation: Union[Operation, str], *, timeout: float = 600.0) -> Operation:
        """Waits for an operation to end: its last state when it succeeded, OperationFailedError when it failed.

        :param timeout: how long to wait, in seconds (OperationTimeoutError past it).
        """
        began = time.monotonic()
        op = await self.get(operation) if isinstance(operation, str) else operation
        interval = 0.5
        while not op["terminal"]:
            left = timeout - (time.monotonic() - began)
            if left <= 0:
                raise OperationTimeoutError(op, timeout)
            await sleep(min(interval, left))
            interval = min(interval * 1.5, 5.0)
            op = await self.get(op["id"])
        if op["state"] == "failed":
            raise OperationFailedError(op)
        return op


class AsyncTemplates:
    """Templates: what sandboxes are made from."""

    def __init__(self, api: AsyncApi, operations: AsyncOperations) -> None:
        self._api = api
        self._operations = operations

    async def list(self, *, request_timeout: Optional[float] = None) -> List[Template]:
        """The built-in templates and yours."""
        return (await self._api.list_templates(timeout=request_timeout))["items"]

    async def get(self, ref: str, *, request_timeout: Optional[float] = None) -> Template:
        return await self._api.get_template(ref, timeout=request_timeout)

    async def delete(self, ref: str, *, request_timeout: Optional[float] = None) -> None:
        await self._api.delete_template(ref, timeout=request_timeout)

    async def build(
        self,
        name: str,
        *,
        upload: Optional[str] = None,
        dockerfile_path: Optional[str] = None,
        root: Optional[str] = None,
        image: Optional[str] = None,
        registry_secret: Optional[str] = None,
        user: Optional[str] = None,
        description: Optional[str] = None,
        timeout: float = 1800.0,
        idempotency_key: Optional[str] = None,
        request_timeout: Optional[float] = None,
    ) -> Template:
        """Builds a template from an upload or an image, and waits for it: OperationFailedError when the build fails.

        A name the environment has rebuilds that template, which serves creates as it was until the new one is built.

        :param upload: an upload's ID: a packed source tree, built with its Dockerfile.
        :param dockerfile_path: the Dockerfile's path in the upload (default: Dockerfile).
        :param root: the directory within the upload to build from (default: its top).
        :param image: an OCI image (linux/amd64) to build from instead: ``name:tag`` or ``name@sha256:…``.
        :param registry_secret: one of the environment's secrets holding ``username:password`` to pull the image with.
        :param user: the user a sandbox's commands and files act as by default (default: root).
        :param timeout: how long to wait for the build, in seconds.
        """
        if (upload is None) == (image is None):
            raise TypeError("a template is built from an upload or an image: one of them")
        source: Dict[str, Any] = (
            _without_none({"upload": upload, "dockerfile_path": dockerfile_path, "root": root})
            if upload is not None
            else _without_none({"image": image, "registry_secret": registry_secret})
        )
        body = cast(CreateTemplateRequest, _without_none({"name": name, "source": source, "user": user, "description": description}))
        op = await self._api.create_template(body, idempotency_key=idempotency_key, timeout=request_timeout)
        await self._operations.wait(op, timeout=timeout)
        return await self.get(name, request_timeout=request_timeout)


class AsyncSandboxes:
    """An environment's sandboxes."""

    def __init__(self, api: AsyncApi, transport: AsyncTransport) -> None:
        self._api = api
        self._transport = transport

    async def create(
        self,
        *,
        template: Optional[str] = None,
        name: Optional[str] = None,
        ttl: Optional[Duration] = None,
        idle_suspend: Union[Duration, None, bool] = None,
        vcpu: Optional[float] = None,
        memory_mb: Optional[int] = None,
        env: Optional[Mapping[str, str]] = None,
        secrets: Optional[List[str]] = None,
        firewall_policy: Optional[str] = None,
        labels: Optional[Mapping[str, str]] = None,
        grant: Optional[SandboxBindingRef] = None,
        act_as: Optional[SandboxCreateActAs] = None,
        idempotency_key: Optional[str] = None,
        request_timeout: Optional[float] = None,
    ) -> AsyncSandbox:
        """Creates a sandbox from a template (restored from its snapshot, not booted): ready when this returns.

        :param template: a built-in template (base, node or deno) or one of yours (default: base).
        :param name: its name, unique in the environment: lowercase letters, digits and hyphens.
        :param ttl: how long it lives: ``"30m"``, seconds, or a timedelta.
        :param idle_suspend: how long it may sit idle before it is suspended (``"10m"`` by default); False never
            suspends it.
        :param secrets: names of the environment's secrets to give it.
        :param firewall_policy: the firewall policy its traffic out follows: one of the environment's, or open, none or
            allowlist. Default: allowlist, which is empty: a sandbox made without a policy reaches no network at all.
        :param grant: a scoped sandbox's grant, a prefix of one of the environment's per-workload storage bindings:
            ``{"binding": "agent-data", "prefix": "runs/1/"}``, read-only unless ``"access": "read_write"``. The
            sandbox holds no standing key: its host serves it keys of that scope alone, an hour each, which the AWS
            SDKs fetch and refresh themselves; its firewall policy reaches the binding's Objects server by name. Needs
            a key with compute:manage as well as compute:sandbox.
        :param act_as: act as one of an Impulse Auth service's users: ``{"auth_binding": "users",
            "user_access_token": token}``, the token the service issued the user (the user's own, ending at least a
            minute from now, within the hour and no later than the sandbox). Its host serves the token at
            IMPULSE_ACT_AS_TOKEN_URI to a request carrying IMPULSE_ACT_AS_AUTHORIZATION. The token is the user's
            whole credential: anything in the sandbox can read it.
        :param idempotency_key: makes the create happen once, however often it is sent with this key.
        """
        if idle_suspend is True:
            raise TypeError("idle_suspend is a duration, or False to never suspend")
        body: Dict[str, Any] = _without_none(
            {
                "template": template,
                "name": name,
                "ttl": _core.duration(ttl),
                "vcpu": vcpu,
                "memory_mb": memory_mb,
                "env": dict(env) if env is not None else None,
                "secrets": secrets,
                "firewall_policy": firewall_policy,
                "labels": dict(labels) if labels is not None else None,
                "bindings": [dict(grant)] if grant is not None else None,
                "act_as": dict(act_as) if act_as is not None else None,
            }
        )
        if idle_suspend is False:
            body["idle_suspend"] = None
        elif idle_suspend is not None:
            body["idle_suspend"] = _core.duration(idle_suspend)
        info = await self._api.create_sandbox(cast(SandboxCreate, body), idempotency_key=idempotency_key, timeout=request_timeout)
        return AsyncSandbox(self._api, self._transport, info)

    async def get(self, ref: str, *, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """A sandbox, by its ID or name."""
        return AsyncSandbox(self._api, self._transport, await self._api.get_sandbox(ref, timeout=request_timeout))

    async def list(
        self, *, label: Optional[str] = None, page_size: Optional[int] = None, request_timeout: Optional[float] = None
    ) -> AsyncIterator[AsyncSandbox]:
        """Every sandbox (with label, those labelled ``key=value``), page by page as they are read."""
        cursor: Optional[str] = None
        while True:
            page = await self._api.list_sandboxes(cursor=cursor, limit=page_size, label=label, timeout=request_timeout)
            for info in page["items"]:
                yield AsyncSandbox(self._api, self._transport, info)
            cursor = page["next_cursor"]
            if not cursor:
                return


class AsyncSandbox:
    """A sandbox: a microVM of its own, with commands, files and ports."""

    def __init__(self, api: AsyncApi, transport: AsyncTransport, info: SandboxInfo) -> None:
        self._api = api
        #: The sandbox as the API last showed it.
        self.info = info
        self.commands = AsyncCommands(api, transport, info["id"])
        self.files = AsyncFiles(api, transport, info["id"])
        self.ports = AsyncPorts(api, info["id"])

    def __repr__(self) -> str:
        return f"<Sandbox {self.id} {self.name!r} {self.state}>"

    @property
    def id(self) -> str:
        return self.info["id"]

    @property
    def name(self) -> str:
        return self.info["name"]

    @property
    def template(self) -> str:
        return self.info["template"]

    @property
    def state(self) -> str:
        return self.info["state"]

    @property
    def labels(self) -> Dict[str, str]:
        return dict(self.info.get("labels") or {})

    @property
    def expires_at(self) -> datetime:
        return _core.parse_time(self.info["expires_at"])

    @property
    def created_at(self) -> datetime:
        return _core.parse_time(self.info["created_at"])

    @property
    def grant(self) -> Optional[SandboxGrant]:
        """Its grant as its VM booted with it (None for a sandbox made without one)."""
        grants = self.info.get("bindings") or []
        return grants[0] if grants else None

    @property
    def act_as(self) -> Optional[SandboxActAs]:
        """What it acts as, never the token (None for a sandbox made without act_as)."""
        return self.info.get("act_as")

    async def replace_act_as(
        self,
        user_access_token: str,
        *,
        auth_binding: Optional[str] = None,
        idempotency_key: Optional[str] = None,
        request_timeout: Optional[float] = None,
    ) -> AsyncSandbox:
        """Gives a sandbox made with act_as another access token for the same user, checked as at its create; its host
        serves it in place of the one before within seconds (a copy of that one a process made stays valid until it
        ends).

        :param auth_binding: the auth binding the sandbox acts through. Default: the one it was made with.
        """
        acting = self.info.get("act_as")
        binding = auth_binding or (acting["auth_binding"] if acting else None)
        if not binding:
            raise TypeError("this sandbox was made without act_as: what a sandbox acts as is fixed when it is made")
        self.info = await self._api.replace_sandbox_act_as(
            self.id,
            {"auth_binding": binding, "user_access_token": user_access_token},
            idempotency_key=idempotency_key,
            timeout=request_timeout,
        )
        return self

    async def drop_act_as(self, *, idempotency_key: Optional[str] = None, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """Stops serving its act_as token; replace_act_as can give it one again. A copy a process made stays valid until
        it ends."""
        self.info = await self._api.drop_sandbox_act_as(self.id, idempotency_key=idempotency_key, timeout=request_timeout)
        return self

    async def refresh(self, *, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """Reads the sandbox's state again."""
        self.info = await self._api.get_sandbox(self.id, timeout=request_timeout)
        return self

    async def suspend(self, *, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """Suspends it: its memory and disk are saved and its memory released, kept until it expires."""
        self.info = await self._api.suspend_sandbox(self.id, timeout=request_timeout)
        return self

    async def resume(self, *, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """Resumes it as it was."""
        self.info = await self._api.resume_sandbox(self.id, timeout=request_timeout)
        return self

    async def extend(self, ttl: Duration, *, request_timeout: Optional[float] = None) -> AsyncSandbox:
        """Makes it expire ttl from now (``"1h"``, seconds, or a timedelta), within its plan's longest life."""
        self.info = await self._api.extend_sandbox(self.id, {"ttl": cast(str, _core.duration(ttl))}, timeout=request_timeout)
        return self

    async def destroy(self, *, request_timeout: Optional[float] = None) -> None:
        """Destroys it, and everything in it."""
        await self._api.destroy_sandbox(self.id, timeout=request_timeout)


class AsyncCommands:
    """Commands run in one sandbox."""

    def __init__(self, api: AsyncApi, transport: AsyncTransport, sandbox: str) -> None:
        self._api = api
        self._transport = transport
        self._sandbox = sandbox

    async def run(
        self,
        cmd: Command,
        *,
        cwd: Optional[str] = None,
        env: Optional[Mapping[str, str]] = None,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        stdin: Union[str, bytes, None] = None,
        on_stdout: Optional[Callable[[str], None]] = None,
        on_stderr: Optional[Callable[[str], None]] = None,
        check: bool = False,
        request_timeout: Optional[float] = None,
    ) -> CommandResult:
        """Runs a command to its end.

        Without callbacks or input it is one call that waits; with them, the command's output is read as it comes. A
        non-zero exit is the result's to say, unless check asks for CommandExitError.

        :param cmd: a string runs under ``/bin/sh -c``, a list as it is.
        :param cwd: the working directory: absolute, or relative to the user's home (the default).
        :param user: a user of the sandbox, by name or ID (the sandbox's own when absent).
        :param timeout: how long the command may run, in seconds, before it is killed (default: 300).
        :param stdin: written to the command's standard input, which is then closed.
        :param on_stdout: called with each piece of standard output (a terminal's output too), as it arrives.
        :param on_stderr: called with each piece of standard error, as it arrives.
        """
        seconds = _core.timeout_seconds(timeout)
        result: CommandResult
        if on_stdout is None and on_stderr is None and stdin is None and (seconds or 300) <= _core.MAX_WAIT:
            create = _create(cmd, cwd, env, user)
            create["wait"] = True
            if seconds is not None:
                create["timeout_seconds"] = seconds
            # The answer comes when the command ends: up to its timeout, and what the API may take besides.
            limit = max(request_timeout or self._transport.timeout, (seconds or 300) + _core.WAIT_GRACE)
            exec = await self._api.start_exec(self._sandbox, create, timeout=limit)
            # An answer without output is a retry's: its first attempt read the output.
            lost = exec.get("stdout") is None and exec.get("stderr") is None
            result = CommandResult(
                exit_code=exec.get("exit_code"),
                stdout=exec.get("stdout") or "",
                stderr=exec.get("stderr") or "",
                state=exec["state"],
                signal=exec.get("signal"),
                truncated=bool(exec.get("truncated")) or lost,
                exec=exec,
            )
        else:
            handle = await self.start(
                cmd,
                cwd=cwd,
                env=env,
                user=user,
                timeout=timeout,
                stdin=stdin is not None,
                on_stdout=on_stdout,
                on_stderr=on_stderr,
                request_timeout=request_timeout,
            )
            if stdin is None:
                result = await handle.wait()
            else:
                # The input is written while the output is read. A read that fails stops the writing; input that
                # cannot be written whole ends the command, rather than leave it waiting for the rest.
                data = stdin
                stop = Flag()
                failed: List[BaseException] = []

                async def write() -> None:
                    try:
                        await handle._send(data, stop)
                        if not stop.is_set():
                            await handle.close_stdin()
                        return
                    except ComputeError as e:
                        if stop.is_set() or e.code == "lifecycle_conflict":
                            return  # the read failed, or the command ended or closed its input: its result says how
                        failed.append(e)
                    except Exception as e:
                        if stop.is_set():
                            return
                        failed.append(e)
                    try:
                        await handle.kill("KILL")
                    except Exception:
                        pass

                result = await alongside(write, handle.wait, stop)
                if failed:
                    raise failed[0]
        if check and (result.state != "exited" or result.exit_code != 0):
            raise CommandExitError(result)
        return result

    async def start(
        self,
        cmd: Command,
        *,
        cwd: Optional[str] = None,
        env: Optional[Mapping[str, str]] = None,
        user: Optional[str] = None,
        timeout: Optional[float] = None,
        stdin: bool = False,
        tty: Union[bool, Mapping[str, int]] = False,
        on_stdout: Optional[Callable[[str], None]] = None,
        on_stderr: Optional[Callable[[str], None]] = None,
        request_timeout: Optional[float] = None,
    ) -> AsyncCommandHandle:
        """Starts a command and returns at once, with a handle to read its output, write its input and signal it.

        :param stdin: keep standard input open, for send_stdin.
        :param tty: run it on a terminal: True (24 rows by 80 columns), or ``{"rows": r, "cols": c}``.
        """
        create = _create(cmd, cwd, env, user)
        if stdin:
            create["stdin"] = True
        if tty:
            create["tty"] = True
            if not isinstance(tty, bool):
                create["tty_size"] = {"rows": int(tty["rows"]), "cols": int(tty["cols"])}
        seconds = _core.timeout_seconds(timeout)
        if seconds is not None:
            create["timeout_seconds"] = seconds
        exec = await self._api.start_exec(self._sandbox, create, timeout=request_timeout)
        return AsyncCommandHandle(self._api, self._transport, self._sandbox, exec, on_stdout, on_stderr, request_timeout)

    async def connect(
        self,
        exec: str,
        *,
        on_stdout: Optional[Callable[[str], None]] = None,
        on_stderr: Optional[Callable[[str], None]] = None,
        request_timeout: Optional[float] = None,
    ) -> AsyncCommandHandle:
        """A handle on a command already started (by its ID), to read the rest of its output."""
        e = await self._api.get_exec(self._sandbox, exec, timeout=request_timeout)
        return AsyncCommandHandle(self._api, self._transport, self._sandbox, e, on_stdout, on_stderr, request_timeout)


class AsyncCommandHandle:
    """A running command.

    Its output is read once: iterate the handle for its events, or wait() for its result (which holds whatever the
    iteration saw too). A stream cut short is resumed after the last record read; output missed meanwhile marks the
    result truncated. Leaving an iteration early keeps the stream open for wait(). Reading the output resumes the
    sandbox if it was suspended, as any call that reaches the sandbox does.
    """

    def __init__(
        self,
        api: AsyncApi,
        transport: AsyncTransport,
        sandbox: str,
        exec: ExecSession,
        on_stdout: Optional[Callable[[str], None]],
        on_stderr: Optional[Callable[[str], None]],
        request_timeout: Optional[float],
    ) -> None:
        #: The command's ID.
        self.id: str = exec["id"]
        self._api = api
        self._transport = transport
        self._sandbox = sandbox
        self._exec = exec
        self._callbacks = {"stdout": on_stdout, "stderr": on_stderr}
        self._request_timeout = request_timeout
        self._last = 0
        self._done = False
        self._gap = False
        self._stream: Optional[AsyncIterator[CommandEvent]] = None
        #: One read at a time.
        self._lock = Lock()
        #: Guards _stream and _reading, never held while reading.
        self._state = Lock()
        self._reading = False
        #: Counts disconnects: a read begun before one ends with DisconnectedError.
        self._epoch = 0
        self._kept = {"stdout": _Kept(), "stderr": _Kept()}
        self._text = {k: codecs.getincrementaldecoder("utf-8")(errors="replace") for k in ("stdout", "stderr")}

    @property
    def exec(self) -> ExecSession:
        """The command as last seen."""
        return self._exec

    def __aiter__(self) -> AsyncCommandHandle:
        return self

    async def __anext__(self) -> CommandEvent:
        ev = await self._pull(self._epoch)
        if ev is None:
            raise StopAsyncIteration
        return ev

    async def wait(self) -> CommandResult:
        """Reads the command's output to its end and returns its result."""
        epoch = self._epoch
        while await self._pull(epoch) is not None:
            pass
        e = self._exec
        return CommandResult(
            exit_code=e.get("exit_code"),
            stdout=self._kept["stdout"].text(),
            stderr=self._kept["stderr"].text(),
            state=e["state"],
            signal=e.get("signal"),
            truncated=self._gap or self._kept["stdout"].capped or self._kept["stderr"].capped,
            exec=e,
        )

    async def kill(self, signal: str = "KILL") -> None:
        """Sends the command's process group a signal (TERM, KILL, INT, HUP, QUIT, USR1 or USR2)."""
        await self._api.signal_exec(self._sandbox, self.id, {"signal": cast(Any, signal)}, timeout=self._request_timeout)

    async def send_stdin(self, data: Union[str, bytes]) -> None:
        """Writes to the command's standard input (it must have been started with stdin), all of it."""
        await self._send(data, None)

    async def _send(self, data: Union[str, bytes], stop: Optional[Flag]) -> None:
        raw = data.encode() if isinstance(data, str) else bytes(data)
        at = 0
        stalls = 0
        while at < len(raw) and not (stop is not None and stop.is_set()):
            chunk = raw[at : at + _core.MAX_INPUT]
            r = await self._api.write_exec_input(self._sandbox, self.id, {"data": _core.b64encode(chunk)}, timeout=self._request_timeout)
            at += r["accepted"]
            # The command took less than was sent while it stopped reading: the rest goes again.
            stalls = 0 if r["accepted"] > 0 else stalls + 1
            if stalls:
                await sleep(min(2.0, 0.1 * 2**stalls))

    async def close_stdin(self) -> None:
        """Closes the command's standard input."""
        await self._api.write_exec_input(self._sandbox, self.id, {"close": True}, timeout=self._request_timeout)

    async def resize(self, rows: int, cols: int) -> None:
        """Resizes the command's terminal."""
        await self._api.resize_exec(self._sandbox, self.id, {"rows": rows, "cols": cols}, timeout=self._request_timeout)

    async def disconnect(self) -> None:
        """Stops reading the command's output (the command runs on).

        A wait() or iteration under way ends with DisconnectedError, at its stream's next record or keep-alive. A later
        read resumes after the last record read: output sent meanwhile on the stream that was stopped is missed, and
        marks the result truncated.
        """
        self._epoch += 1
        stream: Optional[AsyncIterator[CommandEvent]] = None
        async with self._state:
            if not self._reading:
                stream, self._stream = self._stream, None
        if stream is not None:
            await stream.aclose()  # type: ignore[attr-defined]

    async def _pull(self, epoch: int) -> Optional[CommandEvent]:
        async with self._lock:
            if self._done:
                return None
            async with self._state:
                # A read begun before a disconnect ends as its stream starts (_read checks the epoch).
                if self._stream is None:
                    self._stream = self._read(epoch)
                stream = self._stream
                self._reading = True
            try:
                ev = await stream.__anext__()
            except StopAsyncIteration:
                raise DisconnectedError() from None  # only a disconnect ends the stream before the command's exit
            except BaseException:
                async with self._state:
                    if self._stream is stream:
                        self._stream = None  # a later read starts a new stream, after the last record seen
                raise
            finally:
                async with self._state:
                    self._reading = False
            self._apply(ev)
            if ev.type == "exit":
                # The command ended: let go of its stream now.
                async with self._state:
                    self._stream = None
                await stream.aclose()  # type: ignore[attr-defined]
            return ev

    def _apply(self, ev: CommandEvent) -> None:
        if ev.type in ("stdout", "stderr"):
            self._kept[ev.type].add(ev.data)
            text = self._text[ev.type].decode(ev.data)
            cb = self._callbacks[ev.type]
            if text and cb is not None:
                cb(text)
        elif ev.type == "gap":
            self._gap = True
        elif ev.type == "exit" and ev.exec is not None:
            self._exec = ev.exec
            self._done = True
            for k in ("stdout", "stderr"):
                rest = self._text[k].decode(b"", final=True)
                cb = self._callbacks[k]
                if rest and cb is not None:
                    cb(rest)

    async def _read(self, epoch: int) -> AsyncIterator[CommandEvent]:
        """The output stream, resumed after the last record seen while the command runs, until a disconnect."""
        failures = 0
        while True:
            if self._epoch != epoch:
                raise DisconnectedError()
            began = time.monotonic()
            progressed = False
            cut: Optional[BaseException] = None
            resp = await self._api.stream_exec_output(
                self._sandbox,
                self.id,
                last_event_id=str(self._last) if self._last else None,
                # A quiet stream sends a keep-alive within half a minute: it may be quiet that long, whatever the
                # timeout asked for a request.
                timeout=max(self._request_timeout or 0.0, _core.STREAM_IDLE),
            )
            try:
                parser = EventParser()
                ended = False
                async for chunk in resp.aiter_bytes():
                    if self._epoch != epoch:
                        raise DisconnectedError()
                    for ev in parser.feed(chunk):
                        if ev.event == "exit":
                            yield CommandEvent("exit", exec=cast(ExecSession, json.loads(ev.data)))
                            return
                        if ev.event == "gap":
                            g = json.loads(ev.data)
                            yield CommandEvent("gap", after_seq=int(g["after_seq"]), next_seq=int(g["next_seq"]))
                        elif ev.event == "error":
                            e = json.loads(ev.data)
                            cut = ComputeError(
                                status=status_of(e.get("code", "")),
                                code=str(e.get("code")),
                                title="the output stream ended early",
                                detail=e.get("message"),
                                request_id=resp.headers.get("X-Request-Id"),
                            )
                            ended = True
                            break
                        elif ev.event in ("stdout", "stderr", "tty"):
                            seq = int(ev.id or 0)
                            if seq <= self._last:
                                continue  # read already
                            self._last = seq
                            progressed = True
                            yield CommandEvent("stderr" if ev.event == "stderr" else "stdout", data=_core.b64decode(ev.data), seq=seq)
                    if ended:
                        break
            except httpx.TransportError as e:
                cut = ComputeConnectionError(f"the output stream was cut: {e or type(e).__name__}")
            finally:
                await resp.aclose()
            if isinstance(cut, ComputeError) and cut.code in _core.FINAL_STREAM_CODES:
                raise cut
            # Only quick failures without output count: a stream that ran a while (they end after an hour) resumes
            # freely.
            failures = 0 if progressed or time.monotonic() - began > 60 else failures + 1
            if failures > self._transport.max_retries:
                raise cut or ComputeConnectionError("the output stream ended before the command did")
            if failures:
                await sleep(_core.backoff(failures))


class AsyncFiles:
    """The files of one sandbox."""

    def __init__(self, api: AsyncApi, transport: AsyncTransport, sandbox: str) -> None:
        self._api = api
        self._transport = transport
        self._sandbox = sandbox

    async def read(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> bytes:
        """A file's bytes. A transfer cut short (the file replaced while it was read, a connection lost) is tried again."""
        attempt = 0
        while True:
            attempt += 1
            resp = await self._api.read_file(self._sandbox, path=path, user=user, timeout=request_timeout)
            try:
                return await resp.aread()
            except httpx.TransportError as e:
                if attempt > self._transport.max_retries:
                    raise ComputeConnectionError(
                        f"reading {path}: the transfer was cut: {e or type(e).__name__}",
                        request_id=resp.headers.get("X-Request-Id"),
                        attempts=attempt,
                    ) from e
            finally:
                await resp.aclose()
            await sleep(_core.backoff(attempt))

    async def read_text(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> str:
        """A file's text, as UTF-8 (invalid bytes replaced)."""
        return (await self.read(path, user=user, request_timeout=request_timeout)).decode("utf-8", "replace")

    async def read_stream(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> AsyncIterator[bytes]:
        """A file's bytes as they arrive (a transfer cut short is the reader's to retry)."""
        resp = await self._api.read_file(self._sandbox, path=path, user=user, timeout=request_timeout)
        try:
            async for chunk in resp.aiter_bytes():
                yield chunk
        finally:
            await resp.aclose()

    async def write(self, path: str, data: Body, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> None:
        """Writes a file whole, replacing it: a reader never sees half of it. Missing directories are made.

        Text is written as UTF-8. Text and bytes carry their SHA-256, so the sandbox refuses a body changed on the way;
        a file opened for reading in binary, or an iterator of bytes (an async one for the async client), is sent as
        it comes, once.
        """
        digest: Optional[str] = None
        body: Any = data
        if isinstance(data, str):
            body = data.encode()
        elif isinstance(data, (bytearray, memoryview)):
            body = bytes(data)
        if isinstance(body, bytes):
            digest = _core.content_digest(body)
        elif hasattr(body, "read"):
            body = file_chunks(body)
        await self._api.write_file(
            self._sandbox,
            body,
            path=path,
            user=user,
            content_digest=digest,
            timeout=request_timeout or max(self._transport.timeout, _core.TRANSFER_TIMEOUT),
        )

    async def list(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> Listing:
        """A directory's entries (following the path when it is a symlink)."""
        r = await self._api.list_files(self._sandbox, path=path, user=user, timeout=request_timeout)
        return Listing(path=r["path"], entries=[_core.file_info(e) for e in r["entries"]], unlisted=r["unlisted"], partial=r["partial"])

    async def stat(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> FileInfo:
        """What is at a path (a symlink itself, with its target)."""
        return _core.file_info(await self._api.stat_file(self._sandbox, path=path, user=user, timeout=request_timeout))

    async def exists(self, path: str, *, user: Optional[str] = None, request_timeout: Optional[float] = None) -> bool:
        """Whether anything is at a path."""
        try:
            await self.stat(path, user=user, request_timeout=request_timeout)
            return True
        except ComputeError as e:
            if e.path_reason() in ("not_found", "not_a_directory"):
                return False
            raise

    async def remove(self, path: str, *, recursive: bool = False, user: Optional[str] = None, request_timeout: Optional[float] = None) -> None:
        """Removes a file or a symlink (not what it names), or with recursive a directory and everything in it."""
        await self._api.delete_file(self._sandbox, path=path, user=user, recursive=recursive or None, timeout=request_timeout)

    async def mkdir(self, path: str, *, parents: bool = True, user: Optional[str] = None, request_timeout: Optional[float] = None) -> bool:
        """Makes a directory, and its missing parents unless parents is False; False when it was there already."""
        body: Dict[str, Any] = _without_none({"path": path, "user": user, "parents": None if parents else False})
        return (await self._api.make_directory(self._sandbox, cast(Any, body), timeout=request_timeout))["created"]

    async def rename(
        self, src: str, dst: str, *, overwrite: bool = True, user: Optional[str] = None, request_timeout: Optional[float] = None
    ) -> None:
        """Moves a file or directory. One already at the destination is replaced, unless overwrite is False."""
        body: Dict[str, Any] = _without_none({"from": src, "to": dst, "user": user, "overwrite": None if overwrite else False})
        await self._api.rename_file(self._sandbox, cast(Any, body), timeout=request_timeout)


class AsyncPorts:
    """The ports one sandbox exposes."""

    def __init__(self, api: AsyncApi, sandbox: str) -> None:
        self._api = api
        self._sandbox = sandbox

    async def expose(
        self, port: int, *, public: Optional[bool] = None, token_ttl: Optional[Duration] = None, request_timeout: Optional[float] = None
    ) -> Preview:
        """Exposes a port, or changes whether an exposed one is public.

        A port made private gets a new access token, in this answer only; one asked for as it already is stays as it
        is, its token kept.

        :param public: open to anyone with the URL, for a browser or an iframe (default: token-gated).
        :param token_ttl: when the token this call mints expires, from now.
        """
        body = _without_none({"port": port, "public": public, "token_ttl": _core.duration(token_ttl)})
        try:
            return _core.preview(await self._api.expose_port(self._sandbox, cast(Any, body), timeout=request_timeout))
        except ComputeError as e:
            if not _core.token_lost(e):
                raise
        # An attempt minted the token and its answer was lost: a new one takes its place.
        return await self.rotate_token(port, token_ttl=token_ttl, request_timeout=request_timeout)

    async def list(self, *, request_timeout: Optional[float] = None) -> List[Preview]:
        """The ports exposed (their tokens are never shown again)."""
        return [_core.preview(p) for p in (await self._api.list_ports(self._sandbox, timeout=request_timeout))["items"]]

    async def unexpose(self, port: int, *, request_timeout: Optional[float] = None) -> None:
        """Stops exposing a port; its token dies with it."""
        await self._api.unexpose_port(self._sandbox, port, timeout=request_timeout)

    async def rotate_token(self, port: int, *, token_ttl: Optional[Duration] = None, request_timeout: Optional[float] = None) -> Preview:
        """Gives a private port a new access token in place of its old one.

        The gateways switch within moments: a 401 for the new token just after is worth retrying for a second or two.
        """
        tries = 0
        while True:
            tries += 1
            try:
                body = _without_none({"token_ttl": _core.duration(token_ttl)})
                return _core.preview(await self._api.rotate_port_token(self._sandbox, port, cast(Any, body), timeout=request_timeout))
            except ComputeError as e:
                if not _core.token_lost(e) or tries >= 3:
                    raise


class _Kept:
    """Up to 1 MiB of one stream's bytes."""

    def __init__(self) -> None:
        self._parts: List[bytes] = []
        self._size = 0
        self.capped = False

    def add(self, data: bytes) -> None:
        room = _core.KEEP - self._size
        if len(data) > room:
            self.capped = True
            data = data[: max(room, 0)]
        if data:
            self._parts.append(data)
            self._size += len(data)

    def text(self) -> str:
        return b"".join(self._parts).decode("utf-8", "replace")


def _create(cmd: Command, cwd: Optional[str], env: Optional[Mapping[str, str]], user: Optional[str]) -> ExecCreate:
    create: Dict[str, Any] = {"command": _core.argv(cmd)}
    if cwd is not None:
        create["cwd"] = cwd
    if env is not None:
        create["env"] = dict(env)
    if user is not None:
        create["user"] = user
    return cast(ExecCreate, create)


def _without_none(d: Dict[str, Any]) -> Dict[str, Any]:
    return {k: v for k, v in d.items() if v is not None}
