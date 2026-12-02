# Variables, secrets and project bindings

## Variables and secrets

```sh
printf %s "$VALUE" | impulse-compute env set LOG_LEVEL --scope web
printf %s "$VALUE" | impulse-compute secrets set STRIPE_KEY --scope web --apply restart
impulse-compute env list --scope web          # names and values
impulse-compute secrets list --scope web      # names only: a secret's value is never shown again
impulse-compute env unset LOG_LEVEL --scope web
```

- **The value comes from stdin**, never from the command line, so it stays out of shell history and process lists.
  `--allow-empty` sets an empty variable (never a secret).
- **Scope:** `--scope NAME` is one service's or job's; without it, the environment's, for every service and job. A
  service's own value wins over the environment's. A scope is a name: deleting a service keeps the variables and
  secrets scoped to it, and a service made later with that name has them. Unset them when it is gone for good.
- **When it applies:** at the service's next deploy (`--apply next_deploy`, the default), or now: `--apply restart`
  restarts the service from its current image with the new value.
- **Never** put a secret in code, a Dockerfile, a build argument, a commit, a log or a chat.

## Cloaked secrets

A cloaked secret never enters the workload: it gets a placeholder, and the egress proxy outside its VM puts the value
into the request headers you name, for the hosts you name only:

```sh
printf %s "$OPENAI_KEY" | impulse-compute secrets set OPENAI_API_KEY --cloak api.openai.com --cloak-header Authorization
```

Use one for a key that only has to reach one API. The full guide is [Cloaked secrets](cloaked-secrets.md).

## Project bindings

An environment can hold bindings to your Impulse project (its Postgres, its Objects storage, its Auth),
pushed by the platform when the project is connected. A service or job opts in to a binding by name in its
configuration (through the API), and the binding's variables join its environment. How a binding gives its
credentials is set when the platform pushes it:

- **Postgres, proxied:** `DATABASE_URL` names a connection proxy on the workload's host and holds no password. The
  proxy signs in for the workload, so the password never reaches it, and a rotated password restarts nothing.
- **Objects storage, per workload:** the AWS SDKs find short-lived keys themselves (the workload has
  `AWS_CONTAINER_CREDENTIALS_RELATIVE_URI`, as on AWS's container platform); `AWS_ENDPOINT_URL_S3`, `S3_ENDPOINT`,
  `S3_REGION` and `S3_BUCKET` name the storage. Never set AWS keys yourself. A key reaches the binding's whole bucket
  unless the workload's opt-in names a prefix; it lasts 4 hours and is replaced with 2 left, so a workload rides out
  a 2-hour outage, and a key an SDK holds keeps working until it ends (up to 4 hours after its binding is deleted). A
  workload takes one per-workload storage binding.
- **Postgres or storage, otherwise:** the binding's variables carry its credentials as they are (a connection string
  with its password). They are the binding's: never copy them into variables, secrets or code of your own.
- **Auth:** a `function` service verifies its callers with the project's keys and its users' tokens
  ([Jobs and functions](jobs-and-functions.md)); a sandbox can act as one of the project's users
  ([Scoped sandboxes](scoped-sandboxes.md)).
- **For a `function` service,** the Auth binding's keys and a Postgres binding's URL also come under the names Supabase
  gives them, such as `SUPABASE_PUBLISHABLE_KEY` and `SUPABASE_DB_URL`, wherever no variable of that name is set
  otherwise ([Supabase compatibility](supabase.md#your-projects-keys-under-supabases-names)).
