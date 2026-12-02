# Supabase compatibility

Compute runs Supabase Edge Functions on Supabase's own edge runtime, from the same `supabase/functions` tree, and
`supabase-js` calls them with only the URL changed. Your functions keep their layout, their `config.toml` settings and
their imports. Supabase's own Edge Functions examples are built and called this way in Compute's tests; most functions
run as they are written, and [Where it differs](#where-it-differs) lists what does not carry over.

## Deploying your functions

```sh
impulse-compute services create edge --kind function
impulse-compute deploy --service edge .      # the directory holding supabase/functions
```

- **The tree:** `supabase/functions/NAME/index.ts` (or `index.js`) for each function, as Supabase's CLI lays it out; a
  source with no `supabase/functions` may hold `functions/NAME/` at its root instead. A directory whose name starts with
  `_` (such as `_shared`) is shared code, not a function.
- **`supabase/config.toml`:** `[functions.NAME]` sets `enabled`, `verify_jwt`, `entrypoint`, `import_map` and
  `static_files`. Any other key is ignored, and the build's output names it.
- **Imports** come from a function's own `deno.json` or import map, else the tree's. Each function is bundled with its
  imports when it builds, so nothing is fetched while it runs, and a `deno.lock` beside them is used as it is.
- **A deploy is the whole tree,** and each deploy is a version: `impulse-compute deployments rollback edge` brings back
  the one before. A deployment whose function throws as it loads never goes live.

## Calling them

Each function answers at `SERVICE_URL/functions/v1/NAME`, and at `SERVICE_URL/NAME`. With `supabase-js`, use the
service's URL where you used your project's:

```js
import { createClient } from "@supabase/supabase-js";

const supabase = createClient(SERVICE_URL, ANON_KEY);
const { data, error } = await supabase.functions.invoke("hello", { body: { name: "Ada" } });
```

A signed-in app passes its user's token: `createClient(SERVICE_URL, ANON_KEY, { accessToken: async () => token })`.

## Who may call a function

With `verify_jwt` on (the default), a call must carry `Authorization: Bearer` with one of your project's keys (anon or
service role) or a token your project's Auth issued to a signed-in user. Compute checks it before the function runs,
and before a sleeping service wakes: a call without one is answered `401`, and neither wakes nor scales the service.
A browser's CORS preflight (`OPTIONS`) is passed to the function unchecked, as on Supabase, so answer it without doing
work. This needs the
service bound to your project's Auth ([Variables, secrets and bindings](configuration.md)). Set `verify_jwt = false`
in `supabase/config.toml` only for a function meant to be public, such as a webhook receiver that checks its own
signature.

## Coming from Supabase

| On Supabase | On Compute |
|---|---|
| `supabase functions deploy` | `impulse-compute deploy --service edge .` |
| Deploying one function | A deploy of the whole tree, with that function changed |
| `supabase secrets set NAME=value` | `printf %s "$VALUE" \| impulse-compute secrets set NAME --scope edge` |
| `SUPABASE_URL`, `SUPABASE_ANON_KEY`, `SUPABASE_SERVICE_ROLE_KEY` | Set for you by the service's binding to your project's Auth |
| `SUPABASE_PUBLISHABLE_KEY` and `SUPABASE_SECRET_KEY`, and their `KEYS` forms | Set for you from the same binding: your project's anon and service-role keys ([below](#your-projects-keys-under-supabases-names)) |
| `SUPABASE_DB_URL` | Set for you by the service's binding to your project's database: its URL, the same as the binding's `DATABASE_URL` |
| A function called on a schedule by `pg_cron` | A schedule of the function, made through the Compute API (`POST /services/{service}/schedules`): five-field cron, in UTC |
| Function logs in the dashboard | `impulse-compute logs edge`, with each function's name on its lines |

## Your project's keys under Supabase's names

A function service gets your project's keys and its database's URL under the names Supabase gives them, so code
written for Supabase finds them:

| Variable | Holds |
|---|---|
| `SUPABASE_PUBLISHABLE_KEY` | Your project's anon key, from the service's binding to your project's Auth |
| `SUPABASE_SECRET_KEY` | Your project's service-role key, from the same binding |
| `SUPABASE_PUBLISHABLE_KEYS`, `SUPABASE_SECRET_KEYS` | The same keys as `{"default":"KEY"}`, the form Supabase gives them in |
| `SUPABASE_DB_URL` | The URL of the service's binding to your project's database, the same as its `DATABASE_URL` (the first, if the service has two) |

- **A variable of the same name wins.** Each is set only where the service has no variable of that name: one you set for the
  service or for the whole environment, or one a binding gives, is used instead. `SUPABASE_PUBLISHABLE_KEYS` and
  `SUPABASE_SECRET_KEYS` then hold the key that `SUPABASE_PUBLISHABLE_KEY` and `SUPABASE_SECRET_KEY` hold, so
  `@supabase/server`, which reads the `KEYS` form first, uses the key you chose. Like any variable, a change reaches
  the service when it next deploys or restarts.
- **These are the keys your project's Auth issues,** not Supabase's newer `sb_publishable_` and `sb_secret_` keys.
  `@supabase/server`'s `withSupabase` takes them: its `publishable` and `secret` modes compare a call's `apikey`
  header with them, so turn `verify_jwt` off for a function that uses those modes (Compute removes `apikey` from a call
  it verified), and its `none` mode works as on Supabase. Its `user` mode checks a signed-in user's token against
  signing keys your project's Auth does not publish yet, so it refuses those calls for now: keep `verify_jwt` on for a
  function that only signed-in users may call, and read the user with `supabase-js` (`supabase.auth.getUser(token)`).
- **They stay secret.** The keys under these names are redacted from the service's logs as the keys themselves are.

## Where it differs

- **`SUPABASE_URL` is your project's Auth URL.** Inside a function, `supabase.auth` works; `supabase.from()`,
  `.storage` and invoking another function through it have no endpoint there. Reach your database through its
  binding's URL and your storage through its own binding.
- **A proxied database binding's URL** (in `DATABASE_URL` and `SUPABASE_DB_URL`) has no password and TLS off, to a
  proxy on the function's own host: code that insists on TLS to it fails.
- **The publishable and secret keys are your project's anon and service-role keys** (above), so a function that checks
  for Supabase's newer `sb_` keys by their form refuses them.
- **A call Compute verified reaches your function with its `Authorization` header alone:** an `apikey` header is
  removed. A function that checks `apikey` itself needs `verify_jwt = false`.
- **Runtime limits** are Supabase's: a request idle for 150 seconds ends, and a function's worker runs for at most 400
  seconds. A function service has at least 512 MB of memory, shared by its functions.
- **Work a function leaves running** (`EdgeRuntime.waitUntil`) pauses while the service sleeps, as everything in a
  sleeping service does.
- **Each function is not its own machine:** a service's functions share its microVM, each in its own isolate, so put
  functions that must not share memory in services of their own.

## Supabase's client libraries elsewhere

Your project's Auth speaks Supabase's Auth API, so `supabase-js` and Supabase's other client libraries sign users in
against it. A sandbox can act as one of those users, with only that user's access to your data
([Scoped sandboxes](scoped-sandboxes.md)).
