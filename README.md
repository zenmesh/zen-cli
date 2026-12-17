# zen — the unified CLI: one dispatcher, every product

`zen` is Zen Mesh's kubectl-grade command-line entry point: **one binary,
one grammar, every product.** It is a thin dispatcher in the kubectl plugin
model — a product participates by shipping an executable named
`zen-<product>` on PATH.

```bash
zen cleaner entitlements get       # the CleanerGate posture
zen meerkat threat-events list     # the threat-event surface
zen lock custody status            # the custody authority
zen products                       # what's discovered on PATH
```

## Install

```bash
go install github.com/zenmesh/zen-cli/cmd/zen@latest
source <(zen completion bash)   # also: zsh | fish
```

## The grammar (kubectl-aligned)

```
zen <product> <resource> <verb> [flags]
verbs: get | list | describe | create | apply | delete | status | logs
flags: -o json|yaml|table · -n/--namespace · --server · --dry-run · --wait
exit codes: 0 ok · 1 failure · 2 usage · 3 remote non-2xx
```

The verbs are a CLOSED vocabulary — a product's operation registry declares
its CLI bindings in this grammar, and the registry teeth refuse anything
else. Standards from day 0.

## The connection layer (contexts)

One config, three connection worlds: the **platform** (`api.zen-mesh.io`),
**self-hosted** OSS products, and **client-deployed** products — all just
contexts.

```bash
zen config show
zen config set-context platform https://api.zen-mesh.io --token-env ZEN_PLATFORM_TOKEN
zen config set-context local http://localhost:8080 --token-file /run/zen/token
zen config use-context platform
```

**Security law:** the config carries token *references* (an env var or a
file path), never token material. Safe to keep in your dotfiles.

## Writing a product plugin

Ship an executable named `zen-<product>` on PATH. That's it. Declare your
operations in your product's operation registry (the CLI column), follow
the verb vocabulary, and expose `__complete` if you want dynamic
completion — `zen` delegates to it automatically.

## Development

The repo carries a committed local gate (no bypass path exists): `core.hooksPath` points at `.githooks/`, whose shims run the canonical Go gate — `go run ./cmd/zencliqueck -profile fast|push` (gofmt, vet, build, tests, race, the smoke, and the content guards: **no shell scripts in the tree** — logic lands in Go programs, never bash helpers — no private zenmesh dependencies, stdlib-only go.mod, no secrets, no large files). After cloning:

```
git config core.hooksPath .githooks
```

## License

Apache-2.0
