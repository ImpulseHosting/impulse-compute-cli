# Traces

See where a request spends its time. Your services, functions and job runs send their OpenTelemetry spans to Compute,
which keeps them seven days; read them as a waterfall in the CLI, as JSON from the API, through MCP, or as OTLP JSON in
the tools you already use, or have them sent on to your own collector.

## Sending spans

Compute tells each workload where to send its spans as it starts, through the standard OpenTelemetry variables
(`OTEL_EXPORTER_OTLP_ENDPOINT` and the rest), so your code needs an OpenTelemetry SDK and no configuration:

- **Node:** `npm install @opentelemetry/api @opentelemetry/auto-instrumentations-node`, and start your app with
  `node --require @opentelemetry/auto-instrumentations-node/register server.js`.
- **Python:** `pip install opentelemetry-distro opentelemetry-exporter-otlp`, run `opentelemetry-bootstrap -a install`
  in your build, and start your app with `opentelemetry-instrument python app.py`.
- **Deno:** nothing to add. A service Compute builds as a Deno app runs with Deno's own OpenTelemetry on
  (`OTEL_DENO=true`), which traces `Deno.serve` and `fetch` with no code; your `console` output stays your log. Set
  `OTEL_DENO=false` to turn it off.
- **Function services:** nothing to add. A sampled request's trace holds the gateway's span, which names its function
  (`impulse.function`), with the function's own request beneath it and a span for each `fetch` it makes, each naming
  the function in `faas.name`. Spans your code makes with OpenTelemetry's API (`npm:@opentelemetry/api`) join them;
  in a request that was not sampled, the API's calls cost nothing. Tracing never takes the room another request
  needs: while a function service runs as many functions at once as its memory allows, a sampled request may run
  untraced, and its trace then holds the gateway's span alone. Spans your code makes outside a request (as its module
  loads, or on a timer) begin traces of their own. A function service whose variables configure an exporter of its
  own records no spans of its functions.
- **Anything else:** any OpenTelemetry SDK that reads the standard `OTEL_*` variables.

Each span carries the workload that made it (the service's name, or the job run's ID) and the service's deployment.

## The gateway's spans

Every request to a service is traced by the gateway in front of it, with no code of yours: a span named by the
request's method, with its path (never its query string), host, protocol, status and duration. A request that waited
for the service to start (a cold start) has a `wake` span beneath it. The gateway passes the trace on in the standard
`traceparent` header with its own span as the parent, so an instrumented service's spans sit beneath the gateway's,
and it continues a trace your caller started. The answer to a traced request names its trace in
`X-Impulse-Trace-Id`: `impulse-compute traces get` reads it. A request that fails (a 5xx) is traced even when it was
not sampled, a few a minute for each service. `X-Impulse-` headers are Compute's own: any your service sets on an
answer is removed.

**Your own exporter wins.** A workload whose variables or image set `OTEL_EXPORTER_OTLP_*`, `OTEL_TRACES_EXPORTER` or
`OTEL_SDK_DISABLED` configures OpenTelemetry itself: Compute sets none of its variables, keeps only what it sends to
Compute, and the gateway records no span of its requests and passes their `traceparent` as it came. Your own `OTEL_RESOURCE_ATTRIBUTES` are kept, and `OTEL_SERVICE_NAME` is left to you when they name
`service.name`.

A workload under a firewall policy that lets nothing out (`none`) sends no spans of its own; the gateway still traces
its requests. Sandboxes and builds send none.

## Reading traces

```sh
impulse-compute traces list                 # the newest traces: root span, workload, duration, spans, status
impulse-compute traces list web --errors    # a service's traces with an error
impulse-compute traces list --slower 500ms  # traces that took at least half a second
impulse-compute traces get 4bf92f3577b34da6a3ce929d0e0e4736
```

`traces get` draws each span under its parent with a bar of when it ran:

```
4bf92f3577b34da6a3ce929d0e0e4736  GET  web  412 ms  5 spans  error
  GET           web  gateway  [##########################]    412 ms  500 error
  ├ wake        web  gateway  [####                      ]     61 ms
  └ POST /cart  web           [    ######################]    340 ms  error
    ├ SELECT    web           [     #######              ]     96 ms
    └ fetch     web           [           ###############]    210 ms  503
```

`--json` prints the spans with their attributes and events; `--otlp` prints them as OTLP JSON, which Jaeger and other
OpenTelemetry tools import. A trace shows at most 2,000 spans, and past a bound on the attributes they hold, the rest
without their attributes; `truncated` says when anything was left out.

