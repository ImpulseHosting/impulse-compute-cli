# ImpulseCompute SDKs

Client libraries for ImpulseCompute, which runs apps, jobs and sandboxes, each in a microVM of its own. The
`impulse-compute` command-line tool joins them here with its first release.

| Path | Package | Install |
|---|---|---|
| [`sdk/typescript`](sdk/typescript) | [`@impulsehosting/compute`](https://www.npmjs.com/package/@impulsehosting/compute) on npm | `npm install @impulsehosting/compute` |
| [`sdk/python`](sdk/python) | [`impulse-compute`](https://pypi.org/project/impulse-compute/) on PyPI | `pip install impulse-compute` |

Each SDK's README shows how to start. Both are under the MIT license ([LICENSE](LICENSE)).

## Releases

A tag `sdk-vX.Y.Z` on `main` publishes both packages at that version. The release workflow
(`.github/workflows/sdk-release.yml`) proves itself to npm and PyPI with GitHub's OpenID Connect token (trusted
publishing), so no publishing token is kept anywhere, and npm records each version's provenance.
