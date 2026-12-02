# Pull request previews

A service connected to a GitHub repository can give each open pull request a preview: the pull request's code,
built and running at a URL of its own, made again at each push and removed when the pull request closes. Reviewers
open the link from the pull request's checks and see the change working before it merges.

## Turning them on

Previews are a GitHub source's. With the service connected (see the GitHub section of the deploying guide), turn them
on:

```sh
impulse-compute services source web --previews on
```

From then on, each open pull request into the service's branch that qualifies (below) gets a preview soon after it
opens, made again after each push. `impulse-compute services source web` shows whether previews are on;
`--previews off` turns them off and removes the previews there are.

## Which pull requests get one

A pull request gets a preview when:

- it is into the service's branch (the one whose pushes deploy);
- its branch is in the repository itself. A fork's pull request never gets one: its code would run with your
  service's settings;
- its author can write to the repository. Bots' pull requests (Dependabot, Renovate) get one only when you turn that
  on too: `impulse-compute services source web --preview-bots on`. Turning it on previews bots' open pull requests at
  once, with no push needed;
- it changes something under the service's root (a pull request that changes only other parts of the repository gets
  none, and no check);
- your plan has room for another preview (below).

Draft pull requests get one like any other. Other than a fork's, or one that changes nothing under the root, a pull
request that gets none is told why in its check, once.

## What a preview runs

A preview runs the pull request's head commit, built the way its service is built, with its service's configuration
except that:

- it runs one instance at most, and sleeps when idle, waking on its next request;
- its size is capped at one vCPU and 1 GiB of memory, or half the plan's awake capacity when that is less;
- it rolls out at once, with no canary and no rollback window;
- it has no custom domains and no schedules.

Its variables are its service's, with these differences:

- **Plain variables** reach it as they reach its service.
- **Secrets** reach it only when marked for previews. Mark one with
  `printf %s "$VALUE" | impulse-compute secrets set STRIPE_TEST_KEY --previews on`; without the mark, a preview does not
  get the secret at all. Mark only what a pull request's code may hold.
- **Previews' own values** go in the `@previews` scope and win over their service's and the environment's of the same
  name: `printf %s "$URL" | impulse-compute env set DATABASE_URL --scope @previews` points every preview at a staging
  database.
- **Bindings** reach it only when the service's opt-in is marked for previews (`"previews": true` on the binding in the
  service's configuration).
- `IMPULSE_PREVIEW=1` and `IMPULSE_PULL_REQUEST` (the pull request's number) are always set, so your code can tell.

A change to its service that takes something away (a secret rotated, unset or unmarked; a binding removed or
unmarked; its size lowered) reaches every preview at once: each restarts from its image with what is left.

## Its URL

A preview has its own hostname, its service's name, `-pr-`, the pull request's number and a random part, such as
`web-pr-42-k3v9q2xa--acme-x7k2.dfw.app.impulse.run`. The random part keeps one pull request's preview from being
found by guessing another's number. Anyone with the URL can reach it, as anyone can reach the service itself; search
engines are told not to index it.

## On GitHub

Each service's previews post a check on the pull request's head commit, `impulse-compute/ENVIRONMENT/SERVICE/preview`:
pending while it builds or waits for room to start (see Limits), green with the preview's URL once it is live, red
with the reason when its build or start fails. A pull request that gets no preview gets one green check saying why,
with no link; a preview removed while its pull request is open says so. The check is not meant to be a required one: a
pull request that changes nothing under the service's root gets none.

## Seeing and removing previews

```sh
impulse-compute previews list web          # each pull request: its state, its URL or why it has none
impulse-compute previews remove web 42     # remove pull request 42's preview until its next push
```

A preview's own service, such as `web-pr-42`, can be read like any service (`impulse-compute services get web-pr-42`),
but not changed: changes go to its service, and reach the preview.

A preview is removed when its pull request closes or merges, after seven days without a push (the next push makes it
again), when its service is deleted or connected elsewhere, or when previews are turned off.

## Limits

- **Open previews:** your plan sets how many previews are open at once; they don't count toward its services. Past
  it, pull requests wait their turn and are made as previews close, in the order they came. A plan lowered below the
  previews open removes the newest first; they wait their turn again.
- **Capacity:** a preview yields to production. When your plan's awake capacity is full, a production instance that
  needs to start puts the least recently used awake preview to sleep first, and previews together never take more than
  half of it. A preview with no room to start waits instead of failing: its check says "Waiting for the plan's
  capacity", and it starts once production or other previews free some (a capacity pack adds room). One larger by
  itself than that half, as after the plan is lowered, fails instead, saying so.
- **Builds:** one preview builds at a time, behind any production build waiting, and previews' builds take at most a
  quarter of the plan's build minutes. A preview's builds never share a cache with production's, and a bot's pull
  requests' never share one with people's.
- **Tracing:** previews are not traced unless you turn it on: `impulse-compute tracing --previews on`.
