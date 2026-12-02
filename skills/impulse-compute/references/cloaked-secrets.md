# Cloaked secrets

A cloaked secret is a secret your code uses but never holds. Your workload is given a placeholder in place of the
value. When it makes an HTTPS request to one of the secret's hosts, the egress proxy on the machine that runs it,
outside your workload's VM, puts the value in place of the placeholder in the request headers you named. The value
never enters the VM: it is not in its environment, its memory, its files, its snapshots or its logs.

Use one for an API key that only has to reach an API: a model provider's key, a payment provider's, a source host's
token. Code you did not write, and code that misbehaves, can then use the key against that API while it runs, but
cannot copy the key out.

## Setting one

Set a secret with a `cloak`: the hosts its value may go to, and the request headers it goes in (`Authorization` unless
you say otherwise).

```sh
curl -X PUT https://api.impulse.host/compute/v1/env/OPENAI_API_KEY \
  -H "Authorization: Bearer $COMPUTE_API_KEY" -H "Content-Type: application/json" -H "Idempotency-Key: $(uuidgen)" \
  -d '{"value": "sk-...", "secret": true, "cloak": {"hosts": ["api.openai.com"]}}'
```

With the TypeScript SDK:

```ts
await compute.api.setEnvVar("OPENAI_API_KEY", {}, { value: "sk-...", secret: true, cloak: { hosts: ["api.openai.com"] } });
const sbx = await compute.sandboxes.create({ template: "node", secrets: ["OPENAI_API_KEY"], firewallPolicy: "open" });
```

With the Python SDK:

```python
compute.api.set_env_var("OPENAI_API_KEY", {"value": "sk-...", "secret": True, "cloak": {"hosts": ["api.openai.com"]}})
sbx = compute.sandboxes.create(template="node", secrets=["OPENAI_API_KEY"], firewall_policy="open")
```

The workload sees `OPENAI_API_KEY=impulse_cloaked_...` and uses it as it would the key: a client that sends
`Authorization: Bearer <key>` sends the placeholder, and the request that reaches `api.openai.com` carries the key.
The placeholder may be all of a header's value or part of it.

A service picks a new or changed secret up at its next deploy, or at once when you set it with `"apply": "restart"`.
A sandbox has the secrets it was made with: one made after the change has the new one.

## The rules

- **HTTPS to the named hosts only.** The value goes only into requests made over TLS to port 443 of a host you named,
  by its exact name: never an address, a wildcard or a public suffix. Any other request carries the placeholder as
  written, so a host you did not name only ever sees the placeholder.
- **The named headers only.** The value goes only into the headers you named. It never goes into a URL, a request
  body, a trailer or any other header. A header that frames or routes a request, or that servers commonly echo, cannot
  be named: `Host`, `Content-Length`, `Transfer-Encoding`, `Expect`, `Connection`, `Upgrade`, `Keep-Alive`, `Te`,
  `Trailer`, `Origin`, `Proxy-Authorization`, `Proxy-Authenticate`, `Proxy-Connection`, `Http2-Settings` and any
  `Sec-WebSocket-` header.
- **The real host, verified.** The proxy sends the request on over TLS to the address your workload connected to, and
  verifies the host's certificate for the name.
