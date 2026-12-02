# Alerts

Compute tells you when something in your environment needs attention before it becomes an outage: a budget nearly
spent, a service held back at your plan's capacity, a custom domain whose certificate will not renew. Each is an
**alert**: opened once, changed as it gets worse or better, resolved when it is over. Read them with the CLI or the API,
follow them as a feed, or have them sent to a webhook of yours. Your hosting provider reads them too, and may email
you about them.

## What raises one

| Kind | Opens when | Level |
|---|---|---|
| `usage` | the month's build minutes, sandbox hours or egress pass 80% of your plan's, then 100% (past all of its egress, your workloads are slowed: below) | warning at 80%, critical at 100% |
| `disk` | the disk your workloads keep passes 80% of your plan's, then 100%, when new work that keeps disk is refused ([below](#disk)) | warning at 80%, critical at 100% |
| `tracing_paused` | today's trace units are spent: tracing pauses until the next UTC day | warning |
| `held` | a service is held back at your plan's awake capacity | warning; critical while none of its instances runs |
| `refused` | a wake, a job run, a scheduled run or a function call was refused at your plan's capacity | critical for a wake (a visitor saw it), warning otherwise |
| `domain` | a custom domain needs attention (below) | warning; critical when its certificate expired or its name is held elsewhere |
| `vulnerability` | a service runs packages with known vulnerabilities worth acting on ([known vulnerabilities](vulnerabilities.md)) | warning; critical when one is critical or a package is reported as malicious |

A domain's alert says why in its threshold: `renewal_blocked` or `renewal_failing` (for a day), `renewal_overdue`,
`rate_limited` (the certificate authority's limit held the renewal back), `service_not_serving`, `not_routed` (it
names no service), `issuance_failed`, `certificate_expired` or `claimed_elsewhere`.

Each alert has a **subject** (a limit's name, a service's ID, a refusal's site and limit such as
`wake:concurrent_vcpu`, a domain's ID), a **level**, a **threshold** (80 or 100 for a share of a limit, the most severe
advisory's severity for a vulnerability, otherwise a cause) and **fields** (a limit's value and use, a service's name,
a domain's hostname, a service's advisories). Each change is a new
**revision**. An alert resolves when its period ends (`period_ended`: a month's budget at the month's turn; a day's
tracing pause, disk reading or refusals at the UTC day's), when a raised limit lifts it (`limit_raised`: a budget back
under 80%, disk under 80% of a raised limit, tracing no longer paused), when its condition clears (`cleared`: a service free of holds for an hour,
deleted ones included; a domain set right; a deployment with nothing left to fix), or when its domain or service is
removed (`removed`). A refusal or a held service
raises at most one alert a UTC day, however often it happens.

## When the month's egress is used

Your plan includes an amount of egress each calendar month (UTC): everything your services, jobs, sandboxes and builds
send, their answers to visitors included, less what the platform drops (traffic a firewall policy refuses, or past a
rate limit). `GET /usage` shows it as the `egress_gb_month` budget, in GB (a billion bytes). At
80% of it a `usage` alert opens as a warning; at 100% the alert turns critical, and your workloads' outbound traffic is
**slowed, not stopped**, to the rate your limits name (`egress_slowed_mbps`, in megabits a second), shared between them:
starting more workloads sends no more, though each keeps at least 0.1 Mbit/s. Your services keep answering, more slowly. Full speed returns within a minute of an egress pack raising your allowance, or of the month
ending. `GET /usage` says which it is now: `"egress": {"slowed": true, "slowed_mbps": 1}`.

## Disk

Your plan's disk limit (`disk_gb`) counts what your environment keeps: the memory snapshots of its sleeping services
and paused sandboxes, and the images of its services' current and previous deployments and of its jobs. At the limit,
nothing new that keeps disk starts: a new service, deployment, job, job version, template or sandbox is refused
(`429 quota_exceeded`, naming `disk_gb`). Everything you have keeps working: services serve, sleep and wake, sandboxes
pause and resume, jobs run, rollbacks and restarts go on, and you can always delete. Delete sandboxes, services or jobs
you no longer need, or raise the limit (a disk pack, or a larger plan), and new work is admitted again at once.

