---
type: Process
title: Repository layout and tools
description: "What each top-level folder of the repository holds, and the tools used to work in it: mise for tool versions, just for tasks, okf, Serena, rumdl and Vale."
tags: [conventions, repository, tools]
generated: { by: agent/claude, at: "2026-12-12T04:23:50Z" }
status: stable
---

## Layout

| Path | Holds |
| --- | --- |
| `knowledge/` | The knowledge bundle: project, domain, decisions, reference, conventions ([maintaining it](knowledge-bundle.md)) |
| `specs/` | The roadmap, milestones and feature specs ([ADR-0002](../decisions/0002-spec-driven-development-workflow.md)) |
| `go.mod` | The Go module and the Go version |
| `styles/` | Vale styles, used to check commit messages ([commits](commits.md)); fetched by `vale sync` and not committed, except the project vocabulary in `styles/config/vocabularies/Katamaran/` |
| `justfile` | Task recipes, such as `just lint` |
| `mise.toml` | The tools and their versions |
| `.mcp.json` | MCP servers for agents: okf-memory and Serena |
| `AGENTS.md`, `CLAUDE.md` | Instructions for coding agents |

There is no application code yet. The operator is to be built on
`controller-runtime`, with a layout of our own
([ADR-0005](../decisions/0005-controller-runtime.md)).

## Tools

- **mise** installs every tool listed in `mise.toml`: the agent tooling
  (okf, just, rumdl, Vale, and uv for Serena) and the Kubernetes tooling
  (Go, kubebuilder, kind, kubectl). Run `mise install` after cloning.
- **Go** comes from `go.mod`: the `go` line sets the language version, and
  the `toolchain` line pins the exact release. mise, the `go` command and
  `setup-go` in CI all use the `toolchain` line, so changing it changes the
  toolchain everywhere. Container images that build Go are kept on the same
  minor version.
- Other versions in `mise.toml` are to be pinned rather than `latest`.
- **just** runs the tasks. The pipeline is to be a set of `just` recipes that
  run the same way on a laptop and in CI.
- **okf** reads, changes and validates the knowledge bundle.
- **Serena** gives agents semantic code navigation and editing through the
  Go language server: find symbols, references and implementations, and
  edit by symbol. It runs as an MCP server with `uvx`, and keeps its project
  settings in `.serena/`.
- **rumdl** checks and formats Markdown.
- **Vale** checks commit messages.
- IDE files such as `.idea/` are not committed.
