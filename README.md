# ImpulseCompute CLI, Skill & SDKs

Official command-line tool, MCP server, agent skill, and TypeScript/Python SDKs for **ImpulseCompute** — managed web services, workers, scheduled jobs, Edge Functions, and code sandboxes, each isolated in its own Firecracker microVM.

| Surface | Package / Target | Install |
|---|---|---|
| **CLI & MCP Server** (`impulse` / `impulse-compute`) | Linux & macOS (`amd64`, `arm64`) | `curl -fsSL https://impulsecompute.io/install.sh \| sh` |
| **CLI & MCP Server** (`impulse.exe` / `impulse-compute.exe`) | Windows (`amd64`, `arm64`) | `irm https://impulsecompute.io/install.ps1 \| iex` |
| **CLI via Go** (`cmd/impulse`, `cmd/impulse-compute`) | Go 1.26+ | `go install github.com/ImpulseHosting/impulse-compute-cli/cmd/impulse@latest` |
| **TypeScript SDK** ([`sdk/typescript`](sdk/typescript)) | [`@impulsehosting/compute`](https://www.npmjs.com/package/@impulsehosting/compute) | `npm install @impulsehosting/compute` |
| **Python SDK** ([`sdk/python`](sdk/python)) | [`impulse-compute`](https://pypi.org/project/impulse-compute/) | `pip install impulse-compute` |
| **Agent Skill & Plugin** ([`skills/impulse-compute`](skills/impulse-compute)) | Claude Code / MCP / Agent Skill | `.claude-plugin` & `skills/impulse-compute` |

Everything in this repository is MIT-licensed ([LICENSE](LICENSE)).

## Releases & Provenance

- **CLI (`vX.Y.Z`):** Built reproducibly in `.github/workflows/cli-release.yml` with keyless Sigstore build provenance attestations (`gh attestation verify <archive> --owner ImpulseHosting`).
- **SDKs (`sdk-vX.Y.Z`):** Published in `.github/workflows/sdk-release.yml` directly to npm and PyPI via GitHub OpenID Connect Trusted Publishing (no long-lived registry tokens, full npm provenance).
