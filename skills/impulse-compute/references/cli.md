# impulse-compute: the commands

Made from the CLI's own help, which `impulse-compute COMMAND [SUBCOMMAND] --help` prints too; do not edit by hand.

Every command also takes the global flags:

- `--profile NAME`: the login profile to use (else `COMPUTE_PROFILE`, else the default one)
- `--api URL`: the Compute API's URL (a profile remembers its own)
- `--project ID`: the Platform project ID or slug (else `IMPULSE_PROJECT_ID` or active profile)
- `--json`: answer in JSON (one object per result or event), for scripts and agents
- `--debug`: show each API call (method, path, status, request ID)

A key comes from `COMPUTE_API_KEY` (with `COMPUTE_API_URL`), else from the profile `impulse-compute login` saved.

## action

```text
impulse-compute action: Invoke any customer-safe action on a project service by type or ID

Usage: impulse-compute action [flags] SERVICE ACTION

Flags:
  --data string
        JSON object payload for the action

```

## alerts

```text
impulse-compute alerts: The environment's alerts: list them, read their feed, send them to webhooks

Usage: impulse-compute alerts SUBCOMMAND [flags] ...

Subcommands:
  events   Read the alerts' feed from a cursor (--follow: as events arrive)
  list     List the environment's open alerts (--all: resolved ones too)
  webhook  The webhooks the environment's alerts are sent to

Run impulse-compute alerts SUBCOMMAND --help for a subcommand's flags.
```

### alerts events

```text
impulse-compute alerts events: Read the alerts' feed from a cursor (--follow: as events arrive)

Usage: impulse-compute alerts events [flags]

Flags:
  --after string
        a cursor the feed gave (alerts list prints one; by default, the feed's head: what comes next)
  --follow
        keep reading as events arrive

```

### alerts list

```text
impulse-compute alerts list: List the environment's open alerts (--all: resolved ones too)

Usage: impulse-compute alerts list [flags]

Flags:
  --all
        resolved alerts too

```

### alerts webhook

```text
impulse-compute alerts webhook: The webhooks the environment's alerts are sent to

Usage: impulse-compute alerts webhook SUBCOMMAND [flags] ...

Subcommands:
  activate WEBHOOK     Make the staged secret the webhook's own
  add URL              Add a webhook: prints its signing secret, shown this once
  list                 List the environment's alert webhooks
  pause WEBHOOK        Pause a webhook: its deliveries wait, a day at most
  remove WEBHOOK       Remove a webhook
  resume WEBHOOK       Resume a webhook: what waits is sent
  rotate WEBHOOK       Stage a new signing secret, shown this once
  set-url WEBHOOK URL  Change a webhook's URL: the old one serves until the new one is verified
  test WEBHOOK         Send a webhook a signed test event
  verify WEBHOOK       Send a webhook its challenge: echoed, it is active

Run impulse-compute alerts webhook SUBCOMMAND --help for a subcommand's flags.
```

#### alerts webhook activate

```text
impulse-compute alerts webhook activate: Make the staged secret the webhook's own

Usage: impulse-compute alerts webhook activate [flags] WEBHOOK

```

#### alerts webhook add

```text
impulse-compute alerts webhook add: Add a webhook: prints its signing secret, shown this once

Usage: impulse-compute alerts webhook add [flags] URL

Flags:
  --kinds string
        the alert kinds it receives, comma-separated (usage, tracing_paused, disk, held, refused, domain, vulnerability); all when absent
  --min-level string
        the lowest level it receives: warning (the default) or critical

```

#### alerts webhook list

```text
impulse-compute alerts webhook list: List the environment's alert webhooks

Usage: impulse-compute alerts webhook list [flags]

```

#### alerts webhook pause

```text
impulse-compute alerts webhook pause: Pause a webhook: its deliveries wait, a day at most

Usage: impulse-compute alerts webhook pause [flags] WEBHOOK

```

#### alerts webhook remove

```text
impulse-compute alerts webhook remove: Remove a webhook

Usage: impulse-compute alerts webhook remove [flags] WEBHOOK

```

#### alerts webhook resume

```text
impulse-compute alerts webhook resume: Resume a webhook: what waits is sent

Usage: impulse-compute alerts webhook resume [flags] WEBHOOK

```

#### alerts webhook rotate

```text
impulse-compute alerts webhook rotate: Stage a new signing secret, shown this once

Usage: impulse-compute alerts webhook rotate [flags] WEBHOOK

```

#### alerts webhook set-url

```text
impulse-compute alerts webhook set-url: Change a webhook's URL: the old one serves until the new one is verified

Usage: impulse-compute alerts webhook set-url [flags] WEBHOOK URL

```

#### alerts webhook test

```text
impulse-compute alerts webhook test: Send a webhook a signed test event

Usage: impulse-compute alerts webhook test [flags] WEBHOOK

```

#### alerts webhook verify

```text
impulse-compute alerts webhook verify: Send a webhook its challenge: echoed, it is active

Usage: impulse-compute alerts webhook verify [flags] WEBHOOK

```

## audit

```text
impulse-compute audit: The environment's audit events

Usage: impulse-compute audit [flags]

Flags:
  --actor string
        a key's ID, or a kind: key, platform, support, system
  --limit int
        how many, newest first (default 50)
  --since string
        events at or after this time (RFC 3339)

```

## auth

```text
impulse-compute auth: Manage project Auth users, sessions and roles

Usage: impulse-compute auth SUBCOMMAND [flags] ...

Subcommands:
  action ACTION       Invoke an Auth service action by name
  health              Check Auth service health
  roles               Show managed Auth role configuration
  sessions            List active Auth sessions
  usage               Show Auth service usage
  user-ban USER_ID    Ban an Auth user
  user-create EMAIL   Create an Auth user (optional --password-stdin)
  user-unban USER_ID  Unban an Auth user
  users               List Auth users (optional --search, --page, --per-page)

Run impulse-compute auth SUBCOMMAND --help for a subcommand's flags.
```

### auth action

```text
impulse-compute auth action: Invoke an Auth service action by name

Usage: impulse-compute auth action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        auth service ID or name

```

### auth health

```text
impulse-compute auth health: Check Auth service health

Usage: impulse-compute auth health [flags]

Flags:
  --service string
        auth service ID or name

```

### auth roles

```text
impulse-compute auth roles: Show managed Auth role configuration

Usage: impulse-compute auth roles [flags]

Flags:
  --service string
        auth service ID or name

```

### auth sessions

```text
impulse-compute auth sessions: List active Auth sessions

Usage: impulse-compute auth sessions [flags]

Flags:
  --service string
        auth service ID or name
  --user string
        filter sessions by user ID

```

### auth usage

```text
impulse-compute auth usage: Show Auth service usage

Usage: impulse-compute auth usage [flags]

Flags:
  --service string
        auth service ID or name

```

### auth user-ban

```text
impulse-compute auth user-ban: Ban an Auth user

Usage: impulse-compute auth user-ban [flags] USER_ID

Flags:
  --service string
        auth service ID or name

```

### auth user-create

```text
impulse-compute auth user-create: Create an Auth user (optional --password-stdin)

Usage: impulse-compute auth user-create [flags] EMAIL

Flags:
  --confirmed
        mark email address as confirmed
  --name string
        full display name for the user
  --password-stdin
        read initial user password from stdin (never as an argument)
  --service string
        auth service ID or name

```

### auth user-unban

```text
impulse-compute auth user-unban: Unban an Auth user

Usage: impulse-compute auth user-unban [flags] USER_ID

Flags:
  --service string
        auth service ID or name

```

### auth users

```text
impulse-compute auth users: List Auth users (optional --search, --page, --per-page)

Usage: impulse-compute auth users [flags]

Flags:
  --page int
        page number (default 1)
  --per-page int
        users per page (default 25)
  --search string
        filter users by email or name
  --service string
        auth service ID or name

```

## bindings

```text
impulse-compute bindings: List environment service bindings

Usage: impulse-compute bindings SUBCOMMAND [flags] ...

Subcommands:
  list  List the environment's service bindings

Run impulse-compute bindings SUBCOMMAND --help for a subcommand's flags.
```

### bindings list

```text
impulse-compute bindings list: List the environment's service bindings

Usage: impulse-compute bindings list [flags]

```

## cache

