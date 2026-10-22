# ai_game_engine

A game engine written in **Go** with AI-driven tooling and a **Godot integration** (`GODOT_INTEGRATION.md`) — one of Robert Pelloni's engine experiments alongside the bob's game engines (C++, Java, TypeScript).

## Layout

```
main.go          Entry point
pkg/             Engine packages
third_party/     Vendored dependencies
go.mod / go.sum  Module definition
```

Project docs: `VISION.md`, `ROADMAP.md`, `TODO.md`, `DEPLOY.md`.

## Status

Early-stage experiment (the tree still carries bot-workflow artifacts — `prompt.txt`, `done*.txt` trigger files — from the automated process that built it). Not a usable engine release; the Godot integration doc is the most substantive artifact here.
