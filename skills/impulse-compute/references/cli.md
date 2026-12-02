# impulse-compute: the commands

Made from the CLI's own help, which `impulse-compute COMMAND [SUBCOMMAND] --help` prints too; do not edit by hand.

Every command also takes the global flags:

- `--profile NAME`: the login profile to use (else `COMPUTE_PROFILE`, else the default one)
- `--api URL`: the Compute API's URL (a profile remembers its own)
- `--json`: answer in JSON (one object per result or event), for scripts and agents
- `--debug`: show each API call (method, path, status, request ID)

A key comes from `COMPUTE_API_KEY` (with `COMPUTE_API_URL`), else from the profile `impulse-compute login` saved.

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

## deploy

```text
impulse-compute deploy: Pack a directory, upload it, build and deploy it

Usage: impulse-compute deploy [flags] [PATH]

Flags:
  --builder string
        auto (the default), node, deno, dockerfile or binary
  --create
        create the service (http) when it does not exist
  --dockerfile string
        the Dockerfile's path in the source
  --dry-run
        list what would be uploaded, and stop
  --git string
        deploy a branch, or a full commit ID, of the service's git source (its remote or GitHub repository): nothing is uploaded
  --message string
        a note kept with the deployment
  --no-wait
        answer once the deployment is accepted
  --root string
        the source's root within the upload
  --service string
        the service to deploy (required)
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
impulse-compute login: Log in to an environment with its key (read from stdin)

Usage: impulse-compute login [flags]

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

## mcp

```text
impulse-compute mcp: Serve MCP over stdio for a coding agent (sandboxes, deploys, logs)

Usage: impulse-compute mcp [flags]

Flags:
  --read-only
        offer only the tools that change nothing
  --tools string
        offer only these tools (comma-separated names)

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

## version

```text
impulse-compute version: The CLI's version

Usage: impulse-compute version [flags]

```

## whoami

```text
impulse-compute whoami: The environment and what the key may do

Usage: impulse-compute whoami [flags]

```
