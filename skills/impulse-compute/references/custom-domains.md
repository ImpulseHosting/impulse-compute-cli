# Custom domains

Serve a service at a name of your own, such as `app.example.com`. Add the domain, make two DNS records at your DNS
provider, and Compute checks them, orders the name's certificate from Let's Encrypt (or from Google Trust Services when
Let's Encrypt can't issue it), and serves your service at the name over HTTPS. The certificate renews itself.

## Adding a domain

With the `impulse-compute` CLI logged in:

```sh
impulse-compute domains add app.example.com --service web --wait
```

It prints the two records to make, exactly as you should enter them:

| Type | Name | Value |
|---|---|---|
| CNAME | `app.example.com` | your environment's own name, such as `acme-x7k2.dfw.app.impulse.run` |
| TXT | `_impulse-challenge.app.example.com` | `impulse-domain=` and a value made for this environment and this name |

Make both at your DNS provider. With `--wait`, the CLI waits until the domain is active, saying what it is waiting
for. Without it, follow the domain with `impulse-compute domains get app.example.com`.

A new domain is checked every minute at first, so a record you have just made is seen within a minute. Once both
records are seen, its certificate is ordered, which usually takes a minute or two. To check at once, run
`impulse-compute domains check app.example.com`.

## The two records

- **The CNAME** points the name at your environment. Every service of the environment answers through it, so moving the
  domain to another service needs no DNS change.
- **The TXT record** proves the name is yours. Keep it. While it holds your value, no one else can take the name, even
  by pointing it at their own environment. Your value never changes: if you remove the domain and add it again later, the
  same two records work.

Each renewal checks the records again, and needs the TXT record or the CNAME. With your DNS provider's proxy in front
of the name, the CNAME is hidden from view, so the TXT record is what keeps your renewals going.

## A domain's states

| State | What it means |
|---|---|
| `pending` | Waiting for its records. Its reason says which one isn't seen yet. |
| `issuing` | Verified: its certificate is on its way. The name serves your service once it is active. |
| `active` | Serving its certificate. |
| `failed` | No certificate. Its reason says why: fix that, then run `impulse-compute domains check`. |

A pending domain is checked less often as time goes on, and after seven days its checks stop until you run
`impulse-compute domains check`. A certificate that can't be ordered yet is tried again on its own, less often each
time; after five tries stopped by its records, its proxy or the certificate authority, the domain fails, saying why.

## Apex names

A CNAME isn't allowed at the apex of a zone (`example.com` itself). An apex name works where your DNS provider flattens
a CNAME at the apex, as Cloudflare does (others call it ALIAS or ANAME). Otherwise, serve your service at a name under
it, such as `www.example.com`.

## Cloudflare

Cloudflare's proxy works in front of a custom domain:

1. Leave the CNAME **DNS only** (the grey cloud) until the domain is active.
2. Once it is active, you may turn the proxy on (the orange cloud), with the SSL/TLS encryption mode set to
   **Full (strict)**. "Always Use HTTPS" is fine.
3. Never use **Flexible**: it reaches your service over plain HTTP, and the site answers that its proxy must reach it
   over HTTPS.
4. Leave `/.well-known/acme-challenge/` uncached: renewals are validated through the proxy.

Cloudflare is the one proxy Compute recognizes. Another proxy or CDN in front of the name isn't supported.

## CAA records

CAA records say which certificate authorities may issue certificates for your domain. With none, any may, and there is
nothing to do. If your domain has them, allow both authorities Compute uses: Let's Encrypt, and Google Trust Services,
which steps in when Let's Encrypt can't issue (it is down, or busy):

```text
example.com.  CAA  0 issue "letsencrypt.org"
example.com.  CAA  0 issue "pki.goog"
```

A domain whose CAA records allow only one of the two still gets its certificate from that one, but the other can't step
in for it. If they allow neither, the domain says so (`caa_forbids`) and names the records to add. The domain's
`certificate.issuer` says which authority issued its certificate.

## Extra addresses

The name must point at Compute alone. An extra A or AAAA record, such as an old IPv6 address, sends some visitors
elsewhere. It also sends the certificate authority's validators elsewhere, since they try IPv6 first. The domain names
any such address (`not_pointing`). Remove it.

## Renewals

Certificates renew themselves, well before they end, with the authority that issued them (or the other one, if that
one can't). If a domain's records stop passing (its TXT record and CNAME gone, the name pointing elsewhere, or CAA
allowing neither authority), its renewal is **blocked**. The domain says why,
and its certificate keeps serving until it ends. Put the records back, and it renews within a day (at once with
`impulse-compute domains check`). If a renewal doesn't go through (its proxy doesn't pass the challenge through, say),
the renewal is **failing**: the domain says why, and it is tried again within a day while its certificate serves.

## Moving and removing

- **Moving:** `impulse-compute domains move app.example.com --service api` serves the name from another service at once,
  with the same certificate and no DNS change. `--none` serves it from no service.
- **Removing:** `impulse-compute domains remove app.example.com` stops serving the name at once and deletes its
  certificate. Its records can go then. Leave the TXT record in place if you may add the domain again.
- **Another environment** can take a name only once your TXT value is replaced with its own, at your DNS. While both
  values are there, the other environment waits.

## Limits

Your plan sets how many domains an environment may have (`impulse-compute whoami --json` shows its limits,
`custom_domains` among them). An environment adds domains at a bounded rate an hour, and a check of a domain can be asked
for again shortly after the last. Past either, the API answers `rate_limited`, saying when to try again.

## From code and agents

The Compute API's routes are `GET /domains` (with `?service=`), `POST /domains`, `GET`, `PATCH` and `DELETE`
`/domains/{domain}`, and `POST /domains/{domain}/check`, where `{domain}` is the domain's ID or its hostname. The SDKs
wrap each of them. Compute's MCP server offers `domain_list`, `domain_add` and `domain_check`.
