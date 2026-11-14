"""The Python SDK's live suite: the package against a real Compute API, its guests and its gateway.

It makes what it needs, checks it, and destroys it; "live suite passed" is its last line when all of it held. The
node template is the one the TypeScript suite builds (sdk-node).

    COMPUTE_API_KEY, COMPUTE_API_URL      the key and the API
    COMPUTE_LIVE_GATEWAY                  host:port of the preview gateway (a preview URL's host is sent as SNI)
    COMPUTE_LIVE_CA                       the gateway certificate's PEM, to trust
"""

from __future__ import annotations

import asyncio
import base64
import hashlib
import io
import os
import secrets
import ssl
import sys
import time
from typing import Any, Callable, Dict, List, Optional, Tuple
from urllib.parse import urlsplit

import httpx

from impulse_compute import AsyncCompute, CommandExitError, Compute, ComputeError, Sandbox

RUN = secrets.token_hex(4)
T0 = time.monotonic()


def step(what: str) -> None:
    print(f"live: {what}", flush=True)


def check(ok: object, what: str, detail: object = None) -> None:
    if not ok:
        raise AssertionError(what if detail is None else f"{what}: {detail!r}")


def eventually(what: str, within: float, attempt: Callable[[], Tuple[bool, object]]) -> object:
    end = time.monotonic() + within
    last: object = None
    while time.monotonic() < end:
        try:
            ok, last = attempt()
            if ok:
                return last
        except Exception as e:  # tried again until the time is up
            last = e
        time.sleep(0.3)
    raise AssertionError(f"{what}: {last!r}")


_ca = ssl.create_default_context(cafile=os.environ["COMPUTE_LIVE_CA"])
_gateway = httpx.Client(verify=_ca, timeout=15)


def gateway(url: str, headers: Optional[Dict[str, str]] = None) -> httpx.Response:
    """A GET of a preview URL, through the gateway."""
    u = urlsplit(url)
    target = f"https://{os.environ['COMPUTE_LIVE_GATEWAY']}{u.path or '/'}"
    return _gateway.get(target, headers={"Host": u.netloc, **(headers or {})}, extensions={"sni_hostname": u.hostname})


