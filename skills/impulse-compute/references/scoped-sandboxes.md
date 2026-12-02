# Scoped sandboxes

A sandbox runs code you may not trust: an agent's, a user's, a model's. A scoped sandbox gets narrow, short-lived
access to your project's data, and nothing more: a prefix of an Objects bucket, and the permissions of one of your
Impulse Auth users. It holds no standing key or password, and its firewall policy still decides what it reaches.

## A prefix of a bucket

Grant a sandbox one of your environment's per-workload storage bindings and a prefix of its bucket:

```sh
curl -X POST https://api.impulse.host/compute/v1/sandboxes \
  -H "Authorization: Bearer $COMPUTE_API_KEY" -H "Content-Type: application/json" -H "Idempotency-Key: $(uuidgen)" \
  -d '{"template": "node", "bindings": [{"binding": "agent-data", "prefix": "runs/42/"}]}'
```

- **Read-only unless you ask.** The sandbox can read and list objects under the prefix and nothing else. Add
  `"access": "read_write"` to let it write there too. It never reaches another prefix or another bucket.
- **Keys from its host, never in the sandbox.** The sandbox's VM has no key in its variables or files. The AWS SDKs
  ask the machine that runs it for one (the standard container credentials address, set up for you through
  `AWS_CONTAINER_CREDENTIALS_RELATIVE_URI`), and refresh it themselves: each key lasts an hour and is replaced well
  before it ends. `AWS_ENDPOINT_URL_S3`, `AWS_REGION`, `S3_BUCKET` and `S3_PREFIX` tell your code where to look.
- **Your key needs both permissions.** A grant needs an API key with `compute:manage` as well as `compute:sandbox`.
- **The firewall.** The sandbox reaches the binding's Objects server by name, and still nothing else you did not
  allow. A firewall policy that lets nothing out cannot be used with a grant.

## Acting as one of your users

`act_as` gives a sandbox the permissions of one of your Impulse Auth users, for a while: hand in that user's access
token, as your Auth service issued it, and the auth binding of that service.

```sh
curl -X POST https://api.impulse.host/compute/v1/sandboxes \
  -H "Authorization: Bearer $COMPUTE_API_KEY" -H "Content-Type: application/json" -H "Idempotency-Key: $(uuidgen)" \
  -d '{"template": "node", "ttl": "1h", "act_as": {"auth_binding": "users", "user_access_token": "'"$USER_ACCESS_TOKEN"'"}}'
```

Your Auth service checks the token before the sandbox is made. It is refused (`422 act_as_refused`, with the reason)
when it is not that service's token for one of its users (a token your Auth service issued to an application acting
for the user is refused too: hand in the user's own), when it ends within a minute or more than an hour from now, or
when it ends after the sandbox does: give the sandbox a `ttl` that reaches the token's end. Nothing is minted or
refreshed for you: the token is the one you handed in.

**Reading it in the sandbox.** The token is never in the sandbox's variables, files or view. Ask the machine that runs
it, at the address in `IMPULSE_ACT_AS_TOKEN_URI`, with the value in `IMPULSE_ACT_AS_AUTHORIZATION`:

```js
const res = await fetch(process.env.IMPULSE_ACT_AS_TOKEN_URI, {
  headers: { Authorization: process.env.IMPULSE_ACT_AS_AUTHORIZATION },
});
const { access_token, expires_at, user_id } = await res.json();
```

Read it each time you use it: a token you replace is served from then on. A `404` means none is served (you dropped
it, or it ended).

**Replacing and dropping it.** Before it ends, hand in a fresh token for the same user and the same auth binding:

```sh
curl -X PUT https://api.impulse.host/compute/v1/sandboxes/$SANDBOX/act_as \
  -H "Authorization: Bearer $COMPUTE_API_KEY" -H "Content-Type: application/json" -H "Idempotency-Key: $(uuidgen)" \
  -d '{"auth_binding": "users", "user_access_token": "'"$FRESH_TOKEN"'"}'
```

It is checked as the first one was, and served within seconds. A sandbox holds at most 16 tokens that have not ended:
replace it every few minutes at most, not on every call. `DELETE /sandboxes/$SANDBOX/act_as` stops serving the token. The sandbox's view shows whom it acts as (`act_as.user_id`) and when its token ends (`act_as.expires_at`,
`null` once dropped), never the token.

**From the SDKs.** The TypeScript and Python SDKs take both at the create and replace or drop the token on the
sandbox:

```ts
const sbx = await compute.sandboxes.create({
  template: "node",
  ttl: "1h",
  grant: { binding: "agent-data", prefix: "runs/42/" }, // access: "read_write" to write there too
  actAs: { authBinding: "users", userAccessToken },
});
await sbx.replaceActAs(freshToken);
await sbx.dropActAs();
```

```python
sbx = compute.sandboxes.create(
    template="node",
    ttl="1h",
    grant={"binding": "agent-data", "prefix": "runs/42/"},
    act_as={"auth_binding": "users", "user_access_token": user_access_token},
)
sbx.replace_act_as(fresh_token)
sbx.drop_act_as()
```

### What the token can do

The token is your user's whole credential for as long as it lasts. Anything running in the sandbox can read it, and
with it call your Auth service as the user: read and change the user's details, sign out the user's sessions, and
change the user's password unless your project requires reauthentication for that.

- **Require reauthentication for password changes** in every project whose tokens you hand to a sandbox. A password
  change then needs a fresh code sent to the user, which a copied token cannot get.
- **The Auth service is not opened for you.** The sandbox's firewall policy decides what it reaches, as for any
  sandbox. Allow your Auth service only if the sandbox's code must call it.
- **Dropping it stops serving it, not the token.** After `DELETE`, or the sandbox's end, the sandbox is no longer
  served the token, but a copy a process made stays valid until the token's own end. Hand in tokens that end soon.
- **Command output hides it.** A command's output shows `[redacted]` where the token appears, as for your secrets, but
  treat that as a safety net, not a guarantee.