A disk alert opens within ten minutes of passing 80%, and turns critical within ten minutes of reaching 100%. It stays
open until its UTC day ends, or until a raised limit lifts it: freeing disk lifts the refusal at once, and
`GET /usage` answers `"disk": {"full": true}` only while new work is refused.

## Reading them

```sh
impulse-compute alerts list                  # the open alerts, newest first
impulse-compute alerts list --all            # resolved ones too
impulse-compute alerts events --follow       # each new event as it happens
```

`GET /usage` shows each budget's share and names the open alerts about it; a domain's view names its own. Over the API, `GET /alerts` lists them with the feed's head (`feed_cursor`), and
`GET /alert-events?after=CURSOR` reads every event after it, oldest first: take the snapshot, then follow the feed from
its cursor, and you miss nothing. A cursor the feed no longer keeps (events are kept 30 days) answers
`410 cursor_expired`: read `GET /alerts` again.

## Webhooks

A webhook receives each event as it happens, signed, at an HTTPS URL of yours. An environment has up to five, each with
its own URL and, if you like, a filter.

```sh
impulse-compute alerts webhook add https://hooks.example.com/compute-alerts
impulse-compute alerts webhook add https://ops.example.com/pager --kinds refused,held --min-level critical
```

A filter chooses the alerts a webhook is sent: by kind, and by the lowest level. Once it is sent an alert, it is sent
every later revision of that alert, whatever its level, so a critical alert's fall back to a warning and its resolution
reach a pager filtered to critical.

The URL is `https` on port 443 at a public host name. Adding prints the webhook's **signing secret**, shown this once:
give it to your receiver, which checks each delivery with it. A secret lost is replaced by rotating (below), or by
removing the webhook and adding it again.

### Verifying it

A webhook receives nothing until its receiver proves it wants the events: verify it once the receiver is running.

```sh
impulse-compute alerts webhook verify whk_01j...
```

Compute sends a signed challenge, `{"type": "webhook.challenge", "challenge": "…", "webhook": "whk_…"}`, and the
receiver answers `200` with `Content-Type: application/json` and the same value: `{"challenge": "…"}`. Until then the
webhook waits; events from its making are kept for it and sent once it is verified, within the day. One never verified
is removed after a day. `impulse-compute alerts webhook test whk_01j...` sends it a signed `webhook.test` event at any
time after.

### Checking the signature