def suite(compute: Compute, made: List[Sandbox]) -> None:
    step("a sandbox that is not there is a 404, as a ComputeError")
    try:
        compute.sandboxes.get(f"sdk-none-{RUN}")
        check(False, "a sandbox that is not there was found")
    except ComputeError as e:
        check(e.status == 404 and e.code == "resource_not_found" and e.request_id, "the 404", e)

    step("the node template the TypeScript suite built")
    tpl = compute.templates.get("sdk-node")
    check(tpl["state"] == "ready" and tpl["kind"] == "custom", "the template", tpl)

    step("sandboxes from base and from node")
    base = compute.sandboxes.create(template="base", name=f"sdk-py-base-{RUN}", ttl="20m", labels={"sdk": RUN})
    made.append(base)
    node = compute.sandboxes.create(template="sdk-node", name=f"sdk-py-node-{RUN}", ttl=1200, labels={"sdk": RUN})
    made.append(node)
    check(base.state == "running" and node.state == "running", "the sandboxes", [base.info, node.info])

    step("a command waited")
    r = base.commands.run("echo hello; echo oops >&2; exit 3")
    check((r.exit_code, r.stdout, r.stderr, r.state, r.truncated) == (3, "hello\n", "oops\n", "exited", False), "the command", r)
    try:
        base.commands.run("exit 4", check=True)
        check(False, "check let exit 4 through")
    except CommandExitError as e:
        check(e.exit_code == 4, "CommandExitError", e)
    r = node.commands.run(["node", "-e", "console.log(process.version)"])
    check(r.exit_code == 0 and r.stdout.startswith("v24."), "node's version", r)

    step("a command streamed, with input of more than one write")
    data = "héllo wörld\n" * 60000
    seen: List[str] = []
    r = base.commands.run("cat; echo done >&2", stdin=data, on_stdout=seen.append)
    check(
        r.exit_code == 0 and r.stdout == data and "".join(seen) == data and r.stderr == "done\n" and not r.truncated,
        "the streamed command",
        (r.exit_code, len(r.stdout), len("".join(seen)), len(data), r.stderr, r.truncated),
    )

    step("input written whole, and the command working on after it ends")
    r = base.commands.run("cat > /tmp/sdk-in; sleep 1; wc -c < /tmp/sdk-in", stdin=data)
    check((r.state, r.exit_code, r.stdout.strip()) == ("exited", 0, str(len(data.encode()))), "a command that works on after its input", r.exec)

    step("a disconnect, and a later wait that resumes")
    later = base.commands.start("echo early; sleep 2; echo late")
    for ev in later:
        if ev.type == "stdout":
            break
    later.disconnect()
    r = later.wait()
    check(r.exit_code == 0 and "late" in r.stdout, "the command's end after a disconnect", r)

    step("a signal")
    sleeper = base.commands.start(["sleep", "300"])
    time.sleep(0.5)
    sleeper.kill("INT")
    r = sleeper.wait()
    check((r.state, r.signal, r.exit_code) == ("killed", "INT", None), "the signalled command", r.exec)

    step("a terminal, resized")
    term = base.commands.start("stty size; read line; stty size; echo got $line", tty={"rows": 30, "cols": 100}, stdin=True)
    shown = ""
    for ev in term:
        if ev.type == "stdout":
            shown += ev.data.decode()
        if "30 100" in shown:
            break
    term.resize(40, 120)
    term.send_stdin("hi\n")
    r = term.wait()
    check(r.exit_code == 0 and "30 100" in r.stdout and "40 120" in r.stdout and "got hi" in r.stdout, "the terminal", r)

    step("a file round trip, with its digest")
    blob = os.urandom(300 * 1024)
    base.files.write("/tmp/sdk/blob.bin", blob)
    check(base.files.read("/tmp/sdk/blob.bin") == blob, "the bytes read back")
    check(b"".join(base.files.read_stream("/tmp/sdk/blob.bin")) == blob, "the bytes streamed back")
    base.files.write("/tmp/sdk/from-a-file.bin", io.BytesIO(blob))
    check(base.files.read("/tmp/sdk/from-a-file.bin") == blob, "a file written from a file object")
    base.files.write("notes/ünïcode.txt", "text ✓\n")
    check(base.files.read_text("notes/ünïcode.txt") == "text ✓\n", "text, relative to the home")

    step("a body with a wrong digest is refused, and changes nothing")
    wrong = "sha-256=:" + base64.b64encode(hashlib.sha256(b"something else").digest()).decode() + ":"
    try:
        compute.api.write_file(base.id, b"\x01\x02\x03", path="/tmp/sdk/blob.bin", content_digest=wrong)
        check(False, "a body with a wrong digest was taken")
    except ComputeError as e:
        check(e.status == 422, "the refusal", e)
    check(base.files.read("/tmp/sdk/blob.bin") == blob, "the file after the refusal")

    step("a directory listed, renamed and removed")
    check(base.files.mkdir("/tmp/sdk/dir/sub") is True, "a directory made")
    check(base.files.mkdir("/tmp/sdk/dir/sub") is False, "a directory made again")
    base.files.write("/tmp/sdk/dir/a.txt", "a")
    base.files.write("/tmp/sdk/dir/sub/b.txt", "bb")
    listing = base.files.list("/tmp/sdk/dir")
    check([f"{e.name}:{e.type}" for e in listing.entries] == ["a.txt:file", "sub:dir"] and not listing.partial, "the listing", listing)
    info = base.files.stat("/tmp/sdk/dir/sub/b.txt")
    check(info.size == 2 and info.type == "file" and info.modified_at.tzinfo is not None, "the stat", info)
    base.files.rename("/tmp/sdk/dir", "/tmp/sdk/moved")
    check(not base.files.exists("/tmp/sdk/dir") and base.files.exists("/tmp/sdk/moved/sub/b.txt"), "the rename")
    base.files.remove("/tmp/sdk/moved", recursive=True)
    check(not base.files.exists("/tmp/sdk/moved"), "the removal")
    try:
        base.files.read("/tmp/sdk/moved/a.txt")
        check(False, "a removed file was read")
    except ComputeError as e:
        check(e.path_reason() == "not_found", "reading a removed file", e)

    step("a preview: exposed, reached with its token, rotated, unexposed")
    server = node.commands.start(["node", "-e", "require('http').createServer((q, s) => s.end('sdk ' + q.url)).listen(3001)"])
    p = node.ports.expose(3001, token_ttl=900)
    check(p.url.startswith("https://3001-") and not p.public and p.access_token and p.token_expires_at, "the preview", p)

    def through(url: str, headers: Dict[str, str], status: int, body: Optional[str] = None) -> Callable[[], Tuple[bool, object]]:
        def attempt() -> Tuple[bool, object]:
            g = gateway(url, headers)
            return g.status_code == status and (body is None or g.text == body), (g.status_code, g.text[:200])

        return attempt

    eventually("the app through the gateway", 30, through(p.url + "/hi", p.headers(), 200, "sdk /hi"))
    anon = gateway(p.url + "/hi")
    check(anon.status_code == 401, "a request without the token", anon.status_code)
    q = node.ports.rotate_token(3001)
    check(q.access_token and q.access_token != p.access_token, "the new token", q)
    eventually("the new token let in", 10, through(q.url + "/x", q.headers(), 200))
    eventually("the old token refused", 10, through(p.url + "/x", p.headers(), 401))
    ports = node.ports.list()
    check(len(ports) == 1 and ports[0].port == 3001 and ports[0].access_token is None, "the ports", ports)
    node.ports.unexpose(3001)
    eventually("the unexposed port refused", 10, through(q.url + "/x", q.headers(), 404))
    check(node.ports.list() == [], "no ports left")
    server.kill("TERM")
    r = server.wait()
    check((r.state, r.signal) == ("killed", "TERM"), "the server's end", r.exec)

    step("a suspend and a resume, memory kept")
    base.commands.run("echo kept > /dev/shm/sdk-state")
    check(base.suspend().state == "suspended", "suspended", base.info)
    check(base.resume().state == "running", "resumed", base.info)
    check(base.files.read_text("/dev/shm/sdk-state") == "kept\n", "memory after the resume")

    step("an extension")
    before = base.expires_at
    base.extend("40m")
    check(base.expires_at > before, "the new expiry", (before, base.info["expires_at"]))

    step("a list across pages")
    listed = sorted(s.name for s in compute.sandboxes.list(label=f"sdk={RUN}", page_size=1))
    check(listed == sorted([base.name, node.name]), "the sandboxes listed", listed)

    step("the environment")
    env = compute.environment()
    check(env["state"] == "active", "the environment", env)


