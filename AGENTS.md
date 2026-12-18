# zen-cli — rules for AI assistants and contributors

The short list that keeps the tree consistent. The README is the product
document; this file records the laws that a fresh contributor (human or
assistant) would otherwise rediscover by breaking them.

## The tree is Go-only, and the gate enforces itself

`cmd/zencliqueck` is the committed local gate: the tree carries only
`.go/.md/.json/.yml` (workflows). No shell scripts, no binaries, no
private-dependency shortcuts — dispatcher logic lands in Go or not at
all. There is deliberately no exemption mechanism of any kind: the gate
cannot waive anything (including itself) from its own checks. Failures
exit 1.

## The naming law — prefix on surfaces, short token only in the grammar

Anything that lands on PATH or in kubectl's plugin namespace carries the
full prefix (`zen-meerkat`, `zen-cleaner`, and the same shape for future
products). The SHORT token (`zen meerkat kev list`) belongs ONLY inside
this dispatcher's grammar: the dispatcher discovers `zen-<product>`
executables and translates the resource words — it never ships or
documents a bare-product binary. Kubectl plugin filenames use the
underscore (`kubectl-zen_meerkat`); kubectl maps underscores in plugin
filenames to dashes in invocation, so documentation always writes the
dashed invocation (`kubectl zen-meerkat kev list`) and keeps the
underscore only where the literal filename is meant. The zen-grammar
teeth gate in zen-mgmt is the machine check for the verbs; this law is
the naming counterpart.

## Public surfaces say what, not how

Operator interface only: commands, flags, discovery conventions, exit
codes. No internals beyond what this public repository documents.

## No internal process language on public surfaces

This repository is public; internal process vocabulary never appears in
code comments, YAML comments, docs, or READMEs. Every artifact carries
RATIONALE, not attribution:

- No names of maintainers, reviewers, or anyone from the wider internal
  workspace; no "owner decision", "per the ticket", "tranche", "lane",
  "stop rule", "report-back", or references to internal coordination
  documents or directories.
- Replace WHO decided with WHY it is the way it is: the constraint a
  rule satisfies, the failure it prevents.
- History stays in git history and factual release records; governance
  files (MAINTAINERS and similar) are where a name legitimately belongs.
- Every new comment/doc passes the same test before it lands: could a
  first-time external reader understand it with zero internal context?
  If not, rewrite it until they can.
