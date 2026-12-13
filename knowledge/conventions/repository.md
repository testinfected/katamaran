---
type: Process
title: Repository layout and tools
description: "What each top-level folder of the repository holds, and the tools used to work in it: mise for tool versions, just for tasks, okf, Serena, rumdl and Vale."
tags: [conventions, repository, tools]
generated: { by: agent/claude, at: "2026-12-13T05:51:18Z" }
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

The code follows a layout of our own, organised around the domain:
`cmd/katamaran/` for the manager, `config/` for its plain YAML manifests,
and `api/`, `internal/` and `test/acceptance/` as they come
([ADR-0005](../decisions/0005-controller-runtime.md)). `.golangci.yml`
configures `golangci-lint`, which `just lint` runs.

## Tools

- **mise** installs every tool listed in `mise.toml`: the agent tooling
  (okf, just, rumdl, Vale, and uv for Serena) and the Kubernetes tooling
  (Go, kind, kubectl, ko). Run `mise install` after cloning. mise also
  sets `KIND_EXPERIMENTAL_PROVIDER=podman` for the project.
- **Go** comes from `go.mod`: the `go` line sets the language version, and
  the `toolchain` line pins the exact release. mise, the `go` command and
  `setup-go` in CI all use the `toolchain` line, so changing it changes the
  toolchain everywhere. `ko` builds images with that same toolchain.
- Every other version in `mise.toml` is pinned, never `latest`, so laptops and
  CI use the same tools
  ([ADR-0011](../decisions/0011-ci-with-just-and-mise.md)). Upgrading a tool is
  a change of its own, checked with `just lint` and the tests.
- **just** runs the tasks. The CI pipeline is a set of `just` recipes that run
  the same way on a laptop and in CI, where GitHub Actions only installs mise
  and calls a recipe ([ADR-0011](../decisions/0011-ci-with-just-and-mise.md)).
- **Podman** runs containers, Kind's nodes included, rather than Docker. It
  is installed with the system, not by mise, and runs rootless
  ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)).
- **ko** builds the manager image from the Go module, without a Dockerfile
  ([ADR-0009](../decisions/0009-images-with-ko-and-podman.md)).
- **gotestsum** runs the Go tests for `just test`, printing each test as a
  sentence made from its name (`--format testdox`), so tests are named as
  sentences about behaviour.
- **okf** reads, changes and validates the knowledge bundle.
- **Serena** gives agents semantic code navigation and editing through the
  Go language server: find symbols, references and implementations, and
  edit by symbol. It runs as an MCP server with `uvx`, and keeps its project
  settings in `.serena/`.
- **rumdl** checks and formats Markdown.
- **Vale** checks commit messages.
- IDE files such as `.idea/` are not committed.