```text
impulse-compute cache: Manage project Cache (Valkey) metrics, config, snapshots and CLI

Usage: impulse-compute cache SUBCOMMAND [flags] ...

Subcommands:
  action ACTION         Invoke a Cache service action by name
  allowlist             List, add (--add) or remove (--remove) Cache IP allowlist entries
  cli [-- CLI_ARGS...]  Open an interactive valkey-cli/redis-cli session via VALKEY_URL
  config                Show Cache configuration
  flush                 Flush all keys from the Cache (--yes required)
  health                Check Cache (Valkey) service health
  metrics               Show Cache runtime metrics
  snapshots             List, create (--create) or restore (--restore) Cache snapshots

Run impulse-compute cache SUBCOMMAND --help for a subcommand's flags.
```

### cache action

```text
impulse-compute cache action: Invoke a Cache service action by name

Usage: impulse-compute cache action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        cache service ID or name

```

### cache allowlist

```text
impulse-compute cache allowlist: List, add (--add) or remove (--remove) Cache IP allowlist entries

Usage: impulse-compute cache allowlist [flags]

Flags:
  --add string
        add a CIDR or IPv4 address
  --label string
        optional label when using --add
  --remove string
        remove a CIDR or IPv4 address
  --service string
        cache service ID or name

```

### cache cli

```text
impulse-compute cache cli: Open an interactive valkey-cli/redis-cli session via VALKEY_URL

Usage: impulse-compute cache cli [flags] [-- CLI_ARGS...]

Flags:
  --url string
        Valkey/Redis URL (defaults to VALKEY_URL or REDIS_URL)

```

### cache config

```text
impulse-compute cache config: Show Cache configuration

Usage: impulse-compute cache config [flags]

Flags:
  --service string
        cache service ID or name

```

### cache flush

```text
impulse-compute cache flush: Flush all keys from the Cache (--yes required)

Usage: impulse-compute cache flush [flags]

Flags:
  --service string
        cache service ID or name
  --yes
        confirm flushing all keys in the cache

```

### cache health

```text
impulse-compute cache health: Check Cache (Valkey) service health

Usage: impulse-compute cache health [flags]

Flags:
  --service string
        cache service ID or name

```

### cache metrics

```text
impulse-compute cache metrics: Show Cache runtime metrics

Usage: impulse-compute cache metrics [flags]

Flags:
  --service string
        cache service ID or name

```

### cache snapshots

```text
impulse-compute cache snapshots: List, create (--create) or restore (--restore) Cache snapshots

Usage: impulse-compute cache snapshots [flags]

Flags:
  --create
        create a new snapshot
  --restore string
        restore snapshot ID (dedicated plans only)
  --service string
        cache service ID or name

```

## cdc

```text
impulse-compute cdc: Manage project PostgreSQL logical-replication CDC streams (to Realtime or Search)

Usage: impulse-compute cdc SUBCOMMAND [flags] ...

Subcommands:
  create            Create a PostgreSQL logical-replication CDC stream to Realtime or Search
  delete STREAM_ID  Delete a PostgreSQL logical-replication CDC stream
  list              List PostgreSQL logical-replication CDC streams in the active project

Run impulse-compute cdc SUBCOMMAND --help for a subcommand's flags.
```

### cdc create

```text
impulse-compute cdc create: Create a PostgreSQL logical-replication CDC stream to Realtime or Search

Usage: impulse-compute cdc create [flags]

Flags:
  --config string
        optional JSON object of sink-specific configuration
  --publication string
        optional PostgreSQL publication name (defaults to impulse_cdc_<slot>)
  --sink string
        CDC sink kind: realtime or search (required)
  --slot string
        optional PostgreSQL logical replication slot name (defaults to impulse_<sink>_cdc_<slug>)
  --source string
        source dedicated Postgres service ID or name (auto-selected when project has one)
  --tables string
        comma-separated list of table names to stream (required)
  --target string
        target Realtime or Search service ID or name (auto-selected when project has one)

```

### cdc delete

```text
impulse-compute cdc delete: Delete a PostgreSQL logical-replication CDC stream

Usage: impulse-compute cdc delete [flags] STREAM_ID

```

### cdc list

```text
impulse-compute cdc list: List PostgreSQL logical-replication CDC streams in the active project

Usage: impulse-compute cdc list [flags]

```

## deploy

```text
impulse-compute deploy: Pack a directory, upload it, build and deploy it

Usage: impulse-compute deploy [flags] [PATH]

Flags:
  --builder string
        auto (the default), node, deno, dockerfile or binary
  --create
        create the service when it does not exist
  --dedicated
        confirm deploying to a dedicated non-production environment (drops -<slot> service suffix)
  --dockerfile string
        the Dockerfile's path in the source
  --dry-run
        list what would be uploaded, and stop
  --env string
        environment slot to deploy to (default IMPULSE_ENV or production)
  --f string
        shorthand for --file
  --file string
        path to impulse.yaml (auto-discovered if present)
  --git string
        deploy a branch, or a full commit ID, of the service's git source (its remote or GitHub repository): nothing is uploaded
  --message string
        a note kept with the deployment
  --no-manifest
        ignore any impulse.yaml in the directory
  --no-wait
        answer once the deployment is accepted
  --root string
        the source's root within the upload
  --service string
        the service to deploy (or from impulse.yaml when it defines one)
  --slot string
        target built-in deployment slot: production or staging (default production)
  --timeout duration
        how long to wait for it to serve (default 30m0s)

```

## deployments

```text
impulse-compute deployments: List and show deployments; roll back

Usage: impulse-compute deployments SUBCOMMAND [flags] ...

Subcommands:
  get SERVICE DEPLOYMENT         Show a deployment
  list SERVICE                   List a service's deployments
  rollback SERVICE [DEPLOYMENT]  Make an earlier deployment live again (by default, the one before the current)

Run impulse-compute deployments SUBCOMMAND --help for a subcommand's flags.
```

### deployments get

```text
impulse-compute deployments get: Show a deployment

Usage: impulse-compute deployments get [flags] SERVICE DEPLOYMENT

```

### deployments list

```text
impulse-compute deployments list: List a service's deployments

Usage: impulse-compute deployments list [flags] SERVICE

Flags:
  --limit int
        how many, newest first (default 20)

```

### deployments rollback

```text
impulse-compute deployments rollback: Make an earlier deployment live again (by default, the one before the current)

Usage: impulse-compute deployments rollback [flags] SERVICE [DEPLOYMENT]

Flags:
  --no-wait
        answer once the rollback is accepted
  --timeout duration
        how long to wait (default 10m0s)

```

## dev

```text
impulse-compute dev: Run a local dev command with environment variables injected in memory (no .env file)

Usage: impulse-compute dev [flags] [-- COMMAND [ARG...]]

Flags:
  --dedicated
        confirm targeting a dedicated non-production environment (drops -<slot> service suffix)
  --dry-run
        print variable names and bindings without executing the command
  --env string
        environment slot to resolve from impulse.yaml (default IMPULSE_ENV or production)
  --f string
        shorthand for --file
  --file string
        path to impulse.yaml (auto-discovered if present)
  --no-manifest
        ignore any impulse.yaml in the working directory
  --print-keys
        print injected variable names (never secret values) before running
  --scope string
        env var scope (defaults to the resolved service, or environment)
  --service string
        the service whose config and scoped variables to load (auto-selected when impulse.yaml defines one)

```

## dns

```text
impulse-compute dns: Manage Org-scoped Platform DNS zones and records

Usage: impulse-compute dns SUBCOMMAND [flags] ...

Subcommands:
  records ZONE              List DNS records in a zone (by ID or domain name)
  rm ZONE RECORD_ID         Delete a DNS record from a zone
  set ZONE TYPE HOST VALUE  Create or update a DNS record in a zone
  zones                     List Org-scoped Platform DNS zones

Run impulse-compute dns SUBCOMMAND --help for a subcommand's flags.
```

### dns records

```text
impulse-compute dns records: List DNS records in a zone (by ID or domain name)

Usage: impulse-compute dns records [flags] ZONE

Flags:
  --org string
        org ID override

```

### dns rm

```text
impulse-compute dns rm: Delete a DNS record from a zone

Usage: impulse-compute dns rm [flags] ZONE RECORD_ID

Flags:
  --force
        force delete on a locked binding record
  --org string
        org ID override

```

### dns set

```text
impulse-compute dns set: Create or update a DNS record in a zone

Usage: impulse-compute dns set [flags] ZONE TYPE HOST VALUE

Flags:
  --force
        force update on a locked binding record
  --note string
        optional record note (pass --note "" to clear an existing note)
  --org string
        org ID override
  --priority int
        MX/SRV record priority (default -1)
  --ttl int
        record TTL in seconds (default 300)

```

