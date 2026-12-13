---
type: Decision
title: "ADR-0012: Logging"
description: "Katamaran logs through logr over log/slog with Charm's log as the handler: JSON in the cluster, text on a terminal, every verbosity level as debug, shared by controller-runtime and klog."
tags: [adr, logging, observability]
generated: { by: agent/claude, at: "2026-12-13T05:20:02Z" }
status: draft
---

## Context

Katamaran's manager is built on `controller-runtime`
([ADR-0005](0005-controller-runtime.md)), which logs through `logr`, an
interface with a backend chosen by the program. `client-go` logs through
`klog`, which can be redirected to a `logr` logger. The
[definition of done](../conventions/definition-of-done.md) asks for log
messages in the Kubernetes style, with key-value pairs.

Logs are read in two places: in the cluster, where they are collected and
searched, and on a terminal while developing. A `katamaran` CLI may come
later, and would use the charm.sh libraries for its output
([open questions](../project/open-questions.md)).

The backends considered:

- **`log/slog`**, the standard library's structured logger, which `logr`
  wraps with `logr.FromSlogHandler`. Any slog handler can then format the
  logs.
- **Charm's `log`** (`charm.land/log/v2`), a slog handler with text, JSON
  and logfmt formatters; its text is styled on a terminal.
- **zap**, Kubebuilder's default, with helpers and flags in
  `controller-runtime`: another dependency, chosen by habit more than need.
- **klog**, the logger of Kubernetes' own components, with global state.

`logr` maps a verbosity level `V(n)` to the slog level `-n`. Charm's `log`
only names the levels it knows, debug being `-4`, so `V(1)` to `V(3)` would
have no level, and `V(5)` and up would never show.

## Decision

We will log through **`logr` over `log/slog`, with Charm's `log` as the
handler**, set up by `internal/logging`:

- `--log-format` chooses `json`, `text`, or `auto`: text on a terminal,
  JSON anywhere else. The manager's Deployment sets `json`, and
  `just run` sets `text`.
- `--log-level` chooses the lowest level logged: `debug`, `info`, `warn` or
  `error`, `info` by default. Every `logr` verbosity level counts as debug,
  so `debug` shows all of them.
- The same logger serves Katamaran, `controller-runtime` and `klog`.
- Entries carry a timestamp in RFC 3339 format.

## Consequences

- One logging stack, from the standard library's interface, for the
  manager and a future CLI.
- JSON lines in the cluster keep nested values structured, such as the
  object a reconciliation is about; text flattens them.
- There is no finer verbosity than debug: `V(1)` and `V(10)` show together.
  A finer level would need a level flag of our own.
- Charm's styling libraries come into the manager's image even though it
  only writes JSON: a few megabytes.
- `controller-runtime`'s zap helpers and flags aren't used.
