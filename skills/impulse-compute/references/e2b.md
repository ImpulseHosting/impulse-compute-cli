# E2B compatibility

Code written for E2B's SDKs runs against Compute's sandboxes with two settings and no change to the code. E2B's own
JavaScript and Python test suites for the calls below pass unchanged against Compute, at the `e2b` packages' version
2.56.0: pin that version (`e2b==2.56.0`, `e2b@2.56.0`) until this page names a later one.

## Setting it up

```sh
export E2B_DOMAIN=dfw.sbx.impulse.run   # the domain your sandboxes' preview URLs end in
export E2B_API_KEY=...                  # a Compute key that may make sandboxes, from where you keep secrets
```

- **`E2B_DOMAIN`** is your sandbox preview domain, which carries your environment's region (`dfw.sbx.impulse.run`
  for `dfw`): what follows `PORT-SANDBOX.` in a URL that `impulse-compute sandbox expose` prints.
- **`E2B_API_KEY`** is a Compute key with the `compute:sandbox` permission, and `compute:read` to list sandboxes and
  read their info. Never write it into code.

E2B's `e2b` packages (npm and PyPI) then reach the sandbox API at `https://api.` and your preview domain, each
sandbox at `https://49983-SANDBOX.` and the domain, and its ports at `https://PORT-SANDBOX.` and the domain, so
`getHost(port)` answers the sandbox's preview hostname.

```python
from e2b import Sandbox

sbx = Sandbox.create(timeout=300)
try:
    print(sbx.commands.run("python3 -c 'print(6 * 7)'").stdout)
    sbx.files.write("/home/user/notes.txt", "hi")
finally:
    sbx.kill()
```

## What works

- **Sandboxes:** create, connect (resuming a paused one), list, get their info, set their timeout, pause and kill.
- **Commands:** run them in the foreground or the background, with environment variables, a working directory and a
  user; send input; list, connect to and kill processes.
- **Terminals:** create, send input, resize, connect and kill.
- **Files:** read and write (text, bytes and streams), list, check that one exists, get its info, make directories,
  rename, remove, watch a directory (recursively too), and signed URLs for uploads and downloads.
- **Ports:** every port a sandbox listens on is reachable at its preview hostname.

E2B's default template, `base`, is Compute's built-in `base`: Debian with bash, Python 3 (as `python` and `python3`),
pip, git, curl and `sudo` for the user `user`. The `node` and `deno` templates are built in too, and your environment's
own templates are named as they are.

## Where it differs

- **The network:** a sandbox made through E2B's SDKs reaches the internet by default, as on E2B
  (`allowInternetAccess: false` turns that off). The cloud metadata address, private networks and outbound port 25
  stay blocked. A sandbox made through the CLI, MCP, Compute's SDKs or the Compute API reaches nothing unless it is
  given a firewall policy.
- **Ports are public,** as on E2B: a sandbox's preview needs no token, and masking the request host is not
  supported.
- **A paused sandbox's timeout keeps running;** E2B keeps a paused sandbox. A timeout of 0 means one second.
- **Sandbox IDs** look like `sbx-...`: the Compute ID with its `_` as a `-`.
- **Files are read and written as the sandbox's user,** with that user's permissions. E2B's agent works as root and
  gives what it writes to the user. To write a system path, act as root (`user: 'root'`). A relative path that climbs
  out of the user's home (`../x`) is refused, and a directory the user may not read is left out of a deeper listing.
- **Processes:** reconnecting to one picks up the output nobody has read yet, so two readers at once may each see a
  few seconds of the same output. A sandbox runs at most 32 command streams at once; a stream whose client reads
  nothing for ten minutes is let go while its process runs on. A process lives at most a day, and a listed one shows
  no environment variables.
- **Watches** cover directories the user may read, at most 10,000 of them under one recursive watch.
- **A brand-new sandbox's port** can answer `404` for a moment, where E2B answers `502`.
- **Uploads** over your plan's largest file transfer are refused.

## What is not supported

These calls answer "not supported": forks and snapshots; metrics; network rules beyond allowing the internet or not;
pausing a sandbox when its timeout ends (`autoPause`), and pausing or resuming without its memory; private port
traffic; volumes; the MCP gateway; IAM tokens; file metadata; deleting templates. E2B's API for building templates is
not offered, and E2B's Code Interpreter SDK is not supported. Make templates with the Compute API instead
([Sandboxes](sandboxes.md)).