### dns zones

```text
impulse-compute dns zones: List Org-scoped Platform DNS zones

Usage: impulse-compute dns zones [flags]

Flags:
  --org string
        org ID override

```

## domains

```text
impulse-compute domains: Custom domains: add one, see the records to make, check, move and remove

Usage: impulse-compute domains SUBCOMMAND [flags] ...

Subcommands:
  add HOSTNAME   Add a custom domain: prints the two records to make at its DNS
  check DOMAIN   Check a domain's records now (its automatic checks start again)
  get DOMAIN     Show a domain: its state, its records as last seen, its certificate
  list           List the environment's custom domains
  move DOMAIN    Name another service for a domain, or none
  remove DOMAIN  Remove a domain

Run impulse-compute domains SUBCOMMAND --help for a subcommand's flags.
```

### domains add

```text
impulse-compute domains add: Add a custom domain: prints the two records to make at its DNS

Usage: impulse-compute domains add [flags] HOSTNAME

Flags:
  --service string
        the service it serves (none if absent: name one later with domains move)
  --timeout duration
        how long to wait (default 1h0m0s)
  --wait
        wait until it is active, saying what it waits for

```

### domains check

```text
impulse-compute domains check: Check a domain's records now (its automatic checks start again)

Usage: impulse-compute domains check [flags] DOMAIN

Flags:
  --timeout duration
        how long to wait (default 1h0m0s)
  --wait
        then wait until it is active, saying what it waits for

```

### domains get

```text
impulse-compute domains get: Show a domain: its state, its records as last seen, its certificate

Usage: impulse-compute domains get [flags] DOMAIN

```

### domains list

```text
impulse-compute domains list: List the environment's custom domains

Usage: impulse-compute domains list [flags]

Flags:
  --service string
        only the domains a service serves

```

### domains move

```text
impulse-compute domains move: Name another service for a domain, or none

Usage: impulse-compute domains move [flags] DOMAIN

Flags:
  --none
        no service: it serves nothing until one is named
  --service string
        the service it serves from now on

```

### domains remove

```text
impulse-compute domains remove: Remove a domain

Usage: impulse-compute domains remove [flags] DOMAIN

```

## env

```text
impulse-compute env: Environment variables (values from stdin)

Usage: impulse-compute env SUBCOMMAND [flags] ...

Subcommands:
  list        List variables (the environment's, or a service's or job's with --scope)
  set NAME    Set a variable; its value comes from stdin
  unset NAME  Remove a variable

Run impulse-compute env SUBCOMMAND --help for a subcommand's flags.
```

### env list

```text
impulse-compute env list: List variables (the environment's, or a service's or job's with --scope)

Usage: impulse-compute env list [flags]

Flags:
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

### env set

```text
impulse-compute env set: Set a variable; its value comes from stdin

Usage: impulse-compute env set [flags] NAME

