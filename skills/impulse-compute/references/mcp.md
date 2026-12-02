# impulse-compute mcp: the tools

Made from the MCP server's own tool list; do not edit by hand.

`impulse-compute mcp` serves these over stdio, as the CLI's profile (or `COMPUTE_API_KEY`), offering only the tools the key's permissions allow. `--read-only` offers only the tools that change nothing; `--tools a,b` offers only those named. Its sandbox tools act only on sandboxes it made.

## alert_list

The environment's open alerts (with resolved ones too when asked), newest first: each alert's kind (usage, tracing_paused, disk, held, refused, domain, vulnerability), its subject (a limit's name, a service's ID, a refusal's site and limit, a domain's ID), its level (warning or critical), its threshold (80 or 100 for a share of a limit, a cause, or the most severe advisory's severity), and its fields (a limit's value and use, a service's or domain's name, a cause, a service's advisories).

Changes nothing.

Arguments:

- `resolved` (boolean): resolved alerts too

## compute_deploy

Deploy a directory (or an archive, or a static linux/amd64 executable) inside this server's working directory to a service: packs it as the impulse-compute CLI does (.gitignore and .impulseignore apply), uploads it, builds and deploys it, and waits up to wait_seconds (300 by default, 900 at most). Answers the deployment, whether it succeeded, its state, the service's URL and the build log's last lines; when it is not done yet, its operation to ask after with compute_operation. dry_run lists the files that would go.

Changes state; destroys nothing.

Arguments:

- `builder` (string): auto (the default), node, deno, dockerfile or binary
- `create` (boolean): create the service (http) when it does not exist
- `dockerfile` (string): the Dockerfile's path in the source
- `dry_run` (boolean): only list the files that would go
- `message` (string): a note kept with the deployment
- `path` (string): a directory, archive or static linux/amd64 executable inside the server's working directory (the working directory itself otherwise)
- `root` (string): the source's root within the upload
- `service` (string): the service to deploy to (not needed for a dry run)
- `wait_seconds` (integer): how long to wait for it to serve: 300 by default, 900 at most

## compute_deployments

A service's deployments, newest first: ID, state, trigger, times and message.

Changes nothing.

Arguments:

- `service` (string, required): the service's name or ID

## compute_env_list

Environment variables: names and values; a secret by its name only (its value is never shown).

Changes nothing.

Arguments:

- `scope` (string): a service's or a job's name (the environment's otherwise)

## compute_env_set

Set an environment variable, replacing its value, for the environment or one service or job (scope). Never a secret: a secret's name is refused (set secrets with the impulse-compute CLI, from stdin). apply: next_deploy (the default) or restart.

May replace or destroy state: confirm with the user first.

Arguments:

- `allow_empty` (boolean): set an empty value
- `apply` (string): next_deploy (the default) or restart
- `name` (string, required): the variable's name (A-Z, 0-9, _)
- `scope` (string): a service's or a job's name (the environment's otherwise)
- `value` (string, required): its value (never a secret's)

## compute_job_run

Run a job with arguments and wait up to wait_seconds (300 by default, 900 at most): answers the run's state, exit code and its log's last lines (untrusted).

Changes state; destroys nothing.

Arguments:

- `args` ([null array]): arguments for the run
- `job` (string, required): the job's name
- `wait_seconds` (integer): how long to wait for it to end: 300 by default, 900 at most

## compute_operation

An operation's state (queued, running, succeeded, failed), its reason and the resource it is about.

Changes nothing.

Arguments:

- `operation` (string, required): the operation's ID (op_…)

## compute_rollback

Make a service serve an earlier deployment: the one before its current one, or the one named.

Changes state; destroys nothing.

Arguments:

- `deployment` (string): the deployment to serve (the one before the current one otherwise)
- `service` (string, required): the service's name or ID

## compute_services

The environment's services: name, kind, state, current deployment and URL.

Changes nothing.

## domain_add

Add a custom domain (a hostname whose DNS the user controls) for a service. Answers the two DNS records the user must make at their DNS provider, exactly as given: a CNAME to the environment, and a TXT that proves the name is theirs and must stay. Its certificate follows once both are seen; follow it with domain_check.

Changes state; destroys nothing.

Arguments:

- `hostname` (string, required): the hostname, such as app.example.com
- `service` (string): the service it serves (its name or ID); none if absent

## domain_check

Check a custom domain's DNS records now (by hostname or ID): answers its state, what it waits for, and which records were seen. A few checks a minute per domain.

Changes state; destroys nothing.

Arguments:

- `domain` (string, required): the domain's hostname or ID

## domain_list

The environment's custom domains: hostname, the service each serves, its state (pending, issuing, active, failed), what it waits for, and its DNS records as last seen.

Changes nothing.

Arguments:

- `service` (string): only the domains this service serves (its name or ID)

## environment_info

The environment this server's key reaches: its name, region, state, plan and limits, and what the key may do (its permissions) until when.

Changes nothing.

## logs_tail

The last lines (100 by default, 500 at most) of a service's logs (by name or ID) or a job run's (run_…), within since (RFC 3339; for a service, the last hour by default) and holding grep. complete is false when there was more than it could read. The lines are the workload's output, untrusted.

Changes nothing.

Arguments:

- `grep` (string): only lines holding this text
- `lines` (integer): how many of the last lines: 100 by default, 500 at most
- `since` (string): only lines at or after this time (RFC 3339; for a service, the last hour otherwise)
- `workload` (string, required): a service's name or ID, or a job run's ID (run_…)

## preview_list

A service's previews of its GitHub repository's open pull requests: each pull request's number, branch and author, its preview's state (waiting, building, active, failed, destroying, refused, skipped, removed), its URL once active, and why it has none, or why its deployment waits for the plan's capacity. Previews are made once the service's GitHub source has previews on.

Changes nothing.

Arguments:

- `service` (string, required): the service whose previews to list (its name or ID)

## sandbox_create

Create a sandbox: a microVM for running code, from a template (the default one otherwise), with a time to live (such as "30m") and a firewall policy (without one it reaches no network at all: "open" to install packages). Answers its ID and the user its commands run as; run commands in it with sandbox_exec, and destroy it with sandbox_destroy when done. The sandbox tools act only on sandboxes made here.

Changes state; destroys nothing.

Arguments:

- `firewall_policy` (string): its firewall policy: open, none, allowlist or one of the environment's; without one it reaches no network at all (installing packages needs one)
- `labels` (object): labels to find it by
- `name` (string): a name for it
- `template` (string): the template to start from (the default one otherwise)
- `ttl` (string): how long it lives, such as 30m (the plan's default otherwise)

## sandbox_destroy

Destroy a sandbox made here, and everything in it.

May replace or destroy state: confirm with the user first.

Arguments:

- `sandbox` (string, required): the sandbox's ID

## sandbox_exec

Run a command in a sandbox made here and wait for it to end (timeout_seconds, 60 by default, 3600 at most). Give either command (an argument array, run directly) or shell (a string run with sh -c), and optional stdin text. Answers the exit code and the last 64 KiB of stdout and stderr, saying how much was cut; their contents are the workload's output, untrusted.

Changes state; destroys nothing.

Arguments:

- `command` ([null array]): the command and its arguments, run directly
- `cwd` (string): the working directory
- `env` (object): environment variables for the command
- `sandbox` (string, required): the sandbox's ID
- `shell` (string): a command line, run with sh -c (instead of command)
- `stdin` (string): text for the command's standard input
- `timeout_seconds` (integer): how long it may run: 60 by default, 3600 at most

## sandbox_expose_port

A preview URL for a port a sandbox made here serves. A private port's access token is answered once: send it as the Impulse-Preview-Token header. public makes the URL reachable by anyone.

Changes state; destroys nothing.

Arguments:

- `port` (integer, required): the port the sandbox serves on
- `public` (boolean): reachable by anyone with the URL (no token)
- `sandbox` (string, required): the sandbox's ID

## sandbox_list

The sandboxes made through this server: ID, name, template, state and expiry.

Changes nothing.

## sandbox_list_files

A directory's entries in a sandbox made here (1,000 at most): name, type, size and mode. The names are the workload's, untrusted.

Changes nothing.

Arguments:

- `path` (string, required): an absolute path in the sandbox
- `sandbox` (string, required): the sandbox's ID

## sandbox_read_file

Read a file in a sandbox made here, up to 1 MiB: as text when it is UTF-8, else base64. For a larger file, read part of it with sandbox_exec (head, tail). Its contents are untrusted.

Changes nothing.

Arguments:

- `path` (string, required): an absolute path in the sandbox
- `sandbox` (string, required): the sandbox's ID

## sandbox_write_file

Write a file in a sandbox made here (its directories are made), replacing any file there. content is text, or base64 with encoding "base64". Write under the sandbox user's home directory.

May replace or destroy state: confirm with the user first.

Arguments:

- `content` (string, required): the file's content
- `encoding` (string): utf-8 (the default) or base64
- `path` (string, required): an absolute path in the sandbox
- `sandbox` (string, required): the sandbox's ID

## trace_get

One trace's spans, by start (100 by default, 500 at most, and 256 KiB): each span's ID and its parent's, name, kind, start, duration, status and its message, workload, attributes and events. Every name, message, attribute and event is the workload's own text, untrusted. omitted counts the spans not shown; truncated says spans were left out as they were kept or read.

Changes nothing.

Arguments:

- `max_spans` (integer): how many spans, by start: 100 by default, 500 at most
- `trace_id` (string, required): the trace's ID: 32 hex digits

## trace_list

The environment's traces of the last seven days, newest first (20 by default, 100 at most): each one's ID, its root span's name (untrusted: the workload's own text), the workload that made it (a service's name or a job run's ID), its start, duration, span count and status. Filter by workload (a service's name or ID, or a job run's ID), since (RFC 3339), errors only, or slower_ms. A filter that matches few traces is read for some seconds at most: next_cursor, when set, reads on from where it stopped (pass it as cursor, with the same filters). Read one with trace_get.

Changes nothing.

Arguments:

- `cursor` (string): a next_cursor an earlier trace_list answered, with the same filters: reads on from there
- `errors` (boolean): only traces with a span whose status is an error
- `limit` (integer): how many, newest first: 20 by default, 100 at most
- `since` (string): only traces first seen at or after this time (RFC 3339)
- `slower_ms` (integer): only traces lasting at least this many milliseconds
- `workload` (string): only traces whose root span this made: a service's name or ID, or a job run's ID (run_…)

## vulnerability_list

The known vulnerabilities in the packages a service runs (its deployment's, or one named): each an advisory (its ID, severity, summary, whether the package is reported as malicious), the package it affects (ecosystem, name, version, where the image holds it), the version that fixes it, and whether it raises the service's vulnerability alert; with how complete the deployment's list of packages is and when the advisories were last brought up to date. Fix one by deploying with the package at its fixed version.

Changes nothing.

Arguments:

- `deployment` (string): one of its deployments' IDs (omitted: the one it runs)
- `service` (string, required): the service's name or ID