From the API: `GET /traces` lists summaries (by `workload`, `since`, `min_duration_ms` and `status`), and
`GET /traces/{trace_id}` answers one trace's spans (`?format=otlp` for OTLP JSON). A filter that matches few traces can
answer a page shorter than its limit, even an empty one, with a `next_cursor` to go on: the list ends when
`next_cursor` is null. Coding agents read traces through the MCP server's `trace_list` and `trace_get`.

## Turning it off, sampling, and limits

Tracing is on for every environment, keeping every trace a workload samples.

```sh
impulse-compute tracing                   # on or off, the sample ratio, today's trace units
impulse-compute tracing --sample 0.1      # keep a tenth of traces
impulse-compute tracing --off             # keep none
impulse-compute tracing --on
```

Turning tracing off stops keeping spans at once. Turning it on, or a new sample ratio, reaches the gateway at once and
each workload when it next starts (a restart or a deploy): `impulse-compute tracing` counts the running instances that
started while it was off. On a busy day Compute samples requests at a lower ratio than yours, so the day's units last
until midnight UTC; `impulse-compute tracing` says when it does.

Your plan keeps a number of **trace units** a day (UTC): a span of up to 2 KiB as kept is one unit. Sampled spans may
take nine tenths of them, and no minute more than an hour's worth of what is left of the day, so a burst cannot spend
the day; a tenth is kept for spans of failed requests the gateway did not sample. Once the nine tenths are spent, spans
are not kept until the day ends, and `impulse-compute tracing` shows tracing as paused. `GET /usage` shows the day's
units and what was dropped, and why.

## Sending traces to your own collector

Compute can also send every span it keeps to a collector of yours: an OpenTelemetry Collector, or a tracing service
that takes OTLP over HTTPS. Keep the collector's key as an environment secret cloaked to the collector's host and to
the header it goes in (the key then goes nowhere else), and point the export at the collector:

```sh
printf %s "$KEY" | impulse-compute secrets set COLLECTOR_KEY --cloak collector.example.com --cloak-header Authorization
impulse-compute tracing --export https://collector.example.com --header Authorization=COLLECTOR_KEY
impulse-compute tracing --no-export       # send to none
```

- The endpoint is the collector's OTLP/HTTP endpoint, https on port 443, under a public top-level domain: its base
  (spans go to `/v1/traces` under it) or its traces URL (ending in `/v1/traces`). Spans go as OTLP protobuf,
  gzip-compressed, up to 1,000 in a request (more when one trace's spans were kept together).
- Each `--header NAME=SECRET` names an environment secret (not a service's or a job's own) cloaked to the collector's
  host with that header among its cloak's headers. A secret holds the whole value the header sends, as
  `Bearer sk-...` for `Authorization`; an export's header values are 16 KiB at most in all. A collector that needs no
  key takes no header.
- Setting the export sends the collector a request with no spans and the headers: the export is set only when the
  collector takes it, and refused with its answer otherwise. An environment's export is tested at most 6 times in a
  clock minute, one at a time.
- Spans are sent as they are kept, within a minute or so, as Compute keeps them: secrets taken out and query strings
  cut, within your trace units. An export sends only what Compute keeps, at least once: a batch can arrive twice when
  the export is set again while it is being sent, or Compute restarts mid-request (each span keeps its IDs).
- When the collector does not answer, or answers 408, 429 or a 5xx, the spans are sent again, after 5 seconds, then
  longer each time, up to 5 minutes (or as long as its `Retry-After` asks). Spans kept more than an hour before they
  can be sent are left out. A request the collector refuses as too large (413) is sent in halves, and later ones are
  no larger until the export is set again; a trace's spans too large for it on their own are left out, the 413 shown
  as the last failure.
- Any other answer (a 401, say) stops the export, and so does a secret it names that is deleted, no longer cloaked to
  the collector, or no longer opens. Put the cause right, then run the same `impulse-compute tracing --export ...`
  again: it sends from where it stopped, up to an hour back.
- `impulse-compute tracing` shows how the export is going: delivering, retrying or stopped, the last failure, and the
  spans sent and left out today.

## What is kept

Spans are kept seven days. Before a span is kept, the values of the workload's secrets are taken out of it wherever
they appear, in their usual encodings, and the query string is cut from the URLs it records (`url.full`, `http.url`,
`http.target`; `url.query` is not kept): queries carry sign-in tokens, codes and signed links. Everything else your
code puts in a span is kept as it was sent, request paths included: keep personal data out of span names and
attributes. Only traces are kept: a workload's OpenTelemetry metrics
and logs are not (its standard output is its log).
