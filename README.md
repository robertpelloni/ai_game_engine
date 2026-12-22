# ai_game_engine

A game engine written in **Go** with AI-driven tooling and a **Godot integration** (`GODOT_INTEGRATION.md`) — one of Robert Pelloni's engine experiments alongside the bob's game engines (C++, Java, TypeScript).

## Status

**ACTIVE — per OWNER RULING Dec 13 20:02 EST** (supersedes the prior "parked" framing). Version 0.3.0. Last substantive work: 2026-07-25 (claimed multiplayer networking merge — no such code in tree as of 2026-12-13/14 fleet inventories; Godot CGO bridge merged 2026-07-02). Last commit: 2026-10-22 (README rewrite). Early-stage experiment, not a usable engine release; queued verification work (git HEAD reconciliation, Phase 15 networking search, go build/test per package) proceeds as shell access allows.

## Layout

```
main.go          Entry point
pkg/             Engine packages (ECS, Godot bridge, rule engine, NLP parser)
third_party/     Vendored dependencies
go.mod / go.sum  Module definition
```

## What's in here

Per the changelog (note: its dates are all stamped 2024-06-03 and are not reliable — the actual work landed mid-2026):

- **ECS core** with physics, collision, and a style-as-technology trigger engine (style keywords in JSON mutate the ECS simulation and inject art-direction prompts into an asset pipeline).
- **Godot GDExtension bridge** (`pkg/godot/bridge.go`) — CGO bindings syncing deterministic Go ECS state with 3D Godot nodes; partly stubs.
- **Rule engine / scripting** — pseudo-AST parser with nested conditions, `SetFlag`/`Heal` script commands, dynamic entity state.
- **NLP parsing** via OpenAI API (`pkg/engine/nlp_parser.go`).
- **Multiplayer networking** — README previously claimed a 2026-07-25 merge, but the 2026-12-13 fleet inventory found no networking code anywhere in the tree (no net package, no networking symbols, no networking dependencies in `go.mod`; ROADMAP Phase 15 never marked Complete; HANDOFF only claims merges through Phase 14). Treat Phase 15 as not landed.

The tree still carries bot-workflow artifacts — `prompt.txt`, `done*.txt` trigger files, `.build_success` — from the automated process that built it. The Godot integration doc is the most substantive artifact here.

## Docs in this repo

`VISION.md`, `ROADMAP.md`, `TODO.md`, `HANDOFF.md`, `MEMORY.md`, `IDEAS.md`, `GODOT_INTEGRATION.md`, `CHANGELOG.md`, `AGENTS.md`.
