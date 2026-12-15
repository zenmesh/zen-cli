# Security Policy

Zen Cleaner and the zen tooling take supply-chain security seriously.

## Reporting a vulnerability

Report privately via GitHub Security Advisories ("Report a vulnerability"
on this repository) or email security@zen-mesh.io. Do not open a public
issue for an unpatched vulnerability.

## Supply chain

- Zero third-party dependencies in this repository (stdlib only) — the
  dependency surface IS the Go toolchain.
- Releases are built reproducibly from the pinned toolchain; artifacts are
  verifiable by digest.
- The connection config NEVER carries token material — only references
  (env vars, file paths). Secrets resolve through the products' own
  custody flows.

## Supported versions

The latest tagged release.
