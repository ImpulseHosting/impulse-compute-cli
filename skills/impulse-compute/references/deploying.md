# Deploying services

## Services

A service runs its latest successful deployment. Its kind is set when it is made:

- `http` (the default): serves HTTP on `$PORT` (8080 unless its configuration says otherwise), at the URL the deploy
  prints. On a plan with always-on, one instance runs at least. On one without, a new `http` service sleeps after 5
  minutes idle and wakes on its next request. To have any service sleep, set its `scaling.min_instances` to 0 and its
  `idle_suspend` (such as `"5m"`) through the API (`PATCH /services/{service}`).
- `worker`: runs continuously and serves no HTTP.
- `function`: serves a Supabase-shaped functions tree ([Jobs and functions](jobs-and-functions.md)).

```sh
impulse-compute services create api --kind worker
impulse-compute services list
impulse-compute services get web
impulse-compute services delete web        # its deployments and instances too
```

## A deploy from a directory

```sh
impulse-compute deploy --service web --create ./app
```

It packs the directory, uploads it, builds it in a microVM of its own, rolls it out, and waits for it to serve
(`--timeout`, 30 minutes by default; `--no-wait` answers once it is accepted). It prints the build's output as it runs
and the service's URL at the end. `PATH` may also be an archive (`.tar.gz`, `.tar`, `.zip`) or a static executable.

**What goes:** in a git work tree, the files git tracks or would (`.gitignore` applies); anywhere else, every file but
`.git` and `node_modules`, so a `.env` or a key file goes too unless `.impulseignore` (at the root) names it.
`.impulseignore` leaves out more in both. `--dry-run` lists what would go, and stops.

**The builder** (`--builder`, `auto` by default):

| Builder | Chosen by `auto` when | Runs |
|---|---|---|
| `dockerfile` | the source has a `Dockerfile` (`--dockerfile` names another) | the image it builds |
| `node` | the source has a `package.json` | its `start` script, else its `main`, `server.js`, `index.js`, `app.js` or `main.js` |
| `deno` | the source has a `deno.json`, `deno.jsonc` or a Deno entrypoint | its `start` task, else its entrypoint |
| `binary` | the upload is an executable | the executable (static, linux/amd64) |

`--root DIR` builds a directory within the upload. `--message` keeps a note with the deployment.

**When it fails,** nothing live changes: the deployment before it keeps serving. Exit 7 means the build or the rollout
failed, and the output above says why. A rollout that answers no health check in time, or crashes, fails too.

## Cookies at your service's URL

A service's URL is a name under a domain that other customers' apps share. Until browsers treat each of those names as
a site of its own, a page on another app can set a cookie for the shared domain, and your app would receive it. So:

- **Name your cookies with the `__Host-` prefix:** `Set-Cookie: __Host-session=...; Secure; Path=/`, with no `Domain`.
  A browser takes such a cookie only from your own hostname, so no other app can set or replace it.
- **Compute keeps your cookies to your hostname:** at your service's URL it drops the `Domain` attribute from every
  cookie your service sets, and drops a `Clear-Site-Data` header (which would clear other apps' cookies too). Two of
  your services therefore cannot share a cookie there, and your service cannot delete a cookie set for the shared
  domain.
- **For production, use a domain of your own** ([Custom domains](custom-domains.md)): there, your service's answers
  are passed on as it sends them.

## Deployments and operations

```sh
impulse-compute deployments list web              # newest first (20, --limit): ID, state, trigger, made, message
impulse-compute deployments get web DEPLOYMENT
impulse-compute deployments rollback web          # what served before the current one, live again
impulse-compute deployments rollback web dpl_...  # a given one
impulse-compute operations wait op_...            # a change's operation, until it ends
```

A deployment goes `building` → `queued` → `starting` → `healthy` → `active` (a canary first, where the service rolls
out by canary). It ends `failed`, `rolled_back` (it went live and was taken back), or `superseded`: it served and
another replaced it, or a later deployment went live before it did (a deploy waiting on it exits 9: nothing to fix).
A rollback with no deployment named makes live again the one that served before the current one, among those made
before it: a second rollback goes further back, never forward to the one rolled back from. Name the deployment to be
sure. A change that takes a while answers with an operation; when a wait times out (exit 8), the work goes on and
`operations wait` follows it.

## Platform updates

Impulse keeps the software under your services patched with nothing for you to do: the guest kernel your code runs
on, and the software that runs its virtual machine. An update is a deployment whose trigger is `platform`, made from
your service's active deployment as it was made (its image, variables, settings and commit), only the software under
it newer. It rolls out as your own deploys do, health-checked, and takes your traffic only once it serves; if it
fails, your service goes back to what it ran before. Its message says what was updated, and you may roll back from
it as from any deployment. A sleeping service's first request after a security update that cannot wait starts it
fresh rather than waking it, which takes a little longer once.

## Logs

```sh
impulse-compute logs web --tail 50            # its last 50 lines (of the last hour, unless --since says)
impulse-compute logs web --follow             # all it keeps, then new lines as they come
impulse-compute logs web --since 2026-01-02T15:04:05Z --grep error
impulse-compute logs run_...                  # a job run's output
```

Without `--tail` or `--follow`, `logs` prints the oldest lines it keeps (200, `--limit`), not the latest.

## The Impulse git remote

```sh
impulse-compute git remote web     # adds a remote named impulse to this repository
git push impulse main              # builds and deploys; the build's output shows in the push
```

A push whose deploy fails is refused, and the deployment before it keeps serving. Force pushes are taken. The full
guide is [Git push](git-push.md).

## GitHub

```sh
impulse-compute github link            # a single-use link that installs the Impulse GitHub App
impulse-compute github repos           # the repositories this environment's services can be connected to
impulse-compute services source web --github OWNER/REPO --branch main --root apps/web
```

Then each push to the branch deploys the branch's head, and GitHub shows a status on the commit: green with the URL
once it is live, red with the reason when it fails (and pending while a long build runs). A push that changes nothing
under `--root` deploys nothing and posts no status. `--no-auto-deploy` connects the repository without deploying on
push. `impulse-compute services source web`, with no flags, shows the repository, branch, root and auto-deploy.

**Pull request previews:** `impulse-compute services source web --previews on` gives each open pull request into the
branch its own preview at its own URL (a fork's never; a bot's with `--preview-bots on`), made again at each push and
removed when it closes. `impulse-compute previews list web` lists them. The full guide is [Pull request previews](previews.md).

**A branch or a commit without a push:**

```sh
impulse-compute deploy --service web --git main         # the branch's head, as it is now
impulse-compute deploy --service web --git 1a2b3c...    # a full commit ID
```

This works for a service connected to GitHub and for one taking pushes to the Impulse remote; nothing is uploaded.
On GitHub, a commit must be on the service's branch or the repository's default branch. On the Impulse remote, the
branch must be the one it deploys, and a commit must be in that branch's history.