Deliveries are signed as [Standard Webhooks](https://www.standardwebhooks.com/) sign them, so its libraries
(`standardwebhooks` on npm and PyPI) verify them. Each request carries `webhook-id` (the event's ID), `webhook-timestamp`
(Unix seconds) and `webhook-signature` (`v1,` and a base64 HMAC-SHA256 of `ID.TIMESTAMP.BODY`, keyed by the bytes the
secret's base64 after `whsec_` decodes to). Check it against the raw body, and refuse a timestamp more than five minutes off: each attempt
is signed afresh, so a retry is never refused for its age.

```js
import crypto from "node:crypto";
import express from "express";

function signed(secret, headers, body) {
  const id = headers["webhook-id"], ts = headers["webhook-timestamp"];
  if (!id || !ts || Math.abs(Date.now() / 1000 - Number(ts)) > 300) return false;
  const key = Buffer.from(secret.slice("whsec_".length), "base64");
  const want = crypto.createHmac("sha256", key).update(`${id}.${ts}.`).update(body).digest("base64");
  return (headers["webhook-signature"] ?? "").split(" ").some((s) =>
    s.startsWith("v1,") && s.length - 3 === want.length && crypto.timingSafeEqual(Buffer.from(s.slice(3)), Buffer.from(want)));
}

const app = express();
app.post("/compute-alerts", express.raw({ type: "application/json" }), (req, res) => {
  if (!signed(process.env.COMPUTE_ALERTS_SECRET, req.headers, req.body)) return res.status(401).end();
  const msg = JSON.parse(req.body);
  if (msg.type === "webhook.challenge") return res.json({ challenge: msg.challenge });
  console.log(msg.summary); // alert.opened, alert.changed, alert.resolved, feed.gap or webhook.test
  res.status(204).end();
});
app.listen(process.env.PORT ?? 8080);
```

```python
import base64, hashlib, hmac, time

def signed(secret: str, headers, body: bytes) -> bool:
    msg_id, ts = headers.get("webhook-id"), headers.get("webhook-timestamp")
    if not msg_id or not ts or abs(time.time() - int(ts)) > 300:
        return False
    key = base64.b64decode(secret.removeprefix("whsec_"))
    want = base64.b64encode(hmac.new(key, f"{msg_id}.{ts}.".encode() + body, hashlib.sha256).digest()).decode()
    return any(s.startswith("v1,") and hmac.compare_digest(s[3:], want) for s in headers.get("webhook-signature", "").split(" "))
```

**Check signatures; never allowlist Compute's addresses.** Every environment's deliveries leave from the same
addresses, so an address says nothing about who sent a request: only the signature does.

A webhook's scheme and host are shown to every key that reads the environment and kept in its audit log; its path and
query only to keys that manage it. A receiver whose host name is itself the secret (some hosted endpoints) is better
put behind a host of your own.

### What it receives

Each event, as the feed serves it:

```json
{
  "version": 1,
  "id": "aev_01jd8x…",
  "type": "alert.opened",
  "at": "2026-11-18T10:02:11Z",
  "backfill": false,
  "environment": {"id": "env_01j…", "handle": "acme"},
  "alert": {"id": "alr_01jd8x…", "kind": "usage", "subject": "build_minutes_month", "period": "2026-11", "level": "warning",
            "threshold": "80", "revision": 1, "state": "open", "fields": {"limit": "build_minutes_month", "value": 500, "use": 412.5},
            "opened_at": "2026-11-18T10:02:11Z", "changed_at": "2026-11-18T10:02:11Z", "resolved_at": null, "resolution": null},
  "summary": "Opened: build_minutes_month at 80% of the plan's"
}
```

- Each event is delivered **at least once within a day, in no particular order**: use the alert's `revision` to keep
  the newest, and the event's `id` to drop a repeat.
- Answer `2xx` to take it. A network failure, a timeout, `408`, `425`, `429` or a `5xx` is retried, from 5 seconds to
  5 minutes apart (a `Retry-After` of up to an hour is honoured); a redirect or another `4xx` ends that delivery. A
  request gets 5 seconds.
- `feed.gap` says your environment passed the feed's thousand events in a UTC day: the feed, and so its webhooks,
  carry nothing more until the next UTC day begins (its `gap.resumes_at`); read `GET /alerts` again then.
- An event never holds a secret, a variable's value, a log's or request's content, a key, or anything of another
  environment.

### Pausing, moving and rotating

```sh
impulse-compute alerts webhook list                                 # each one's state, its last delivery, what waits
impulse-compute alerts webhook pause whk_01j...                     # its deliveries wait, a day at most
impulse-compute alerts webhook resume whk_01j...                    # what waits is sent
impulse-compute alerts webhook set-url whk_01j... https://new.example.com/alerts
impulse-compute alerts webhook verify whk_01j...                    # the new URL takes over once it echoes
impulse-compute alerts webhook rotate whk_01j...                    # a new secret, shown once; both sign
impulse-compute alerts webhook activate whk_01j...                  # the old secret signs nothing more
impulse-compute alerts webhook remove whk_01j...
```

A webhook also pauses on its own, saying why: when its receiver answers `410` (`gone`), after 20 deliveries in a row
its receiver refused (`failures`), or when its host name resolves to no public address (`address_refused`). Resume it
once fixed; one whose receiver answered `410` is verified again first (resuming it waits for its challenge's echo).
While a rotation's new secret is staged, each delivery carries both signatures, so update the receiver at leisure and
then activate; seven days after the rotation the new secret is activated on its own.

Challenges and tests take turns: one at a time, and six a minute, an environment.

### Chat services

Slack, Discord, Teams and similar can't echo a challenge or check a signature. Put a small relay between them: a
receiver like the one above that verifies the delivery, then posts `summary` to the chat service's own webhook URL. A
Compute service can be that relay.
