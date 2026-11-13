# ai_game_engine

A game engine written in **Go** with AI-driven tooling and a **Godot integration** (`GODOT_INTEGRATION.md`) — one of Robert Pelloni's engine experiments alongside the bob's game engines (C++, Java, TypeScript).

## Status

**Early-stage experiment, parked.** Version 0.3.0. Last substantive work: 2026-07-25 (multiplayer networking merge; Godot CGO bridge merged 2026-07-02). Last commit: 2026-10-22 (README rewrite). Not a usable engine release.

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
- **Multiplayer networking** (merged 2026-07-25).

The tree still carries bot-workflow artifacts — `prompt.txt`, `done*.txt` trigger files, `.build_success` — from the automated process that built it. The Godot integration doc is the most substantive artifact here.

## Docs in this repo

`VISION.md`, `ROADMAP.md`, `TODO.md`, `HANDOFF.md`, `MEMORY.md`, `IDEAS.md`, `GODOT_INTEGRATION.md`, `CHANGELOG.md`, `AGENTS.md`.