- **A response is read for the value.** A value a response sends back, in its headers, trailers or body, is turned back
  into the placeholder: as it was sent, as JSON writes it in a string (escaped in any of the ways JSON encoders do, and
  within a JSON string inside another), percent-encoded, or in base64 (in either alphabet, as gRPC's `-bin` headers and
  Connect's error details write it, among others). A host's response is read for the values it is sent. A streamed
  response (server-sent events, a gRPC or Connect stream) still arrives as it comes, though a gRPC or Connect message
  the value is turned back in changes length, and its client cannot read it. To read the body, the proxy asks a cloaked
  host for the whole response in a form it can read:
  - a range request (`Range`, or Azure's `x-ms-range`) gets the whole response, so a downloader that fetches one file
    in ranges fetches it whole each time;
  - a response's body comes uncompressed and without a known length, and without the digests a host makes from a
    body (`Content-Digest`, `Content-MD5`, `x-amz-checksum-*`, `x-goog-hash` and the like), from every response;
  - a response the proxy cannot read is refused (`502`): one in an encoding other than gzip (Brotli, for example), with
    compressed gRPC or Connect messages, in gRPC-Web's text form, or in a character set other than UTF-8, ASCII and
    those that write ASCII as ASCII (UTF-16, for example, or a name the proxy does not know; for a value with characters
    past ASCII, any but UTF-8, ASCII and ISO-8859-1). It is refused after the host has answered: a client that retries
    on `502` may repeat a request that changed something. A body that begins as UTF-16 does (with its byte order mark)
    is cut off where it begins.

  Reading costs time: a large response from a cloaked host comes more slowly than from any other host, and a sandbox's
  responses (or one instance of a service's) are read two at a time; one whose cloaked secrets are very large, many of
  them for each host, may have a connection refused (`502`). A host that sends the value back in another form (base64
  broken across lines, an HTML entity for one of its characters, a part of it, inside an archive) would still show your
  workload the value, a host that streams back what your workload sends, piece by piece, lets a guess at the value be
  checked a character at a time, and an `ETag` a host makes from a response that echoes the value is kept, which lets a
  guess at the value be checked against it: name only hosts that do not echo the header, and cloak a random key, never a
  password a person chose. A `TRACE` request, which echoes a request, is refused for a cloaked host (`405`), and so is a
  request whose `Host` is not the name its connection was made to (`421`).
- **Your firewall policy still applies.** A workload whose policy does not let it reach a host at 443 gets no value
  there. An allowlist that names the host lets the value through.
- **Port 443 goes through the proxy.** With an open policy, a workload whose policy reaches a cloaked host has every
  TCP connection to port 443 sent through the proxy, which passes any other host's on untouched; one that sends no
  TLS hello within 10 seconds is closed (a protocol on 443 in which the server speaks first does not work). It cannot
  send UDP to port 443, so HTTP/3 is not used: clients fall back to HTTP/2 or HTTP/1.1 over TCP.
- **No client certificates.** Your workload's TLS connection to a cloaked host ends at the proxy. A host that wants a
  client certificate cannot be reached that way.
- **Sizes.** A value is 8 to 8192 bytes of header text, with no space or tab at either end, and does not end within an
  escape: with `%`, `%` and a hex digit, a backslash, or a `\u` escape cut short. A secret names at most 32
  hosts and 8 headers. An environment has at most 32 cloaked secrets, naming at most 32 hosts (4 KiB of names), and
  48 KiB of them together, each counted with its hosts and headers.
- **Rates.** A workload has at most 128 requests to its cloaked hosts in flight at once, each with at most 64 KiB of
  headers once its values are in, and its values may add 1 MiB a second to its requests (4 MiB at once). The proxy
  answers a request past these itself, with `429` (too many) or `431` (headers too large): not the host's own
  answer.

## Trusting the proxy

To put the value in, the proxy answers your workload for the secret's hosts with a certificate of its own. Your
workload trusts it through a certificate authority made for your environment, valid for your cloaked secrets' hosts
alone: it cannot vouch for any other name. The authority is given to each workload that has a cloaked secret, at its
start, in these files:

| File | What it is |
|---|---|
| `/etc/ssl/impulse/cloak-root.pem` | The authority alone |
| `/etc/ssl/impulse/ca-bundle.pem` | Your image's own trusted roots, with the authority after them |
| `/etc/ssl/impulse/truststore.p12` | A Java trust store (PKCS #12, no password): the bundle's roots, those of the JDK at your `JAVA_HOME` (any you imported with `keytool` among them), and the authority |

Each of these variables is set unless your image or your configuration sets it:

| Variable | Set to | Read by |
|---|---|---|
| `NODE_EXTRA_CA_CERTS` | the authority | Node |
| `DENO_CERT` | the authority | Deno |
| `SSL_CERT_FILE` | the bundle | OpenSSL's defaults (and what uses them), Go |
| `REQUESTS_CA_BUNDLE` | the bundle | Python's `requests` |
| `CURL_CA_BUNDLE` | the bundle | curl |
| `JAVA_TOOL_OPTIONS` | the trust store's options | every JVM |

The bundle's variables and the JVM's options are set only when your image keeps trusted roots of its own (the
`ca-certificates` package of Debian, Ubuntu, Alpine, Fedora and the like): pointing a client at a bundle without them
would leave it trusting nothing else. When your image or configuration already sets `JAVA_TOOL_OPTIONS`, the trust
store's options are added to it, unless it names a trust store of its own.

A JVM uses the trust store in place of its own, so the store takes in your JDK's: a JVM of another JDK than
`JAVA_HOME`'s trusts the store's roots, but not a root imported into its own JDK alone. A JVM
given a trust store of its own (in `JAVA_TOOL_OPTIONS`, `JDK_JAVA_OPTIONS`, `_JAVA_OPTIONS` or on its command line)
uses that one: add `/etc/ssl/impulse/cloak-root.pem` to it with `keytool -importcert`. Every JVM prints a line to its
standard error saying it picked up `JAVA_TOOL_OPTIONS`.

These clients trust the proxy with nothing more from you (we test each): curl, Node's `fetch`, Python's `urllib`,
Deno's `fetch`, Go's `net/http`, and Java 21's and Java 8's `HttpsURLConnection`. A client that carries a root list of
its own, or pins a host's certificate, does not read these files: point it at `/etc/ssl/impulse/cloak-root.pem`, or
the request is refused as untrusted (and no value is sent).

Impulse renews the certificates the proxy uses on its own, while your workloads run, without a restart, and
connections already open carry on. The authority your workload trusts stays the same for its life, and lasts at
least five years from its start; a workload deployed again trusts the newest.

## Changing a secret

- **A new value** takes effect where the secret goes next: a service's next deploy, or a sandbox made after.
- **New hosts** take effect for workloads deployed, and sandboxes made, after the change, each trusting an authority
  that covers them. Workloads from before keep their hosts until they are replaced.
- **No cloak:** set it again with `"cloak": null` and the next deploy gets the value itself, as a plain secret.
  Setting the value alone keeps the cloak it has.

## What it does not do

A cloaked secret keeps the value out of your workload, not its use. While a workload runs, it can make requests with
the secret to the secret's hosts, as your code does. Name only the hosts the secret is for, keep the headers to the
ones the API reads, and revoke a key at its provider if a workload that held its placeholder was compromised.
