# When something goes wrong

Look up the CLI's exit code first (the table below), then the case after it. `--debug` shows each API call with its
request ID: quote it if you contact support.

## Exit codes

| Code | Meaning | What to do |
|---|---|---|
| 0 | Done | |
| 1 | Another error | Read the message |
| 2 | Usage: a flag, an argument, no key, a prompt with no terminal | Check `--help`; with no key, log in first (`impulse-compute login`) |
| 3 | The key: unauthenticated, forbidden, expired or revoked | Check the key: `whoami` shows what it may do |
| 4 | Not found, or gone | Check the name or ID (`services list`, `sandbox list`) |
| 5 | Refused: a conflict, a precondition, an invalid parameter, a quota | Read the reason; do not retry it unchanged (only a quota on what is awake at once frees with time) |
| 6 | Rate limited, or unavailable after retries | Wait, then try again |
| 7 | The deployment, build or run failed | Read the build output or the logs |
| 8 | The wait timed out; the work goes on | `impulse-compute operations wait OPERATION` |
| 9 | Overtaken by a newer deployment | Nothing to fix: a later one replaced it |
| 10 | No answer: the network, DNS or TLS | Check the connection and `--api` |
| 124 | `sandbox exec`: the command ran out of time (`--timeout`, 300 s by default); `jobs run --wait`: the run or the wait did | Give it longer, or find why it hangs |
| 125 | `sandbox exec`: the command never ran (the sandbox is gone, or the API refused) or was lost; `jobs run --wait`: the run ended with no exit code, or the wait failed | Read the message |
| 128+n | `sandbox exec`: the command was killed by signal n | |
| 130 | Interrupted | |

`sandbox exec` and `jobs run --wait` otherwise exit with the command's or the run's own exit code.

## The key

- **Exit 2, "no key":** nothing is logged in. Run `impulse-compute login` (the key from stdin or a prompt), or set
  `COMPUTE_API_KEY`. Never paste a key into a chat, an issue or a command line.
- **Exit 3:** the key is wrong, expired, revoked, or may not do this. `impulse-compute whoami` shows its
  permissions; use a key that may.

## A deploy

- **"the source has no Dockerfile, package.json or deno.json":** point at the right directory (`--root`, or the
  path), name the Dockerfile (`--dockerfile PATH`), or add the file: naming a builder does not help.
- **"package.json has no start script, and the source has no main file":** add a `start` script, or a `main`, or a
  `server.js`, `index.js`, `app.js` or `main.js`.
- **Exit 7, the build failed:** the build's output above the error says why (a dependency, a compile error). Fix it
  locally first; the deployment before it still serves.
- **Exit 7, it built but never served:** it must listen on `$PORT` (8080 by default), on all interfaces, and answer
  soon after it starts. `impulse-compute logs SERVICE` shows what it printed.
- **Exit 8, the wait timed out:** the deploy goes on. `impulse-compute operations wait OPERATION`, or
  `impulse-compute deployments list SERVICE`.
- **Exit 9, superseded:** a later deployment went live first. Nothing to fix.
- **A push to GitHub deployed nothing:** check that the service's source is that repository and branch, and that
  auto-deploy is on (`impulse-compute services source SERVICE`, with no flags, shows them), and that the push changed
  something under the service's root. A push skipped for one of these posts no status on its commit; a deploy that
  ran and failed posts a red one with the reason.

## Limits

- **Exit 5, `quota_exceeded`, for `concurrent_vcpu` or `concurrent_memory_mb`:** what is awake at once. It frees as
  services sleep and sandboxes end: destroy what is no longer needed, or wait a little and try again.
- **Exit 5, `quota_exceeded`, for `disk_gb`:** the environment keeps its plan's disk or more (its sleeping services'
  and paused sandboxes' memory snapshots, its services' and jobs' images), so nothing new that keeps disk starts: no new
  service, deployment, job, template or sandbox. What you have keeps running, and rollbacks and restarts still work.
  Delete sandboxes, services or jobs you no longer need, or raise the limit (a disk pack, or a larger plan): new work is
  admitted again at once ([Alerts](alerts.md#disk)).
- **Exit 5, `quota_exceeded`, for any other limit** (services, sandboxes, a month's hours or builds, a file's size):
  waiting changes nothing. The message names the limit and what raises it; do not retry it unchanged.
- **Exit 6, rate limited:** wait (the CLI already retried), then try again.
- **Everything answers slowly and transfers crawl, with no errors:** the environment may have used its month's egress
  allowance. `GET /usage` then says `"egress": {"slowed": true}`, and a critical `usage` alert names `egress_gb_month`.
  Its workloads' outbound traffic stays slowed, sharing the rate your limits name, until an egress pack raises the
  allowance or the month ends (UTC).

## Sandboxes

- **It cannot reach the network** (DNS fails, connections refused): it was made without a firewall policy, or with
  one that does not allow it. A built-in policy never changes: make another sandbox with `--firewall open`, or with one
  of the environment's policies that allows what it needs; changing that policy changes its sandboxes' network too
  ([Sandboxes](sandboxes.md)).
- **It ended** (its time to live, 5 minutes without `--ttl`, or destroyed): `sandbox exec` exits 125 and the other
  sandbox commands 4, each with the API's `resource_not_found`. Make another, with a longer `--ttl`.
- **A command is killed at 300 seconds** (exit 124): `sandbox exec --timeout SECONDS` gives it longer, a day at most;
  the sandbox's own time to live still applies.

## Functions

- **401 from a function:** the call needs the project's anon or service-role key, or a signed-in user's token, as
  `Authorization: Bearer`; or the service has no binding to the project's Auth. Set `verify_jwt = false` in
  `supabase/config.toml` only for a function meant to be public.
