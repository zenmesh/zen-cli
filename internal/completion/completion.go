// Copyright 2026 Zen Mesh. All rights reserved.

// Package completion emits the shell completion scripts. Every script
// funnels completions through `zen __complete` — the single completion
// entry: the dispatcher completes the products, and delegates deeper
// positions to each product's own __complete when it supports one.
package completion

const Bash = `# zen completion (bash) — source this: source <(zen completion bash)
_zen_completion() {
  local cur
  cur="${COMP_WORDS[COMP_CWORD]}"
  local out
  out="$(zen __complete "${COMP_WORDS[@]:1}" 2>/dev/null)"
  while IFS= read -r line; do
    [ -z "$line" ] && continue
    COMPREPLY+=( "$(compgen -W "$line" -- "$cur")" )
  done <<< "$out"
}
complete -F _zen_completion zen
`

const Zsh = `#compdef zen
# zen completion (zsh) — source this: source <(zen completion zsh)
_zen_completion() {
  local -a out
  out=(${(f)"$(zen __complete "${words[@]:1}" 2>/dev/null)"})
  _describe 'zen' out
}
compdef _zen_completion zen
`

const Fish = `# zen completion (fish) — run once: zen completion fish | source
complete -c zen -f -a '(zen __complete (commandline -opc) (commandline -ct))'
`
