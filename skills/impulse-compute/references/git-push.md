# Deploying with git push

Every service has a git remote of its own. Push a branch to it, and Compute builds the commit you pushed, rolls it out,
and answers your `git push` once the new deployment is live. Your build's output appears in the push as `remote:`
lines. If the build fails or the new deployment fails its health checks, the push is rejected with the reason, and the
deployment that was serving keeps serving.

The remote works with any git host, or none: it takes pushes only. You cannot clone or fetch from it.

## Setting it up

In the repository you push from, with the `impulse-compute` CLI logged in:

```sh
impulse-compute git remote web
```

This adds a remote named `impulse` for the service `web` (`--name` picks another name). It also sets up a credential
helper for that remote alone. When git pushes, it asks the CLI for your key, so the key is never written into
`.git/config`, and no other credential helper (your keychain's included) stores it.

Then deploy:

```sh
git push impulse main
```

A push to a service deploys its **deploy branch**: `main` unless you choose another. To deploy another local branch,
push it to the deploy branch:

```sh
git push impulse my-feature:main
```

## What a push does

1. The remote checks the push: one branch, the deploy branch, never a deletion, and a commit pushed on the branch the
   remote names now.
2. It stores your repository. Each service's repository is kept encrypted, with a key of its own, and is deleted with
   the service.
3. It builds the commit as a deployment from an upload is built: a Dockerfile, a Node or Deno project, or a static
   binary (the service's `builder`, `auto` by default).
4. It rolls the deployment out. Once the deployment is live, the push succeeds, and the remote's branch names your
   commit.

`impulse-compute deployments list web` shows each pushed deployment with its commit.

## The remote's branch

The remote's branch names the last commit you pushed whose deployment went live.

- A rollback (`impulse-compute deployments rollback`, or an automatic one within the rollback window) changes what
  runs, not the branch.
- So does a deploy made another way (`impulse-compute deploy`, the API).
- A push whose deployment fails leaves the branch where it was.

Force pushes are accepted (`git push --force`): a rollback needs only the deployments' built images, not your history.

If someone else's push went live while yours was starting, yours is refused. Push again, with `--force` if your branch
no longer contains what the remote now names.

## Options

- `git push -o nowait impulse main` returns once the build is queued. The branch moves when the deployment goes live:
  `impulse-compute deployments list web` shows how it goes, and the API's `GET /builds/{build}/logs` (the push names
  the build) has its output.
- One push to a service runs at a time. A second push while one is deploying is refused, and says which push is
  running. An environment runs a few pushes at once across its services; a push beyond them is refused until one ends,
  and says so.

## Deploying a commit without a push

`impulse-compute deploy --service web --git main` deploys the remote's branch as it is now (its last commit that went
live): a redeploy, with the service's variables as they are now. `--git` also takes a full commit ID in the branch's
history, to deploy an earlier commit. The ref is resolved when you ask, and the deployment names its commit at once;
its tree is then made from the stored repository and built as a push's is. A commit the remote does not hold fails the
deployment (`commit_not_found`). The branch does not move. Through the API: `POST /services/{service}/deployments`
with `{"source": {"git": {"ref": "main"}}}`.

A deployment from git counts toward your plan's pushes in an hour, as a push does.

## If a push is interrupted

A push waits for its deployment. If your connection ends first (you press Ctrl-C, or your network drops), the
deployment goes on, and the remote's branch moves if it goes live: `impulse-compute deployments list web` shows how it ends.
A push also ends, with the same advice, if its deployment is still rolling out after the push's time limit.

## The source's settings

A service's git source has three settings: its deploy branch (`main`), its **root** within the repository (`.`, or a
directory such as `apps/web` for a monorepo: only that directory is built), and its builder (`auto`). Change them with
`PUT /services/{service}/source`, and read them, with the remote's URL and the last deployed commit, with
`GET /services/{service}/source`. A function service builds its functions with the functions builder, so its builder
stays `auto`.

## What is not deployed

- **Submodules:** their directories arrive empty. The push says so.
- **Git LFS:** files tracked by LFS are deployed as their pointer files. The push says so.
- **A shallow clone's push** (CI's default checkout) is refused, because the remote stores whole histories. Fetch the
  whole history first (`git fetch --unshallow`).

## Limits

Your plan sets three limits:

- a repository's stored size;
- the size of one push;
- the pushes an environment may make in an hour.

A push past a size is refused with the size it passed. A push past the hourly limit is refused before it is sent. A
plan without git pushes refuses them, and so does a suspended environment until it is restored.
