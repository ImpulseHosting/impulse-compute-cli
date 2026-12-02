# Jobs and functions

## Jobs

A job is code that runs to completion: a migration, a report, a batch. Each run is a microVM of its own, made for it and
never started again.

**Making one** is through the SDKs or the API ([The Compute API](api.md)): `POST /jobs` with a `name` and a `source` (an upload, as a
deploy's, or an image), and optionally `runtime`, `max_runtime` (at most 720h; there is no other wall-clock limit),
`max_attempts` (1 to 3, by default 1: how many times a run is made when it exits non-zero), `bindings` and
`firewall_policy` (`open` by default). `POST /jobs/{job}/versions` builds a new version of its code.

**Running one:**

```sh
impulse-compute jobs list
impulse-compute jobs run nightly-report --arg 2026-01-02 --wait     # exits with the run's exit code (124: out of time)
impulse-compute jobs run nightly-report --follow                    # streams its logs until it ends
impulse-compute logs run_...                                        # a run's output, later
```

A run lost to the platform (its host gone) is made again without spending an attempt, so **a job must be safe to run
twice**. A run's output is kept with it, its last part redacted of the job's secrets.

**On a schedule:** `POST /jobs/{job}/schedules` with `cron`: five fields, in UTC, as cron reads them (`*/15 * * * *`,
`0 3 * * MON-FRI`; no seconds, no `@daily`, no time zone), at most once a minute. `overlap` says what a tick does while
the last run is still going: `forbid` (skip it, the default), `allow` (run beside it) or `replace` (stop the last one).
Ticks missed while the platform was down are made up as one run, if under an hour late.

## Functions

A `function` service serves edge functions laid out as Supabase's CLI lays them out, on Supabase's own runtime, so
`supabase-js` calls them with only the URL changed. Moving functions from Supabase: [Supabase compatibility](supabase.md).

```sh
impulse-compute services create edge --kind function
impulse-compute deploy --service edge .      # a directory holding supabase/functions/NAME/index.ts
```

- **The tree:** `supabase/functions/NAME/index.ts` for each function; a function's imports from its own `deno.json`,
  else the tree's import map. `supabase/config.toml`'s `[functions.NAME]` sets `enabled`, `verify_jwt`,
  `entrypoint`, `import_map` and `static_files`. Each function is bundled with its imports when it builds, so nothing is
  fetched while it runs, and a deployment whose function throws as it loads never goes live.
- **The URL:** each function answers at `SERVICE_URL/functions/v1/NAME` (and `SERVICE_URL/NAME`).
- **Callers:** with `verify_jwt` on (the default), a call must carry `Authorization: Bearer` with the bound Impulse
  project's anon or service-role key, or one of its signed-in users' tokens; the platform checks it before the
  function runs, and refuses the rest. That needs the service bound to the project's Auth ([Variables and secrets](configuration.md)).
  With `verify_jwt = false`, anyone may call the function. A browser's CORS preflight (`OPTIONS`) is passed to the
  function unchecked, as on Supabase: answer it without doing work.

```js
import { createClient } from "@supabase/supabase-js";

const supabase = createClient(SERVICE_URL, ANON_KEY);
const { data, error } = await supabase.functions.invoke("hello", { body: { name: "Ada" } });
```

A signed-in app passes its user's token instead (`createClient(SERVICE_URL, ANON_KEY, { accessToken: async () =>
token })`). A schedule
can call a function on its cron, as `pg_cron` calls an Edge Function, through the API.
