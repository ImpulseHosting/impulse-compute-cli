# The Compute API

The CLI, the MCP server and the SDKs all call it. The CLI and MCP do not make jobs or their schedules, templates or
firewall policies, or change a service's configuration: for those, use the SDKs (they wrap every route) or call the
API.

## Conventions

- **Base URL:** `https://api.impulse.host/compute/v1` for Impulse Hosting; another deployment's is its own (the CLI's
  `--api`, `COMPUTE_API_URL`).
- **The key:** `Authorization: Bearer $COMPUTE_API_KEY`, an environment's key. `GET /environment` answers the
  environment and what the key may do. Never put a key in a URL, in code, in a log or in a chat.
- **Changes:** every `POST`, `PUT`, `PATCH` and `DELETE` carries an `Idempotency-Key` header: a fresh random value
  for each change, the same one when that change is retried, so a retry never applies it twice.
- **Long work** answers `202` with an operation (its ID, and `Location`): follow it with
  `GET /operations/{operation}` until it ends.
- **Errors** are `application/problem+json`, with a stable `code` to act on, `retryable`, and a `request_id` to
  quote; an invalid request names the first field at fault, and why. A retryable answer comes with `Retry-After`: a
  `rate_limited`, or a `quota_exceeded` for what is awake at once (`concurrent_vcpu`, `concurrent_memory_mb`), which
  frees as services sleep. Any other `quota_exceeded` is not retryable: waiting changes nothing.
- **Lists** answer `items`. Most (services, deployments, sandboxes, jobs with their runs and schedules, custom domains,
  traces, the audit log) take `limit` and `cursor` and answer `next_cursor` (null on the last page; traces can answer a
  short page, even an empty one, with a cursor to go on); the short ones (variables,
  templates, firewall policies, bindings, a sandbox's ports, GitHub installations) take neither. An unknown query
  parameter is refused (`400`).
- **IDs** are typed by their prefix (`srv_` a service, `dpl_` a deployment, `job_`, `run_`, `sbx_`, `op_`, `dom_` a
  custom domain); a service in a path may be named by its name instead, and a domain by its hostname.

## Routes

| Route | What it does |
|---|---|
| `GET /environment` | The environment, its limits, and the key's permissions |
| `POST /uploads` | An upload slot for a source archive: then `PUT` the archive to the URL it answers |
| `GET /services`, `POST /services` | List services; make one (its kind, its configuration) |
| `GET /services/{service}`, `PATCH /services/{service}`, `DELETE /services/{service}` | A service: read, change its configuration, delete it |
| `POST /services/{service}/deployments` | Deploy: an upload, an image, or `{"source": {"git": {"ref": "main"}}}` |
| `GET /services/{service}/deployments/{deployment}` | A deployment and its state |
| `POST /services/{service}/deployments/{deployment}/actions/activate` | Make an earlier deployment live again |
| `POST /services/{service}/actions/restart` | Restart a service from its current image, with its variables as they are now |
| `PUT /services/{service}/source` | Connect a GitHub repository, or take pushes to the Impulse git remote |
| `GET /services/{service}/vulnerabilities` | The known vulnerabilities in the packages a service's deployment runs |
| `GET /domains`, `POST /domains` | Custom domains: list them (`?service=`); add one, which answers the two DNS records to make |
| `GET /domains/{domain}`, `PATCH /domains/{domain}`, `DELETE /domains/{domain}` | A domain: its state and records as last seen; name another service for it; remove it |
| `POST /domains/{domain}/check` | Check a domain's records now |
| `GET /builds/{build}/logs` | A build's output |
| `GET /logs` | A service's or a run's logs |
| `GET /traces`, `GET /traces/{trace_id}` | Traces of the last seven days (by `workload`, `since`, `min_duration_ms`, `status`); one trace's spans (`?format=otlp` for OTLP JSON) |
| `GET /observability/tracing`, `PUT /observability/tracing` | Whether traces are kept and at what sample ratio, today's trace units; turn tracing on or off |
| `POST /jobs`, `POST /jobs/{job}/runs` | Make a job; run it |
| `POST /jobs/{job}/schedules` | Run a job on a cron schedule |
| `POST /sandboxes` | Make a sandbox (its template, time to live, firewall policy, secrets, grants) |
| `POST /sandboxes/{sandbox}/exec` | Run a command in a sandbox |
| `GET /sandboxes/{sandbox}/files`, `PUT /sandboxes/{sandbox}/files` | Read and write a sandbox's files |
| `DELETE /sandboxes/{sandbox}` | Destroy a sandbox |
| `GET /templates`, `POST /templates` | Sandbox templates; make one from a Dockerfile |
| `GET /firewall-policies`, `POST /firewall-policies` | The environment's firewall policies |
| `GET /env`, `PUT /env/{name}`, `DELETE /env/{name}` | Variables and secrets |
| `GET /bindings` | The environment's project bindings |
| `GET /operations/{operation}` | An operation's state |
| `GET /audit-events` | The environment's audit log |
| `GET /usage` | What the environment used this month against its plan's limits, whether its egress is slowed, and whether it is at its disk limit (`disk.full`) |

The SDKs (npm `@impulsehosting/compute`, PyPI `impulse-compute`) wrap every route, with retries and idempotency keys
done for you.