Flags:
  --allow-empty
        set an empty value (never a secret's)
  --apply string
        next_deploy (the default) or restart
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

### env unset

```text
impulse-compute env unset: Remove a variable

Usage: impulse-compute env unset [flags] NAME

Flags:
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

## environments

```text
impulse-compute environments: Manage project deployment slots (alias: envs)

Usage: impulse-compute environments SUBCOMMAND [flags] ...

Subcommands:
  create SLOT  Create a new deployment environment slot
  delete SLOT  Delete a non-production environment slot (--yes required)
  get SLOT     Show an environment slot's configuration and status
  list         List the project's deployment environment slots

Run impulse-compute environments SUBCOMMAND --help for a subcommand's flags.
```

### environments create

```text
impulse-compute environments create: Create a new deployment environment slot

Usage: impulse-compute environments create [flags] SLOT

Flags:
  --branch string
        git branch associated with this slot
  --branch-database
        branch the Postgres database for this slot
  --branch-from string
        source environment slot to branch the database from (e.g. production)
  --isolation string
        slot isolation mode: lightweight or dedicated (default lightweight)
  --kind string
        slot kind: staging, dev, preview, or custom (inferred from slug when omitted)
  --pr int
        optional pull request number for preview slots
  --require-approval
        require two-person approval for promotions into this slot
  --ttl-hours int
        optional time-to-live in hours for ephemeral slots

```

### environments delete

```text
impulse-compute environments delete: Delete a non-production environment slot (--yes required)

Usage: impulse-compute environments delete [flags] SLOT

Flags:
  --yes
        confirm deleting this environment slot

```

### environments get

```text
impulse-compute environments get: Show an environment slot's configuration and status

Usage: impulse-compute environments get [flags] SLOT

```

### environments list

```text
impulse-compute environments list: List the project's deployment environment slots

Usage: impulse-compute environments list [flags]

```

## git

```text
impulse-compute git: Add a service's Impulse git remote to this repository (git push impulse main deploys)

Usage: impulse-compute git SUBCOMMAND [flags] ...

Subcommands:
  credential get|store|erase  The credential helper git runs for the remote (not for people)
  remote SERVICE              Add the service's Impulse git remote to this repository

Run impulse-compute git SUBCOMMAND --help for a subcommand's flags.
```

### git credential

```text
impulse-compute git credential: The credential helper git runs for the remote (not for people)

Usage: impulse-compute git credential [flags] get|store|erase

```

### git remote

```text
impulse-compute git remote: Add the service's Impulse git remote to this repository

Usage: impulse-compute git remote [flags] SERVICE

Flags:
  --name string
        the remote's name (default impulse)

```

## github

```text
impulse-compute github: Install the GitHub App (a link), list its installations and repositories, unbind one

Usage: impulse-compute github SUBCOMMAND [flags] ...

Subcommands:
  installations        List the installations bound to this environment
  link                 A single-use link to install the GitHub App and bind it to this environment
  repos                List the repositories this environment's services can be connected to
  unbind INSTALLATION  Unbind an installation from this environment

Run impulse-compute github SUBCOMMAND --help for a subcommand's flags.
```

### github installations

```text
impulse-compute github installations: List the installations bound to this environment

Usage: impulse-compute github installations [flags]

```

### github link

```text
impulse-compute github link: A single-use link to install the GitHub App and bind it to this environment

Usage: impulse-compute github link [flags]

```

### github repos

```text
impulse-compute github repos: List the repositories this environment's services can be connected to

Usage: impulse-compute github repos [flags]

```

### github unbind

```text
impulse-compute github unbind: Unbind an installation from this environment

Usage: impulse-compute github unbind [flags] INSTALLATION

```

## init

```text
impulse-compute init: Scaffold impulse.yaml and starter code (node, edge, sandbox, docker)

Usage: impulse-compute init [flags] [DIR]

Flags:
  --dir string
        target directory to initialize (default .)
  --force
        overwrite existing impulse.yaml and starter files
  --name string
        service name (defaults to directory basename)
  --template string
        starter template: node, edge, sandbox, or docker (default node)

```

## issues

```text
impulse-compute issues: List, resolve, reopen, or ignore grouped 5xx and crash issues for a service

Usage: impulse-compute issues SUBCOMMAND [flags] ...

Subcommands:
  ignore SERVICE ISSUE   Ignore a grouped service issue
  list SERVICE           List auto-grouped 5xx, upstream, and crash issues for a service
  reopen SERVICE ISSUE   Reopen a resolved or ignored service issue
  resolve SERVICE ISSUE  Mark a grouped service issue as resolved

Run impulse-compute issues SUBCOMMAND --help for a subcommand's flags.
```

### issues ignore

```text
impulse-compute issues ignore: Ignore a grouped service issue

Usage: impulse-compute issues ignore [flags] SERVICE ISSUE

```

### issues list

```text
impulse-compute issues list: List auto-grouped 5xx, upstream, and crash issues for a service

Usage: impulse-compute issues list [flags] SERVICE

Flags:
  --limit int
        maximum issues to list (default 50)
  --state string
        active, resolved, ignored, or all (default active)

```

### issues reopen

```text
impulse-compute issues reopen: Reopen a resolved or ignored service issue

Usage: impulse-compute issues reopen [flags] SERVICE ISSUE

```

### issues resolve

```text
impulse-compute issues resolve: Mark a grouped service issue as resolved

Usage: impulse-compute issues resolve [flags] SERVICE ISSUE

```

## jobs

```text
impulse-compute jobs: List jobs; run one

Usage: impulse-compute jobs SUBCOMMAND [flags] ...

Subcommands:
  list     List the environment's jobs
  run JOB  Run a job once, now

Run impulse-compute jobs SUBCOMMAND --help for a subcommand's flags.
```

### jobs list

```text
impulse-compute jobs list: List the environment's jobs

Usage: impulse-compute jobs list [flags]

```

### jobs run

```text
impulse-compute jobs run: Run a job once, now

Usage: impulse-compute jobs run [flags] JOB

Flags:
  --arg value
        an argument for the run (repeatable)
  --follow
        stream the run's logs until it ends, and exit with its code
  --timeout duration
        how long to wait (default 1h0m0s)
  --wait
        wait for the run to end, and exit with its code

```

## login

```text
impulse-compute login: Log in to an environment via browser PKCE (--browser) or API key on stdin

Usage: impulse-compute login [flags]

Flags:
  --browser
        sign in through the browser with ImpulseID (OAuth PKCE loopback)
  --console-url string
        console origin for --browser login (default https://app.impulsecompute.io)
  --env string
        default environment slot to store on the profile (with --platform)
  --no-open
        print the browser login URL without launching a browser window
  --platform
        save a Platform API key (for projects, environments and managed services) instead of a Compute key
  --platform-api string
        the Platform API URL when logging in with --platform (default https://api.impulse.host)

```

## logout

```text
impulse-compute logout: Forget a profile's key

Usage: impulse-compute logout [flags]

```

## logs

```text
impulse-compute logs: A service's or a job run's logs (--follow to stream)

Usage: impulse-compute logs [flags] SERVICE|RUN

Flags:
  --follow
        stream new lines as they come
  --grep string
        lines holding this text
  --limit int
        lines in one page, the oldest kept first (without --follow or --tail) (default 200)
  --since string
        lines at or after this time (RFC 3339)
  --tail int
        the last N lines, at most 5000 (a service's of the last hour unless --since says)

```

## mail

```text
impulse-compute mail: Manage project Mail domains, suppressions, queue and transactional send

Usage: impulse-compute mail SUBCOMMAND [flags] ...

Subcommands:
  action ACTION      Invoke a Mail service action by name
  domain-add DOMAIN  Add a Mail sending domain
  domains            List Mail sending domains
  queue              Show Mail deferred queue summary (or --list for messages)
  send               Send a transactional email via the Mail service facade
  suppressions       List, add (--add) or remove (--remove) Mail suppressions
  usage              Show Mail sending usage

Run impulse-compute mail SUBCOMMAND --help for a subcommand's flags.
```

### mail action

```text
impulse-compute mail action: Invoke a Mail service action by name

Usage: impulse-compute mail action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        mail service ID or name

```

### mail domain-add

```text
impulse-compute mail domain-add: Add a Mail sending domain

Usage: impulse-compute mail domain-add [flags] DOMAIN

Flags:
  --service string
        mail service ID or name

```

### mail domains

```text
impulse-compute mail domains: List Mail sending domains

Usage: impulse-compute mail domains [flags]

Flags:
  --service string
        mail service ID or name

```

### mail queue

```text
impulse-compute mail queue: Show Mail deferred queue summary (or --list for messages)

Usage: impulse-compute mail queue [flags]

Flags:
  --list
        list individual queued messages instead of summary
  --service string
        mail service ID or name

```

### mail send

```text
impulse-compute mail send: Send a transactional email via the Mail service facade

Usage: impulse-compute mail send [flags]

Flags:
  --from string
        sender email address (required)
  --html string
        HTML body
  --reply-to string
        optional Reply-To address
  --service string
        mail service ID or name
  --subject string
        message subject (required)
  --text string
        plain-text body
  --to string
        comma-separated recipient email addresses (required)

```

### mail suppressions

```text
impulse-compute mail suppressions: List, add (--add) or remove (--remove) Mail suppressions

Usage: impulse-compute mail suppressions [flags]

Flags:
  --add string
        add an email address to the suppression list
  --kind string
        suppression kind (manual, bounce, complaint, unsubscribe, import)
  --reason string
        alias for --kind (mapped cleanly to suppression kind)
  --remove string
        remove an email address from the suppression list
  --service string
        mail service ID or name

```

### mail usage

```text
impulse-compute mail usage: Show Mail sending usage

Usage: impulse-compute mail usage [flags]

Flags:
  --service string
        mail service ID or name

```

## mcp

```text
impulse-compute mcp: Serve MCP over stdio for a coding agent (sandboxes, deploys, logs)

Usage: impulse-compute mcp [flags]

Flags:
  --env string
        pin MCP mutations to this environment slot (overrides IMPULSE_ENV)
  --read-only
        offer only the tools that change nothing
  --tools string
        offer only these tools (comma-separated names)

```

## messages

```text
impulse-compute messages: Manage project Messaging topics, subscriptions, deliveries, dead letters and keys (alias: messaging)

Usage: impulse-compute messages SUBCOMMAND [flags] ...

Subcommands:
  action ACTION                                   Invoke a Messaging service action by name
  deliveries                                      List Messaging webhook deliveries
  dlq                                             List dead-lettered Messaging deliveries
  health                                          Check Messaging service health
  keys                                            List, create (--create) or revoke (--revoke) Messaging HTTPS keys
  publish TOPIC_ID                                Publish a JSON (--data) or text (--text) message to a Messaging topic
  redrive SUBSCRIPTION_ID                         Redrive dead-lettered deliveries for a Messaging subscription
  subscription-create TOPIC_ID NAME ENDPOINT_URL  Create a webhook subscription on a Messaging topic
  subscription-delete SUBSCRIPTION_ID             Delete a Messaging subscription
  subscriptions TOPIC_ID                          List webhook subscriptions for a Messaging topic
  topic-create NAME                               Create a Messaging topic
  topic-delete TOPIC_ID                           Delete a Messaging topic
  topics                                          List Messaging topics
  usage                                           Show Messaging service usage and plan limits

Run impulse-compute messages SUBCOMMAND --help for a subcommand's flags.
```

### messages action

```text
impulse-compute messages action: Invoke a Messaging service action by name

Usage: impulse-compute messages action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        messages service ID or name

```

### messages deliveries

```text
impulse-compute messages deliveries: List Messaging webhook deliveries

Usage: impulse-compute messages deliveries [flags]

Flags:
  --cursor string
        pagination cursor from a previous listing
  --limit int
        maximum deliveries to return (1-200)
  --service string
        messaging service ID or name
  --state string
        filter by state (pending, delivering, retry_scheduled, delivered, dead_lettered, cancelled)
  --subscription string
        filter deliveries by subscription ID
  --topic string
        filter deliveries by topic ID

```

### messages dlq

```text
impulse-compute messages dlq: List dead-lettered Messaging deliveries

Usage: impulse-compute messages dlq [flags]

Flags:
  --cursor string
        pagination cursor from a previous listing
  --limit int
        maximum dead letters to return (1-200)
  --service string
        messaging service ID or name
  --subscription string
        filter dead letters by subscription ID
  --topic string
        filter dead letters by topic ID

```

### messages health

```text
impulse-compute messages health: Check Messaging service health

Usage: impulse-compute messages health [flags]

Flags:
  --service string
        messaging service ID or name

```

### messages keys

```text
impulse-compute messages keys: List, create (--create) or revoke (--revoke) Messaging HTTPS keys

Usage: impulse-compute messages keys [flags]

Flags:
  --create string
        create a new HTTPS key with this label
  --idempotency-key string
        optional idempotency key for --create or --revoke
  --include-revoked
        include revoked HTTPS keys when listing
  --permissions string
        comma-separated permissions when using --create (default messaging:publish; e.g. messaging:read,messaging:publish,messaging:manage)
  --revoke string
        revoke an HTTPS key by key ID
  --service string
        messaging service ID or name

```

### messages publish

```text
impulse-compute messages publish: Publish a JSON (--data) or text (--text) message to a Messaging topic

Usage: impulse-compute messages publish [flags] TOPIC_ID

Flags:
  --content-type string
        optional MIME content type (e.g. application/json)
  --data string
        JSON payload to publish
  --idempotency-key string
        optional idempotency key
  --metadata string
        optional JSON object of message metadata key/value pairs
  --service string
        messaging service ID or name
  --text string
        plain text payload to publish (alternative to --data)

```

### messages redrive

```text
impulse-compute messages redrive: Redrive dead-lettered deliveries for a Messaging subscription

Usage: impulse-compute messages redrive [flags] SUBSCRIPTION_ID

Flags:
  --delivery-ids string
        comma-separated dead-letter delivery IDs to redrive
  --idempotency-key string
        optional idempotency key
  --limit int
        maximum dead letters to redrive (1-500)
  --service string
        messaging service ID or name

```

### messages subscription-create

```text
impulse-compute messages subscription-create: Create a webhook subscription on a Messaging topic

Usage: impulse-compute messages subscription-create [flags] TOPIC_ID NAME ENDPOINT_URL

Flags:
  --idempotency-key string
        optional idempotency key
  --max-attempts int
        maximum delivery attempts (1-20)
  --metadata-filter string
        optional JSON object of metadata key/value filter rules
  --service string
        messaging service ID or name
  --timeout int
        webhook delivery timeout in seconds (1-60)

```

### messages subscription-delete

```text
impulse-compute messages subscription-delete: Delete a Messaging subscription

Usage: impulse-compute messages subscription-delete [flags] SUBSCRIPTION_ID

Flags:
  --service string
        messaging service ID or name

```

### messages subscriptions

```text
impulse-compute messages subscriptions: List webhook subscriptions for a Messaging topic

Usage: impulse-compute messages subscriptions [flags] TOPIC_ID

Flags:
  --cursor string
        pagination cursor from a previous listing
  --limit int
        maximum subscriptions to return (1-200)
  --service string
        messaging service ID or name
  --topic string
        topic ID (alternative to positional TOPIC_ID)

```

### messages topic-create

```text
impulse-compute messages topic-create: Create a Messaging topic

Usage: impulse-compute messages topic-create [flags] NAME

Flags:
  --description string
        optional topic description
  --retention-max-age string
        message retention max age as seconds or duration (e.g. 86400 or 24h)
  --retention-max-bytes int
        message retention max size in bytes (>= 1024)
  --service string
        messaging service ID or name

```

### messages topic-delete

```text
impulse-compute messages topic-delete: Delete a Messaging topic

Usage: impulse-compute messages topic-delete [flags] TOPIC_ID

Flags:
  --service string
        messaging service ID or name

```

### messages topics

```text
impulse-compute messages topics: List Messaging topics

Usage: impulse-compute messages topics [flags]

Flags:
  --cursor string
        pagination cursor from a previous listing
  --limit int
        maximum topics to return (1-200)
  --service string
        messaging service ID or name

```

### messages usage

```text
impulse-compute messages usage: Show Messaging service usage and plan limits

Usage: impulse-compute messages usage [flags]

Flags:
  --range string
        usage window: 24h, 7d, or 30d
  --service string
        messaging service ID or name

```

## metrics

```text
impulse-compute metrics: Inspect per-service request volume, error rates, latency percentiles, and cold starts

Usage: impulse-compute metrics [flags] SERVICE

Flags:
  --range string
        time window: 30m, 1h, 6h, 24h, 7d, 30d (default 24h)
  --slot string
        slot filter: all, production, or staging (default all)

```

## objects

```text
impulse-compute objects: Manage project Objects buckets, files, keys and STS rules

Usage: impulse-compute objects SUBCOMMAND [flags] ...

Subcommands:
  action ACTION                       Invoke an Objects service action by name
  bucket-create BUCKET                Create an Objects bucket
  bucket-delete BUCKET                Delete an Objects bucket
  buckets                             List Objects buckets
  health                              Check Objects service health
  keys                                List Objects access keys
  ls BUCKET                           List objects in a bucket (optional --prefix, --limit, --continuation-token)
  presign-download BUCKET OBJECT_KEY  Prepare a presigned download URL for an object
  presign-upload BUCKET OBJECT_KEY    Prepare a presigned upload URL for an object
  sts-rules                           List Objects Web-Identity STS policy rules
  usage                               Show Objects storage usage history

Run impulse-compute objects SUBCOMMAND --help for a subcommand's flags.
```

### objects action

```text
impulse-compute objects action: Invoke an Objects service action by name

Usage: impulse-compute objects action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        objects service ID or name

```

### objects bucket-create

```text
impulse-compute objects bucket-create: Create an Objects bucket

Usage: impulse-compute objects bucket-create [flags] BUCKET

Flags:
  --service string
        objects service ID or name

```

### objects bucket-delete

```text
impulse-compute objects bucket-delete: Delete an Objects bucket

Usage: impulse-compute objects bucket-delete [flags] BUCKET

Flags:
  --service string
        objects service ID or name

```

### objects buckets

```text
impulse-compute objects buckets: List Objects buckets

Usage: impulse-compute objects buckets [flags]

Flags:
  --service string
        objects service ID or name

```

### objects health

```text
impulse-compute objects health: Check Objects service health

Usage: impulse-compute objects health [flags]

Flags:
  --service string
        objects service ID or name

```

### objects keys

```text
impulse-compute objects keys: List Objects access keys

Usage: impulse-compute objects keys [flags]

Flags:
  --service string
        objects service ID or name

```

### objects ls

```text
impulse-compute objects ls: List objects in a bucket (optional --prefix, --limit, --continuation-token)

Usage: impulse-compute objects ls [flags] BUCKET

Flags:
  --continuation-token string
        pagination token from a previous listing
  --limit int
        maximum number of objects to return
  --prefix string
        filter object keys by prefix
  --service string
        objects service ID or name

```

### objects presign-download

```text
impulse-compute objects presign-download: Prepare a presigned download URL for an object

Usage: impulse-compute objects presign-download [flags] BUCKET OBJECT_KEY

Flags:
  --expires-in int
        presigned URL expiry in seconds
  --service string
        objects service ID or name

```

### objects presign-upload

```text
impulse-compute objects presign-upload: Prepare a presigned upload URL for an object

Usage: impulse-compute objects presign-upload [flags] BUCKET OBJECT_KEY

Flags:
  --expires-in int
        presigned URL expiry in seconds
  --service string
        objects service ID or name

```

### objects sts-rules

```text
impulse-compute objects sts-rules: List Objects Web-Identity STS policy rules

Usage: impulse-compute objects sts-rules [flags]

Flags:
  --service string
        objects service ID or name

```

### objects usage

```text
impulse-compute objects usage: Show Objects storage usage history

Usage: impulse-compute objects usage [flags]

Flags:
  --service string
        objects service ID or name

```

## operations

```text
impulse-compute operations: Show or wait for an operation

Usage: impulse-compute operations SUBCOMMAND [flags] ...

Subcommands:
  get OPERATION   Show an operation
  wait OPERATION  Wait for an operation to end

Run impulse-compute operations SUBCOMMAND --help for a subcommand's flags.
```

### operations get

```text
impulse-compute operations get: Show an operation

Usage: impulse-compute operations get [flags] OPERATION

```

### operations wait

```text
impulse-compute operations wait: Wait for an operation to end

Usage: impulse-compute operations wait [flags] OPERATION

Flags:
  --timeout duration
        how long to wait (default 30m0s)

```

## postgres

```text
impulse-compute postgres: Manage project Postgres databases, branches, backups and psql shell (alias: db)

Usage: impulse-compute postgres SUBCOMMAND [flags] ...

Subcommands:
  action ACTION            Invoke a Postgres service action by name
  allowlist                List, add (--add) or remove (--remove) Postgres IP allowlist entries
  backup                   Trigger an on-demand Postgres backup
  backups                  List Postgres backups
  branch-create NAME       Create a Postgres database branch
  branch-delete NAME       Delete a Postgres database branch
  branches                 List Postgres database branches
  extensions               List, enable (--enable) or disable (--disable) Postgres extensions
  health                   Check Postgres service health
  logs                     Fetch recent Postgres log lines
  queries                  Inspect running queries, query stats (--stats), or cancel/terminate a PID
  shell [-- PSQL_ARGS...]  Open an interactive psql shell using DATABASE_URL (CloudShell dbproxy)

Run impulse-compute postgres SUBCOMMAND --help for a subcommand's flags.
```

### postgres action

```text
impulse-compute postgres action: Invoke a Postgres service action by name

Usage: impulse-compute postgres action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        postgres service ID or name

```

### postgres allowlist

```text
impulse-compute postgres allowlist: List, add (--add) or remove (--remove) Postgres IP allowlist entries

Usage: impulse-compute postgres allowlist [flags]

Flags:
  --add string
        add a CIDR or IPv4 address to the allowlist
  --label string
        optional label when using --add
  --remove string
        remove a CIDR or IPv4 address from the allowlist
  --service string
        postgres service ID or name

```

### postgres backup

```text
impulse-compute postgres backup: Trigger an on-demand Postgres backup

Usage: impulse-compute postgres backup [flags]

Flags:
  --label string
        optional backup label
  --service string
        postgres service ID or name

```

### postgres backups

```text
impulse-compute postgres backups: List Postgres backups

Usage: impulse-compute postgres backups [flags]

Flags:
  --service string
        postgres service ID or name

```

### postgres branch-create

```text
impulse-compute postgres branch-create: Create a Postgres database branch

Usage: impulse-compute postgres branch-create [flags] NAME

Flags:
  --from string
        parent database/branch to clone from (parent_db)
  --service string
        postgres service ID or name
  --ttl-hours int
        optional branch TTL in hours

```

### postgres branch-delete

```text
impulse-compute postgres branch-delete: Delete a Postgres database branch

Usage: impulse-compute postgres branch-delete [flags] NAME

Flags:
  --service string
        postgres service ID or name

```

### postgres branches

```text
impulse-compute postgres branches: List Postgres database branches

Usage: impulse-compute postgres branches [flags]

Flags:
  --service string
        postgres service ID or name

```

### postgres extensions

```text
impulse-compute postgres extensions: List, enable (--enable) or disable (--disable) Postgres extensions

Usage: impulse-compute postgres extensions [flags]

Flags:
  --disable string
        disable a Postgres extension by name
  --enable string
        enable a Postgres extension by name
  --service string
        postgres service ID or name

```

### postgres health

```text
impulse-compute postgres health: Check Postgres service health

Usage: impulse-compute postgres health [flags]

Flags:
  --service string
        postgres service ID or name (auto-selected when project has one)

```

### postgres logs

```text
impulse-compute postgres logs: Fetch recent Postgres log lines

Usage: impulse-compute postgres logs [flags]

Flags:
  --lines int
        maximum log lines to return (default 100)
  --service string
        postgres service ID or name

```

### postgres queries

```text
impulse-compute postgres queries: Inspect running queries, query stats (--stats), or cancel/terminate a PID

Usage: impulse-compute postgres queries [flags]

Flags:
  --cancel int
        cancel a running query by backend PID
  --service string
        postgres service ID or name
  --stats
        show query statistics instead of active queries
  --terminate int
        terminate a running query backend PID

```

### postgres shell

```text
impulse-compute postgres shell: Open an interactive psql shell using DATABASE_URL (CloudShell dbproxy)

Usage: impulse-compute postgres shell [flags] [-- PSQL_ARGS...]

Flags:
  --command string
        run a single SQL command non-interactively via psql -c
  --url string
        Postgres connection URL (defaults to DATABASE_URL from CloudShell/dbproxy)

```

## previews

```text
impulse-compute previews: Pull requests' previews of a service: list them, remove one until its next push

Usage: impulse-compute previews SUBCOMMAND [flags] ...

Subcommands:
  list SERVICE                 List a service's previews of its GitHub repository's open pull requests
  remove SERVICE PULL_REQUEST  Remove a pull request's preview until its next push

Run impulse-compute previews SUBCOMMAND --help for a subcommand's flags.
```

### previews list

```text
impulse-compute previews list: List a service's previews of its GitHub repository's open pull requests

Usage: impulse-compute previews list [flags] SERVICE

```

### previews remove

```text
impulse-compute previews remove: Remove a pull request's preview until its next push

Usage: impulse-compute previews remove [flags] SERVICE PULL_REQUEST

Flags:
  --no-wait
        answer once the removal is accepted

```

## projects

```text
impulse-compute projects: List, inspect and select the active Platform project

Usage: impulse-compute projects SUBCOMMAND [flags] ...

Subcommands:
  get [PROJECT]  Show a Platform project and its service count
  list           List Platform projects accessible to the configured key
  use PROJECT    Set the active Platform project in the current profile

Run impulse-compute projects SUBCOMMAND --help for a subcommand's flags.
```

### projects get

```text
impulse-compute projects get: Show a Platform project and its service count

Usage: impulse-compute projects get [flags] [PROJECT]

```

### projects list

```text
impulse-compute projects list: List Platform projects accessible to the configured key

Usage: impulse-compute projects list [flags]

```

### projects use

```text
impulse-compute projects use: Set the active Platform project in the current profile

Usage: impulse-compute projects use [flags] PROJECT

Flags:
  --env string
        default environment slot to store on the profile

```

## promote

```text
impulse-compute promote: Promote a release between environment slots, or approve/reject a promotion

Usage: impulse-compute promote [flags] [FROM TO]

Flags:
  --approve string
        approve a pending promotion by ID
  --deployment string
        specific deployment ID to promote
  --dry-run
        preview the promotion diff without changing the target slot
  --env string
        target environment slot for --approve or --reject (default production)
  --message string
        note attached to the promotion, approval or rejection
  --reject string
        reject a pending promotion by ID
  --service string
        promote only this service name

```

## realtime

```text
impulse-compute realtime: Manage project Realtime namespaces, channels, presence and tokens

Usage: impulse-compute realtime SUBCOMMAND [flags] ...

Subcommands:
  action ACTION          Invoke a Realtime service action by name
  channels               List active Realtime channels
  health                 Check Realtime service health
  mint-token             Mint a short-lived test Realtime client token
  namespace-create NAME  Create a Realtime namespace
  namespaces             List Realtime namespaces
  presence CHANNEL       Show channel presence
  publish CHANNEL        Publish a JSON payload to a Realtime channel
  usage                  Show Realtime service usage

Run impulse-compute realtime SUBCOMMAND --help for a subcommand's flags.
```

### realtime action

```text
impulse-compute realtime action: Invoke a Realtime service action by name

Usage: impulse-compute realtime action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        realtime service ID or name

```

### realtime channels

```text
impulse-compute realtime channels: List active Realtime channels

Usage: impulse-compute realtime channels [flags]

Flags:
  --pattern string
        optional channel filter pattern
  --service string
        realtime service ID or name

```

### realtime health

```text
impulse-compute realtime health: Check Realtime service health

Usage: impulse-compute realtime health [flags]

Flags:
  --service string
        realtime service ID or name

```

### realtime mint-token

```text
impulse-compute realtime mint-token: Mint a short-lived test Realtime client token

Usage: impulse-compute realtime mint-token [flags]

Flags:
  --channel string
        channel name for the test client token
  --service string
        realtime service ID or name
  --subject string
        subject (user ID) for the test client token
  --ttl int
        token TTL in seconds (default 300)

```

### realtime namespace-create

```text
impulse-compute realtime namespace-create: Create a Realtime namespace

Usage: impulse-compute realtime namespace-create [flags] NAME

Flags:
  --history-size int
        number of messages retained in history
  --history-ttl string
        history retention TTL as seconds or duration (e.g. 300 or 5m)
  --presence
        enable presence tracking on the namespace
  --service string
        realtime service ID or name

```

### realtime namespaces

```text
impulse-compute realtime namespaces: List Realtime namespaces

Usage: impulse-compute realtime namespaces [flags]

Flags:
  --service string
        realtime service ID or name

```

### realtime presence

```text
impulse-compute realtime presence: Show channel presence

Usage: impulse-compute realtime presence [flags] CHANNEL

Flags:
  --service string
        realtime service ID or name

```

### realtime publish

```text
impulse-compute realtime publish: Publish a JSON payload to a Realtime channel

Usage: impulse-compute realtime publish [flags] CHANNEL

Flags:
  --data string
        JSON object payload to publish
  --service string
        realtime service ID or name

```

### realtime usage

```text
impulse-compute realtime usage: Show Realtime service usage

Usage: impulse-compute realtime usage [flags]

Flags:
  --service string
        realtime service ID or name

```

## run

```text
impulse-compute run: Run a local command with environment variables injected in memory (no .env file)

Usage: impulse-compute run [flags] -- COMMAND [ARG...]

Flags:
  --dedicated
        confirm targeting a dedicated non-production environment (drops -<slot> service suffix)
  --dry-run
        print variable names and bindings without executing the command
  --env string
        environment slot to resolve from impulse.yaml (default IMPULSE_ENV or production)
  --f string
        shorthand for --file
  --file string
        path to impulse.yaml (auto-discovered if present)
  --no-manifest
        ignore any impulse.yaml in the working directory
  --print-keys
        print injected variable names (never secret values) before running
  --scope string
        env var scope (defaults to the resolved service, or environment)
  --service string
        the service whose config and scoped variables to load (auto-selected when impulse.yaml defines one)

```

## sandbox

```text
impulse-compute sandbox: Create sandboxes, run commands in them, copy files

Usage: impulse-compute sandbox SUBCOMMAND [flags] ...

Subcommands:
  cp SRC DST                          Copy a file between this machine and a sandbox (name one side SANDBOX:/path)
  create                              Create a sandbox
  destroy SANDBOX                     Destroy a sandbox
  exec SANDBOX [--] COMMAND [ARG...]  Run a command in a sandbox, with its output, stdin and exit code
  expose SANDBOX PORT                 Expose a sandbox's port at a preview URL
  get SANDBOX                         Show a sandbox
  list                                List the environment's sandboxes
  ports SANDBOX                       List a sandbox's exposed ports and their preview URLs

Run impulse-compute sandbox SUBCOMMAND --help for a subcommand's flags.
```

### sandbox cp

```text
impulse-compute sandbox cp: Copy a file between this machine and a sandbox (name one side SANDBOX:/path)

Usage: impulse-compute sandbox cp [flags] SRC DST

```

### sandbox create

```text
impulse-compute sandbox create: Create a sandbox

Usage: impulse-compute sandbox create [flags]

Flags:
  --firewall string
        its firewall policy: open, none, allowlist or one of the environment's (it reaches no network without one)
  --label value
        a label, NAME=VALUE (repeatable)
  --name string
        a name
  --template string
        the template (the default one otherwise)
  --ttl string
        how long it lives, such as 30m

```

### sandbox destroy

```text
impulse-compute sandbox destroy: Destroy a sandbox

Usage: impulse-compute sandbox destroy [flags] SANDBOX

```

### sandbox exec

```text
impulse-compute sandbox exec: Run a command in a sandbox, with its output, stdin and exit code

Usage: impulse-compute sandbox exec [flags] SANDBOX [--] COMMAND [ARG...]

Flags:
  --cwd string
        the working directory
  --env value
        an environment variable, NAME=VALUE (repeatable)
  --timeout int
        seconds it may run (300 by default, 86400 at most); then it is killed, exit 124
  --user string
        the user to run as

```

### sandbox expose

```text
impulse-compute sandbox expose: Expose a sandbox's port at a preview URL

Usage: impulse-compute sandbox expose [flags] SANDBOX PORT

Flags:
  --public
        anyone with the URL may reach it (no token)

```

### sandbox get

```text
impulse-compute sandbox get: Show a sandbox

Usage: impulse-compute sandbox get [flags] SANDBOX

```

### sandbox list

```text
impulse-compute sandbox list: List the environment's sandboxes

Usage: impulse-compute sandbox list [flags]

```

### sandbox ports

```text
impulse-compute sandbox ports: List a sandbox's exposed ports and their preview URLs

Usage: impulse-compute sandbox ports [flags] SANDBOX

```

## schedules

```text
impulse-compute schedules: List and manually trigger cron schedules for a function service

Usage: impulse-compute schedules SUBCOMMAND [flags] ...

Subcommands:
  list SERVICE              List cron schedules configured on a function service
  trigger SERVICE SCHEDULE  Trigger a function service cron schedule immediately

Run impulse-compute schedules SUBCOMMAND --help for a subcommand's flags.
```

### schedules list

```text
impulse-compute schedules list: List cron schedules configured on a function service

Usage: impulse-compute schedules list [flags] SERVICE

```

### schedules trigger

```text
impulse-compute schedules trigger: Trigger a function service cron schedule immediately

Usage: impulse-compute schedules trigger [flags] SERVICE SCHEDULE

```

## search

```text
impulse-compute search: Manage project Search indexes, queries, tasks and snapshots

Usage: impulse-compute search SUBCOMMAND [flags] ...

Subcommands:
  action ACTION      Invoke a Search service action by name
  health             Check Search service health
  index-create NAME  Create a Search index
  index-delete NAME  Delete a Search index
  indexes            List Search indexes
  query INDEX QUERY  Query a Search index
  snapshots          List Search snapshots or create one (--create)
  tasks              List Search tasks or inspect one (--id)

Run impulse-compute search SUBCOMMAND --help for a subcommand's flags.
```

### search action

```text
impulse-compute search action: Invoke a Search service action by name

Usage: impulse-compute search action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        search service ID or name

```

### search health

```text
impulse-compute search health: Check Search service health

Usage: impulse-compute search health [flags]

Flags:
  --service string
        search service ID or name

```

### search index-create

```text
impulse-compute search index-create: Create a Search index

Usage: impulse-compute search index-create [flags] NAME

Flags:
  --service string
        search service ID or name

```

### search index-delete

```text
impulse-compute search index-delete: Delete a Search index

Usage: impulse-compute search index-delete [flags] NAME

Flags:
  --service string
        search service ID or name

```

### search indexes

```text
impulse-compute search indexes: List Search indexes

Usage: impulse-compute search indexes [flags]

Flags:
  --service string
        search service ID or name

```

### search query

```text
impulse-compute search query: Query a Search index

Usage: impulse-compute search query [flags] INDEX QUERY

Flags:
  --limit int
        maximum hits to return (default 20)
  --offset int
        hit offset for pagination
  --service string
        search service ID or name

```

### search snapshots

```text
impulse-compute search snapshots: List Search snapshots or create one (--create)

Usage: impulse-compute search snapshots [flags]

Flags:
  --create
        trigger a new search snapshot
  --service string
        search service ID or name

```

### search tasks

```text
impulse-compute search tasks: List Search tasks or inspect one (--id)

Usage: impulse-compute search tasks [flags]

Flags:
  --id string
        inspect a specific search task ID
  --service string
        search service ID or name

```

## secrets

```text
impulse-compute secrets: Secret environment variables (values from stdin, never shown)

Usage: impulse-compute secrets SUBCOMMAND [flags] ...

Subcommands:
  list        List secrets by name (never their values)
  set NAME    Set a secret; its value comes from stdin and is never shown again
  unset NAME  Remove a secret

Run impulse-compute secrets SUBCOMMAND --help for a subcommand's flags.
```

### secrets list

```text
impulse-compute secrets list: List secrets by name (never their values)

Usage: impulse-compute secrets list [flags]

Flags:
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

### secrets set

```text
impulse-compute secrets set: Set a secret; its value comes from stdin and is never shown again

Usage: impulse-compute secrets set [flags] NAME

Flags:
  --allow-empty
        set an empty value (never a secret's)
  --apply string
        next_deploy (the default) or restart
  --cloak value
        keep the value from the workload: only a request to this host gets it (repeatable)
  --cloak-header value
        the header a cloaked value may go in (repeatable)
  --previews string
        on or off: pull requests' previews get it too (as it is when absent; off for a new one)
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

### secrets unset

```text
impulse-compute secrets unset: Remove a secret

Usage: impulse-compute secrets unset [flags] NAME

Flags:
  --scope string
        a service's or a job's name, or @previews: pull requests' previews' own (the environment's otherwise)

```

## services

```text
impulse-compute services: List, show, create and delete services

Usage: impulse-compute services SUBCOMMAND [flags] ...

Subcommands:
  create NAME              Create a service
  delete SERVICE           Delete a service, its deployments and its instances
  get SERVICE              Show a service
  list                     List the environment's services
  source SERVICE           Set a service's source: a GitHub repository (--github) or its Impulse git remote (--push)
  vulnerabilities SERVICE  List the known vulnerabilities in the packages a service runs (by default, those that raise its alert)

Run impulse-compute services SUBCOMMAND --help for a subcommand's flags.
```

### services create

```text
impulse-compute services create: Create a service

Usage: impulse-compute services create [flags] NAME

Flags:
  --kind string
        http, worker or function (default http)

```

### services delete

```text
impulse-compute services delete: Delete a service, its deployments and its instances

Usage: impulse-compute services delete [flags] SERVICE

Flags:
  --no-wait
        answer once the deletion is accepted

```

### services get

```text
impulse-compute services get: Show a service

Usage: impulse-compute services get [flags] SERVICE

```

### services list

```text
impulse-compute services list: List the environment's services

Usage: impulse-compute services list [flags]

```

### services source

```text
impulse-compute services source: Set a service's source: a GitHub repository (--github) or its Impulse git remote (--push)

Usage: impulse-compute services source [flags] SERVICE

Flags:
  --branch string
        the branch whose pushes deploy (GitHub: the repository's default)
  --builder string
        auto, node, deno, dockerfile or binary
  --github string
        connect to this GitHub repository (owner/name)
  --no-auto-deploy
        GitHub: deploy no push on its own
  --preview-bots string
        GitHub: on or off, bots' pull requests previewed too (as it is when absent)
  --previews string
        GitHub: on or off, a preview for each open pull request (as it is when absent)
  --push
        take pushes to the Impulse remote
  --root string
        the directory to build, within the repository

```

### services vulnerabilities

```text
impulse-compute services vulnerabilities: List the known vulnerabilities in the packages a service runs (by default, those that raise its alert)

Usage: impulse-compute services vulnerabilities [flags] SERVICE

Flags:
  --all
        every one, those that raise no alert among them
  --deployment string
        one of the service's deployments (default: the one it runs)

```

## slots

```text
impulse-compute slots: Manage built-in production and staging deployment slots, promote/swap, canary % splits, and ImpulseID protection

Usage: impulse-compute slots SUBCOMMAND [flags] ...

Subcommands:
  canary SERVICE   Start, adjust (1..99%), promote (100%), or abort (0%) a manual canary split
  clear SERVICE    Clear the service's staging slot and retire its staging instances
  list SERVICE     List production and staging slots, active canary split, and ImpulseID protection state
  promote SERVICE  Promote the staging slot's built image to production (all-at-once, canary split, or swap)
  protect SERVICE  Toggle ImpulseID authentication on a service's staging slot and/or PR previews

Run impulse-compute slots SUBCOMMAND --help for a subcommand's flags.
```

### slots canary

```text
impulse-compute slots canary: Start, adjust (1..99%), promote (100%), or abort (0%) a manual canary split

Usage: impulse-compute slots canary [flags] SERVICE

Flags:
  --deployment string
        deployment ID to split traffic to (defaults to active canary or staging)
  --no-wait
        return once accepted
  --weight int
        traffic split percentage 0..100 (0 aborts, 1..99 splits, 100 promotes) (default -1)

```

### slots clear

```text
impulse-compute slots clear: Clear the service's staging slot and retire its staging instances

Usage: impulse-compute slots clear [flags] SERVICE

Flags:
  --no-wait
        return once accepted

```

### slots list

```text
impulse-compute slots list: List production and staging slots, active canary split, and ImpulseID protection state

Usage: impulse-compute slots list [flags] SERVICE

```

### slots promote

```text
impulse-compute slots promote: Promote the staging slot's built image to production (all-at-once, canary split, or swap)

Usage: impulse-compute slots promote [flags] SERVICE

Flags:
  --canary-weight int
        manual canary traffic split percentage (1..99)
  --message string
        note recorded on the promoted deployment
  --no-wait
        return once accepted
  --strategy string
        all_at_once or canary
  --swap
        swap previous production build into staging for instant rollback

```

### slots protect

```text
impulse-compute slots protect: Toggle ImpulseID authentication on a service's staging slot and/or PR previews

Usage: impulse-compute slots protect [flags] SERVICE

Flags:
  --previews string
        true or false to protect PR preview URLs with ImpulseID
  --staging string
        true or false to protect staging URL with ImpulseID

```

## status

```text
impulse-compute status: Unified overview of the active project, environments and services

Usage: impulse-compute status [flags]

Flags:
  --env string
        environment slot to display

```

## traces

```text
impulse-compute traces: The environment's traces of the last seven days; one trace's spans as a waterfall

Usage: impulse-compute traces SUBCOMMAND [flags] ...

Subcommands:
  get TRACE_ID     Show a trace's spans as a waterfall (--json for the spans, --otlp for OTLP JSON)
  list [WORKLOAD]  List the environment's traces, newest first (the default: impulse-compute traces [WORKLOAD]); WORKLOAD is a service's name or ID, or a job run's ID

Run impulse-compute traces SUBCOMMAND --help for a subcommand's flags.
```

### traces get

```text
impulse-compute traces get: Show a trace's spans as a waterfall (--json for the spans, --otlp for OTLP JSON)

Usage: impulse-compute traces get [flags] TRACE_ID

Flags:
  --otlp
        the spans as OTLP JSON, for tools that read it (Jaeger, Perfetto)

```

### traces list

```text
impulse-compute traces list: List the environment's traces, newest first (the default: impulse-compute traces [WORKLOAD]); WORKLOAD is a service's name or ID, or a job run's ID

Usage: impulse-compute traces list [flags] [WORKLOAD]

Flags:
  --errors
        only traces with an error
  --limit int
        how many, newest first (1 to 200) (default 50)
  --since string
        traces first seen at or after this time (RFC 3339)
  --slower duration
        only traces lasting at least this long (for example 250ms) (default 0s)

```

## tracing

```text
impulse-compute tracing: Whether traces are kept, at what sample ratio, and where they are exported; today's use

Usage: impulse-compute tracing [flags]

Flags:
  --export string
        send every span kept to this collector's OTLP/HTTP endpoint (https)
  --header value
        a header the export sends, NAME=SECRET: the value of an environment secret cloaked to the collector (repeatable)
  --no-export
        send spans to no collector
  --off
        keep none (running workloads' spans stop at once)
  --on
        keep the workloads' traces (from each one's next start)
  --previews string
        on or off: trace pull requests' previews too (off until turned on)
  --sample float
        the share of traces kept, 0 to 1 (from each workload's next start) (default -1)

```

## vault

```text
impulse-compute vault: Manage project Secrets namespaces, values and cross-service exports

Usage: impulse-compute vault SUBCOMMAND [flags] ...

Subcommands:
  action ACTION  Invoke a Secrets service action by name
  exports        List secret export sinks, list exports (--list), or create an export (--create)
  get PATH KEY   Reveal a secret value (requires secret:reveal scope)
  health         Check Secrets service health
  ls             List secret metadata paths (never prints values)
  namespaces     List Secrets namespaces
  rm PATH KEY    Delete a secret at PATH KEY
  set PATH KEY   Store a secret value from stdin

Run impulse-compute vault SUBCOMMAND --help for a subcommand's flags.
```

### vault action

```text
impulse-compute vault action: Invoke a Secrets service action by name

Usage: impulse-compute vault action [flags] ACTION

Flags:
  --data string
        JSON object payload for the action
  --service string
        vault service ID or name

```

### vault exports

```text
impulse-compute vault exports: List secret export sinks, list exports (--list), or create an export (--create)

Usage: impulse-compute vault exports [flags]

Flags:
  --create
        create a value-free secret export from a project service to a Secrets sink
  --field string
        destination field name for --create
  --list
        list existing cross-product secret exports instead of sinks
  --mode string
        export mode: create or update (default create)
  --namespace string
        destination namespace for --create
  --path string
        destination secret path for --create
  --source-kind string
        source credential kind (e.g. database_url) for --create
  --source-resource string
        optional source resource ID for --create
  --source-service string
        source service ID for --create
  --target-service string
        target secrets service ID (defaults to sole project secrets service)

```

### vault get

```text
impulse-compute vault get: Reveal a secret value (requires secret:reveal scope)

Usage: impulse-compute vault get [flags] PATH KEY

Flags:
  --key string
        secret key name (alternative to positional KEY)
  --namespace string
        secrets namespace
  --service string
        secrets service ID or name

```

### vault health

```text
impulse-compute vault health: Check Secrets service health

Usage: impulse-compute vault health [flags]

Flags:
  --service string
        secrets service ID or name

```

### vault ls

```text
impulse-compute vault ls: List secret metadata paths (never prints values)

Usage: impulse-compute vault ls [flags]

Flags:
  --namespace string
        secrets namespace
  --path string
        secret path filter
  --service string
        secrets service ID or name

```

### vault namespaces

```text
impulse-compute vault namespaces: List Secrets namespaces

Usage: impulse-compute vault namespaces [flags]

Flags:
  --service string
        secrets service ID or name

```

### vault rm

```text
impulse-compute vault rm: Delete a secret at PATH KEY

Usage: impulse-compute vault rm [flags] PATH KEY

Flags:
  --key string
        secret key name (alternative to positional KEY)
  --namespace string
        secrets namespace
  --service string
        secrets service ID or name

```

### vault set

```text
impulse-compute vault set: Store a secret value from stdin

Usage: impulse-compute vault set [flags] PATH KEY

Flags:
  --comment string
        optional comment describing the secret
  --key string
        secret key name (alternative to positional KEY)
  --namespace string
        secrets namespace
  --service string
        secrets service ID or name

```

## version

```text
impulse-compute version: The CLI's version

Usage: impulse-compute version [flags]

```

## whoami

```text
impulse-compute whoami: The environment and what the key may do

Usage: impulse-compute whoami [flags]

Flags:
  --env string
        environment slot override

```
