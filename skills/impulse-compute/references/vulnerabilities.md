# Known vulnerabilities

Each deployment's build lists the packages in the image it makes, and Compute checks that list against published
security advisories: once when the build ends, and again whenever a new or changed advisory names one of those packages,
for as long as the deployment can run. A match is a **finding**. A service whose running deployment has findings worth
acting on gets a `vulnerability` [alert](alerts.md), so a vulnerability published months after you deployed still
reaches you.

The findings are yours alone: they are never used to judge your account.

## What is listed

The build reads the image it made, after every step of the build has run. It runs nothing it finds and never leaves the
image.

| Packages | Read from |
|---|---|
| Debian's and Alpine's | the image's package database (`/var/lib/dpkg/status`, `/lib/apk/db/installed`), each by its source package |
| npm's | every installed package (each `node_modules/<name>/package.json`, pnpm's store included); and a lockfile with no `node_modules` beside it, for code bundled without one: `package-lock.json`, `npm-shrinkwrap.json`, `pnpm-lock.yaml`, `yarn.lock`, and the npm packages of `deno.lock` |
| Go's | each Go executable's build information: its modules, and the Go standard library it was built with |

Not read yet: Python, Ruby, Java, Rust and PHP packages; Ubuntu's, Red Hat's and other distributions' packages; Deno's
`jsr:` and remote modules. An image that holds them gets no findings for them, and its list says so in its notes. The
kernel's packages (Debian's `linux` headers, say) are listed but never matched: every workload runs Compute's own kernel,
never its image's.

## Where the advisories come from

From [OSV](https://osv.dev), which gathers GitHub's advisory database, Go's vulnerability database, Debian's and
Alpine's security trackers, and reports of malicious npm packages. Compute brings its copy up to date every hour; each
finding links to its advisory, and a withdrawn advisory's findings go.

## Reading them

```sh
impulse-compute services vulnerabilities web                       # those that raise the alert, the most severe first
impulse-compute services vulnerabilities web --all                 # every one
impulse-compute services vulnerabilities web --deployment dpl_01j...  # an earlier deployment's
```

Over the API, `GET /services/{service}/vulnerabilities` lists the findings of the deployment the service runs (or the
one `deployment` names), newest first. Agents read them with the MCP server's `vulnerability_list` tool. In the client
area, a service's **Vulnerabilities** view lists those to act on first, the most severe first, each linked to its
advisory, and **Show all** lists the rest.

```json
{
  "service": "srv_01j…",
  "deployment": "dpl_01j…",
  "sbom": {"state": "complete", "reason": null, "packages": 412, "os": "Debian GNU/Linux 13 (trixie)", "notes": [],
           "scanned_at": "2026-11-19T10:02:11Z"},
  "advisories_updated_at": "2026-11-19T11:00:04Z",
  "items": [
    {"id": "vul_01j…",
     "advisory": {"id": "GHSA-29mw-wpgm-hmr9", "aliases": ["CVE-2020-28500"], "summary": "Regular Expression Denial of Service (ReDoS) in lodash",
                  "severity": "medium", "score": null, "malicious": false, "published_at": "2022-01-06T20:30:46Z",
                  "modified_at": "2025-09-29T21:12:31Z", "url": "https://osv.dev/vulnerability/GHSA-29mw-wpgm-hmr9"},
     "package": {"ecosystem": "npm", "name": "lodash", "version": "4.17.20", "paths": ["/app/node_modules/lodash/package.json"]},
     "fixed_in": "4.17.21", "platform_managed": false, "alerts": true, "found_at": "2026-11-19T10:02:12Z"}
  ],
  "next_cursor": null
}
```

- `severity` is the advisory's own (critical, high, medium or low), else its CVSS v3 base score's (`score`); `unknown`
  when it has neither (Go's own advisories carry none).
- `fixed_in` is the lowest version that fixes it, when one is known.
- `malicious` marks a package reported as malicious: remove it, whatever its version.
- `platform_managed` marks an operating system package of the runtime image a template (Node, Deno, functions, a static
  binary) builds your app on. Impulse moves those images on, each month and sooner for a critical fix; deploying again
  afterwards picks up the fix.
- `alerts` says whether it raises the service's alert (below).

An empty list is only as good as `sbom.state` and `advisories_updated_at`: `partial` means something was not read (its
`notes` say what), and `unavailable` that no list was made (`reason`: `not_built`, the deployment has no image yet;
`not_scanned`, it was built before packages were listed; `not_reported` or `not_read`, its build's list was not
there or could not be read). Deploying again makes a list.

## The alert

A service has one `vulnerability` alert while its running deployment has findings that alert:

- a package reported as **malicious**, always;
- your **application's** packages (npm, Go) with a **known fix**, or rated **critical** or **high**;
- **operating system** packages of an image you chose (a Dockerfile's base, an image you deploy) with a known fix that
  your distribution ships. Those of a template's runtime image are listed, not alerted: Impulse keeps that image
  current.

Its subject is the service's ID; its level is `critical` when one of its advisories is critical or a malicious package's,
`warning` otherwise; its threshold names the most severe (`malicious`, `critical`, `high`, ...). Its fields carry the
service's name, the advisories (by ID) and how many there are, by severity. It changes as advisories are matched or fixed,
and resolves when none is left (`cleared`: you deployed a fix, or an advisory was withdrawn) or the service is deleted
(`removed`). Previews of pull requests raise none.

```sh
impulse-compute alerts webhook add https://ops.example.com/security --kinds vulnerability --min-level critical
```

## Fixing one

Raise the package to `fixed_in` or later (`npm install lodash@4.17.21`, `go get example.com/mod@v1.2.4`, a newer base
image or `apt-get upgrade` in your Dockerfile), commit the lockfile, and deploy. The new deployment's list is checked
when its build ends, and the alert resolves once it is live.
