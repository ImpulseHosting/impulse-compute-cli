# ImpulseCompute CLI, Skill & SDKs

Official command-line tool, MCP server, agent skill, and TypeScript/Python SDKs for **[ImpulseCompute](https://impulsecompute.io)** — managed web services, workers, scheduled jobs, Edge Functions, and code sandboxes, each isolated in its own Firecracker microVM.

**Links:** [Homepage](https://impulsecompute.io) · [MCP Server Overview](https://impulsecompute.io/mcp) · [Benchmarks](https://impulsecompute.io/benchmarks) · [Docs](https://docs.impulsecompute.io) · [llms.txt](https://impulsecompute.io/llms.txt)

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

## Hosted Remote OAuth 2.1 MCP Server

Connect Claude, ChatGPT, Cursor, VS Code, or Antigravity directly to ImpulseCompute with 1-click OAuth 2.1 + PKCE (`S256`) and Dynamic Client Registration (RFC 7591):

- **Server URL:** `https://mcp.impulsecompute.io/mcp`
- **Capabilities:** Launch Firecracker microVM code sandboxes (~125ms cold boot, E2B-compatible lifecycle), deploy web services/workers/cron jobs, inspect live logs, manage secrets, and run ephemeral code execution with hardware KVM isolation.
- **Full MCP Setup Guide:** [impulsecompute.io/mcp](https://impulsecompute.io/mcp)

## Guides & Comparisons

- [ImpulseCompute MCP Server Overview](https://impulsecompute.io/mcp)
- [Best E2B Alternatives for AI Code Sandboxes (2026)](https://impulsecompute.io/compare/best-e2b-alternatives)
- [Best Firecracker MicroVM Cloud Hosts (2026)](https://impulsecompute.io/compare/best-microvm-cloud-hosts)
- [Live Firecracker Cold-Boot & I/O Benchmarks](https://impulsecompute.io/benchmarks)