async def async_suite(made: List[Any]) -> None:
    async with AsyncCompute() as compute:
        step("async: a sandbox, a command waited and streamed, a file round trip")
        sb = await compute.sandboxes.create(template="base", name=f"sdk-py-async-{RUN}", ttl="10m", labels={"sdk": RUN})
        made.append(sb)
        r = await sb.commands.run("echo async")
        check((r.exit_code, r.stdout) == (0, "async\n"), "the waited command", r)
        seen: List[str] = []
        r = await sb.commands.run("cat", stdin="in\n", on_stdout=seen.append)
        check(r.stdout == "in\n" and "".join(seen) == "in\n", "the streamed command", r)
        r = await sb.commands.run("cat > /tmp/in; sleep 1; wc -c < /tmp/in", stdin="12345")
        check((r.state, r.exit_code, r.stdout.strip()) == ("exited", 0, "5"), "a command that works on after its input", r.exec)
        blob = os.urandom(64 * 1024)
        await sb.files.write("/tmp/async.bin", blob)
        check(await sb.files.read("/tmp/async.bin") == blob, "the bytes read back")
        names = [s.name async for s in compute.sandboxes.list(label=f"sdk={RUN}")]
        check(sb.name in names, "the sandbox listed", names)
        await sb.destroy()
        made.remove(sb)


def main() -> int:
    failed = False
    compute = Compute()
    made: List[Sandbox] = []
    amade: List[Any] = []
    try:
        suite(compute, made)
        asyncio.run(async_suite(amade))
    except Exception as e:
        failed = True
        print(f"live: FAILED {type(e).__name__}: {e}", file=sys.stderr, flush=True)
    finally:
        for sb in made + amade:
            try:
                compute.sandboxes.get(sb.id).destroy()
            except Exception as e:
                failed = True
                print(f"live: destroying {sb.id}: {e}", file=sys.stderr, flush=True)

    def gone() -> Tuple[bool, object]:
        left = [f"{s.name}:{s.state}" for s in compute.sandboxes.list(label=f"sdk={RUN}")]
        return not left, left

    try:
        step("none left")
        eventually("the sandboxes gone", 120, gone)
    except Exception as e:
        failed = True
        print(f"live: FAILED {e}", file=sys.stderr, flush=True)
    compute.close()
    if failed:
        return 1
    print(f"live suite passed ({round(time.monotonic() - T0)} s)", flush=True)
    return 0


if __name__ == "__main__":
    sys.exit(main())
