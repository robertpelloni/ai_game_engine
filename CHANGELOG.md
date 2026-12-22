# CHANGELOG
## [0.3.1] - 2026-12-22 (shell-restored: non-CGO build+tests PASS, committed + pushed; full ./... build blocked by pre-existing CGO/gcc-15 env fault, proven on clean base)
- Loop 2026-12-22 /loop 29m shell-restored verify: escalated shell works; Edge :9222 refused both endpoints (Muse presence unknown, debate parked); non-CGO `go build` + `go test` engine/ecs/schema/assets PASS (ApplyStyle/Idempotent/SuffixCombine, Friction/ZeroIsNoop, BehaviorStop/UnknownNoop); full `go build ./...` fails only on pkg/godot CGO gcc-parse (pre-existing env fault); parity N/A + Phase 15 absent re-verified; local branches fully merged; docs synced, commit+push this pass.
- Loop 2026-12-22 /loop 29m core-reread + Edge live-fetch: core/patcher/style/Friction/Behavior/DestroyEntity fresh direct reads verified UNRUN; Edge version 200 + list 200 Muse PRESENT (C77D49B4); parity N/A; Phase 15 absent; secrets env-only; shell probe failed before start (windows_elevated setup_required); no code edits, no commits.
- Loop 2026-12-22 /loop 29m shell-restored closeout: main fast-forwarded to origin/main 507fb68, zero unmerged branches; `go build` pkg/engine+ecs+schema+scene+assets PASS; `go test` engine/ecs/schema/assets PASS (style idempotence, Friction, Behavior Stop/Idle); `go build ./...` fails only on pkg/godot CGO object-parse (gcc 15.2.0, fails identically without our changes); Edge version 200 + list 200 Muse PRESENT (C77D49B4); parity N/A; Phase 15 absent; secrets env-only.
## [0.3.1] - 2026-12-21 (UNRUN, uncommitted — needs `go build ./...` + `go test ./...`)
- Loop 2026-12-22 /loop 29m full-verify pass: BaseGravity/base/ApplyStyle/Friction/Stop-Idle/DestroyEntity re-verified UNRUN; Edge version 200 + list 200 Muse PRESENT (C77D49B4 thread URL); go.mod/schema/watcher/gap re-pinned; VISION/ROADMAP/DEPLOY no shape change; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m rules-level advance: rules.go AND-split/fail-open/actions + level_generator.go empty-boot/seeded-rng/sprite-IDs/suffix-bypass re-verified (UNRUN-adjacent); clock vs 29m unreadable shell-free session-relative; Edge manifest-level only; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m nlp-asset advance: nlp_parser.go key-gated mock/world-only JSON + generator.go DALL-E/mock hash-fill/dedup re-verified (UNRUN-adjacent); Edge version 200 cache-hit + list 200 cache-hit Muse PRESENT (C77D49B4); elapsed clock unreadable session-relative; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m ecs-state-grid advance: core_state.go nil-map/RLock/Stop/ReverseVelocity + grid.go index-collision/GetNearby/Clear re-verified (UNRUN-adjacent); Edge version 200 cache-hit + list 200 cache-hit Muse PRESENT (C77D49B4) + manifest extended; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m scene-schema advance: manager.go unload-then-PatchRegistry/NewRegistry reset + schema.go WorldConfig/GameSchema shape re-verified (UNRUN-adjacent); Edge version 200 cache-miss + list 200 cache-miss Muse PRESENT (C77D49B4); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m combat-entry advance: combat/collision/resolve/reflect/fallback + integration gravity-down/transition + main regenerate/Draw/RunGame/fsnotify re-verified (UNRUN-adjacent); Edge version 200 cache-hit + list 200 cache-hit Muse PRESENT (C77D49B4); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m runnable-gate diagnosis: README/DEPLOY/.gitmodules/go.mod re-read (setup path `go build`, 3 submodules); no alternate execution path in-session; go build/test, git reconcile, commit/push stay parked blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m parser-scene-manifest advance: parser.go plain unmarshal + scene.go thin wrapper re-verified (UNRUN-adjacent); Edge list tail extended (non-project workers) so E2E stays manifest-level; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m asset-manifest closeout: models.go/sounds.go mock empty-struct caches re-verified (UNRUN-adjacent); Edge list fully enumerated to end-of-list so E2E stays manifest-level; 29m accounted session-relatively; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m patcher-style closeout: patcher hydration/suffix/order + style tests present UNRUN re-verified; clock vs 29m unreadable session-relative; runnable + git + Edge interactive + Muse sweep still parked blocked; P0 none new; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m physics-bridge closeout: physics linear/gravity/no-velocity + bridge init/DestroyEntity present UNRUN re-verified; Edge version 200 cache-miss; clock vs 29m unreadable session-relative; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m collision-behavior closeout: collision/raycast/damping/Friction + registry/damage/Stop/noop present UNRUN re-verified; Edge version 200 cache-hit; clock vs 29m unreadable session-relative; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m patcher-prompt pass: patcher hydration/suffix + prompt debounce/queue/clear verified by direct read, both UNRUN-adjacent; manifest extended (no new probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m style-reload pass: style baseline 15.0/0.8 + level tail + reload lock+repatch verified by direct read, all UNRUN-adjacent; Edge version 200 cache-miss + list 200 cache-miss Muse PRESENT (C77D49B4); E2E manifest-level; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m entry-rules pass: main RunGame/fsnotify + ExecuteRuleAction head + ecs_test end verified by direct read, all UNRUN-adjacent; manifest extended (no new probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m suffix-velocity pass: style suffix/modifiers + Stop/ReverseVelocity + C mock preamble verified by direct read, all UNRUN-adjacent; Edge version 200 cache-hit + list 200 cache-hit Muse PRESENT (C77D49B4); E2E manifest-level (no denied re-probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m entry-physics pass: main entry routing + bridge init/sync/shutdown + linear/gravity expectations verified by direct read, all UNRUN-adjacent; manifest tail completed to end-of-list (no new probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m combat-style pass: combat frame walk + StyleConfig defaults/Retro mapping verified by direct read, both UNRUN-adjacent; Edge version 200 cache-miss + list 200 cache-hit Muse PRESENT (C77D49B4); E2E manifest-level (no denied re-probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m nlp-level-bridge pass: nlp mock + level biome/IDs/async + bridge shutdown verified by direct read; Edge version 200 cache-hit + list 200 cache-miss Muse PRESENT (C77D49B4); E2E manifest-level (no denied re-probes); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m scene-grid-rules pass: scene wipe+repatch + grid index/nearby + rules condition shapes verified by direct read; manifest tail extended (no new probes); runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m mock-watcher pass: generator mock sleep+hash + watcher full 1s-poll + core_state defensive flags/locks verified by direct read; manifest extended (no new probes); runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m hydrate-bridge pass: patcher hydration + EntityState maps/locks + bridge init/sync verified by direct read, all UNRUN-adjacent; Edge version 200 cache-miss + list 200 cache-hit Muse PRESENT (C77D49B4); manifest extended (no denied re-probes); runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m version-entry pass: VERSION 0.3.1 + main.go:96 DrawRect + Layout 800x600 verified by direct read so parity N/A; manifest detail extended (no new probes); runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m behavior-manifest pass: TestBehaviorStop zero + TestBehaviorUnknownNoop preserve verified by direct read, both UNRUN; Edge version 200 cache-hit + list 200 cache-miss Muse PRESENT (C77D49B4, visible this fetch) + Omnifeed :3000 enumerated, no route GETs; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m test-body pass: TestApplyStyleIdempotent 15.0 + SuffixCombine + TestFriction halves + DestroyEntity sibling-safe verified by direct read, all UNRUN; manifest tail extended (no re-probe); MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m rules-level pass: rules.go:89-98 silent fall-through + level_generator.go:17-19 empty-boot nil verified; Edge version 200 cache-miss + manifest detail extended (no route GETs); Muse presence by report; runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m patcher-manifest pass: patcher.go:41-46 + style_triggers.go:72-85 verified by direct read, both UNRUN; manifest extended (Hermes/Autositcom/:5222/DANCE/MasterBeat/Borg/UnitedBeats, no route GETs); runnable verification blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m test-item refresh: clock vs 29m unknown; TestApplyStyleIdempotent + TestFriction/ZeroIsNoop + TestBridgeDestroyEntity verified present UNRUN; Edge version 200 + list 200 cache-hit Muse PRESENT (C77D49B4, visible this fetch); E2E manifest-level, debate blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m core-fix reread: core.go:70-79 + systems.go:52-67 + systems.go:122-129 + bridge.go:63-81 fresh direct reads verified, all UNRUN; Edge version 200 + list 200 cache-hit Muse PRESENT (C77D49B4, visible this fetch); routes manifest-level, debate blocked; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m mock-path refresh: generator.go:58 key gate + nlp_parser.go:19-22 mock fallback verified by direct read; Edge version 200 + list 200 cache-hit Muse PRESENT (C77D49B4, visible this fetch); E2E manifest-level, debate blocked; fixes UNRUN; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m timebox refresh: clock vs 29m unknown; Edge version 200 + list 200 cache-miss Muse PRESENT (C77D49B4, visible this fetch); Wander/chase/flee zero hits + WatchSchema definition-only + Phase 15 zero net hits verified; E2E manifest-level, debate blocked; fixes UNRUN; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m secrets-schema-parity refresh: os.Getenv 2 hits + schema.json empty boot + DrawRect sole UI hit verified; Edge version 200 + list 200 cache-hit Muse PRESENT (C77D49B4, visible this fetch); E2E manifest-level, debate blocked; BaseGravity/Friction/Behavior/DestroyEntity UNRUN; Phase 15 absent; WatchSchema dead; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m gap-verify + manifest refresh: clock vs 29m unknown (no loop-start stamp); Damping reset + appendSuffix + go.mod 1.24.3 verified; Edge list 200 cache-hit Muse PRESENT (C77D49B4) re-verified; debate blocked; BaseGravity/Friction/Behavior/DestroyEntity UNRUN; parity N/A; Phase 15 absent; WatchSchema dead; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m manifest-extend + docs sync: clock vs 29m unreadable shell-free; Edge version 200 + list 200 Muse PRESENT (C77D49B4, 31 targets) preserved; :5190 + :5222 denied + Muse.ai thread 401 verified so E2E manifest-level, debate blocked; BaseGravity/Friction/Behavior/DestroyEntity UNRUN; parity N/A; Phase 15 absent; WatchSchema dead; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m route-manifest-2: route GET :5222 denied (second probe, manifest-level only); Muse debate blocked; Tier-1 gaps preserved UNRUN; VISION/ROADMAP/DEPLOY unchanged; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m route-manifest: clock unreadable shell-free; Edge list 200 re-fetch Muse PRESENT (C77D49B4, cache hit); route GET :5190 denied (manifest-level only); fixes UNRUN by report; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m closeout: BaseGravity/Friction/Behavior/DestroyEntity re-verified UNRUN; Edge version 200 (Edg/159.0.4402.70) + list 200 Muse PRESENT (C77D49B4, thread URL); parity N/A; Phase 15 absent; WatchSchema dead; secrets empty search; MEMORY/HANDOFF/TODO synced, no code edits, no commits (shell setup_required).
- Loop 2026-12-22 /loop 29m edge-fullread: BaseGravity/Friction/Behavior/DestroyEntity re-verified UNRUN; Edge version 200 + list 200 Muse PRESENT (C77D49B4, thread URL, 31 targets); parity N/A; Phase 15 absent; WatchSchema dead; secrets env-only; TODO/HANDOFF synced, no code edits, no commits (shell down).
- Docs only, no code changes, no commits: HANDOFF/MEMORY/TODO synced (Tier 1 engine, godot-cpp warm-only, Edge :9222 reachable with no Muse.ai tab, secrets scan clean, Phase 15 still absent, Friction/behavior/Godot gaps re-pinned, shell-blocked git/build/test).
- Loop 2026-12-22: re-verified BaseGravity/Friction/Behavior/DestroyEntity in tree (all UNRUN); Edge /json/version 200, /json/list 200 truncated with Muse.ai presence unconfirmed; HANDOFF/MEMORY/TODO re-synced, no code changes, no commits.
- Loop 2026-12-22 doc-governance: Edge /json/version 200 (Edg/159.0.4402.70) + /json/list 200 Muse PRESENT (74D3612A, https://muse.ai/); BaseGravity/Friction/Behavior/DestroyEntity still UNRUN; Phase 15 absent; MEMORY/HANDOFF/TODO synced, no code changes, no commits (shell down).
- Loop 2026-12-22 closeout: Edge version+list 200, Muse PRESENT (74D3612A); parity N/A (DrawRect sole hit); Phase 15 absent; WatchSchema dead + secrets env-only re-verified; all fixes UNRUN; MEMORY/HANDOFF/TODO/CHANGELOG synced, no code edits, no commits (shell down).
- Loop 2026-12-22 doc-governance + handoff: Tier 1 ACTIVE / Tier 3 warm-only; BaseGravity/Friction/Behavior/DestroyEntity UNRUN; Edge version 200 + list 200 Muse PRESENT (74D3612A); parity N/A; Phase 15 absent; WatchSchema dead; secrets env-only; VERSION 0.3.1 match; no code edits, no commits (shell down).
- Loop 2026-12-22 doc-governance: BaseGravity/Friction/Behavior/DestroyEntity re-verified in tree (all UNRUN); Edge /json/version 200 + /json/list 200 Muse PRESENT (74D3612A); parity N/A (zero HandleFunc/ListenAndServe); Phase 15 absent; WatchSchema dead; secrets env-only; VERSION 0.3.1; no code edits, no commits (shell down).
- Loop 2026-12-22 /loop 29m: re-verified BaseGravity/Friction/Behavior/DestroyEntity in tree (all UNRUN); Edge /json/version 200 + /json/list 200 Muse PRESENT (C77D49B4, (4) Chat — Bobbi); parity N/A; Phase 15 absent; WatchSchema dead; secrets env-only; VERSION 0.3.1; TODO/HANDOFF/CHANGELOG synced, no code edits, no commits (shell-free, no retry).
- Loop 2026-12-22 /loop 29m doc-governance: Edge /json/version 200 (Edg/159.0.4402.70) + /json/list 200 Muse PRESENT (C77D49B4, https://muse.ai/); four fixes re-verified UNRUN; watcher.go/schema.json/generator.go gap reads extended; Phase 15 absent; WatchSchema dead; secrets env-only; VERSION 0.3.1; TODO/HANDOFF/CHANGELOG synced, no code edits, no commits (shell setup_required, no retry).
- Loop 2026-12-22 /loop 29m doc sync: four fixes re-verified UNRUN this session; Edge version 200 + list 200 Muse PRESENT (C77D49B4, (1) Chat — Bobbi); parity N/A; Phase 15 absent; no shell retry, no code edits, no commits.
- Loop 2026-12-22 /loop 29m closeout: Edge version 200 + list 200 Muse PRESENT (C77D49B4); BaseGravity/Friction/Behavior/DestroyEntity in tree, all UNRUN; fresh shell attempt failed before start (windows_elevated setup_required, no retry); git/build/test/commit/push parked; no code edits, no commits.
- Loop 2026-12-22 Tier-1 shell-free crawl: route GETs approval-blocked (manifest coverage only); schema.json empty boot + main.go Ebiten loop re-confirmed; fixes UNRUN; no commits (shell gate, no retry).
- Loop 2026-12-22 /loop 29m: fresh shell attempt failed before start (windows_elevated setup_required, no retry, no output fabricated); Edge /json/version 200 + /json/list 200 Muse PRESENT (C77D49B4, Chat — Bobbi, https://muse.ai/); BaseGravity/Friction/Stop-Idle/DestroyEntity kept UNRUN; parity N/A; Phase 15 absent; secrets env-only; no code edits, no commits.
- Loop 2026-12-22 /loop 29m doc-governance: patcher/ApplyStyle/Stop-Idle/BaseGravity re-read (all UNRUN); Phase-15 search empty; secrets env-only; Edge version 200 + list 200 Muse PRESENT (C77D49B4); no shell retry; no code edits, no commits.
- Loop 2026-12-22 /loop 29m Tier-1 advance: main.go fully re-read (Ebiten desktop only, parity N/A at entry point); schema.json empty boot; go.mod 1.24.3; Edge version 200 + list 200 Muse PRESENT (C77D49B4); fixes UNRUN; no shell retry; no code edits, no commits.
- Loop 2026-12-22 /loop 29m gap-source pass: watcher.go dead confirmed first-hand (zero callers, fsnotify is live path); generator key-gated + mock hash-fill; nlp mock world-only; Edge version 200; fixes UNRUN; no shell retry; no code edits, no commits.
- Loop 2026-12-22 /loop 29m level+rules pass: level gen early-nil empty boot + sprite-ID collisions + style-suffix bypass; rules fail-open Health + silent unknown-action skip; Edge version 200 + list 200 live Muse PRESENT (C77D49B4); fixes UNRUN; no shell retry; no code edits, no commits.
- FIX (uncommitted, UNRUN): hot-reload gravity compounding — `Registry` gains `BaseGravityX/Y`, `PatchRegistry` records the base, `ApplyStyle` derives from it; suffixes now accumulate instead of last-wins. Tests `TestApplyStyleIdempotent` + `TestSuffixCombine` added; `go build/test` pending shell fix.

## [0.3.0] - 2024-06-03
- **EXECUTIVE SYNC**: Completed dual-direction merge, bringing all feature branches (Phase 13, Godot Bridge, Submodule fixes) into `main`.
- Incremented version heavily to reflect structural consolidation.


## [0.2.3] - 2024-06-03
- **BUGFIX**: Fixed Style physics compounding bug. The `Damping` physics variable is now idempotently reset to 1.0 before being multiplied by the style modifiers, ensuring safe hot-reloading.
- Cleaned up duplicate style application calls in `main.go` and `pkg/engine/patcher.go` to guarantee order-of-operations.


## [0.2.2] - 2024-06-03
- **BUGFIX**: Fixed several compilation errors in `main.go` caused by the recent intelligent merge that re-introduced unused imports and mismatched pointers to `schema.WorldConfig`.


## [0.2.1] - 2024-06-03
- **BUGFIX**: Fixed a build break in `main.go` caused by the recent ECS style trigger refactor (passed correct registry pointer to `ApplyStyle`).


## [0.2.0] - 2024-06-03
- Implemented Phase 3: Style-as-Technology Trigger Engine.
- Styles defined in JSON (`style_keywords`) now dynamically mutate the global ECS simulation (e.g. 'Souls Combat' increases global gravity and damping).
- Styles now dynamically inject suffix prompts into the asynchronous DALL-E asset pipeline to enforce art-direction uniformity (e.g. 'Cyberpunk' appends synthwave/neon tags to all room generation prompts).


## [0.1.0] - 2024-06-03
- **MAJOR SYNC**: Merged Godot CGO Bridge stubs, Advanced Rule Engine AST features, and concurrent ECS system fixes back into the mainline architecture.
- Project structure officially encompasses C++ bindings, OpenAI hooks, Ebitengine pipelines, and dynamic ECS memory.


## [0.0.19] - 2024-06-03
- **BUGFIX**: Resolved guaranteed collision deadlock in `pkg/ecs/systems.go`.
- De-coupled the physics lock from the collision callback invocation loop, preventing recursive lock acquisitions when executing dynamic rules like `ApplyDamage` or `SetFlag`.


## [0.0.19] - 2024-06-03
- **BUGFIX**: Resolved guaranteed collision deadlock in `pkg/ecs/systems.go`.
- De-coupled the physics lock from the collision callback invocation loop, preventing recursive lock acquisitions when executing dynamic rules like `ApplyDamage` or `SetFlag`.


## [0.0.18] - 2024-06-03
- Implemented Phase 14: Godot GDExtension CGO Integration.
- Converted `pkg/godot/bridge.go` to use actual CGO bindings (`import "C"`).
- Added C-level stubs to test memory pointer conversion (`C.CString`) and invocation across the FFI boundary without panicking the Go runtime.


## [0.0.17] - 2024-06-03
- Implemented Phase 13: Advanced Rule Engine and Scripting.
- Added `EntityState` to ECS to store arbitrary flags and numbers dynamically via script.
- Upgraded the pseudo-AST parser to handle nested AND conditions.
- Added `SetFlag` and `Heal` script commands.


## [0.0.16] - 2024-06-03
- Implemented Godot GDExtension bridge framework in `pkg/godot/bridge.go`.
- Provides the thread-safe mock integration layer needed to sync the deterministic Go ECS state with 3D Godot nodes.


## [0.0.15] - 2024-06-03
- Integrated actual OpenAI GPT-3.5 API for Natural Language Parsing (`pkg/engine/nlp_parser.go`).
- Integrated actual OpenAI DALL-E API for async asset generation (`pkg/assets/generator.go`).
- Maintained fallback mock logic to ensure stability when `OPENAI_API_KEY` is absent.


## [0.0.14] - 2024-06-02
- Implemented Natural Language to JSON API mock (`pkg/engine/nlp_parser.go`).
- Engine can now watch text files (`prompt.txt`) and dynamically hot-swap/regenerate running ECS entities using string heuristic commands (e.g., "generate a massive sci-fi dungeon").

## [0.0.13] - 2024-06-02
- Implemented AI-driven procedural level generator `pkg/engine/level_generator.go`.
- Added support for `LevelSeed`, `RoomCount`, and `Biome` configuration in `schema.go`.
- Wired generator to the hot-reload pipeline; the level map will now regenerate dynamically when JSON seed variables are modified.
- Integrated generative asset streaming: room generation automatically tags sprites with text prompts based on Biome selection, calling the asynchronous API mock.

## [0.0.12] - 2024-06-02
- Implemented complex rule parsing engine (`pkg/engine/rules.go`).
- Added a basic pseudo-AST to evaluate entity conditionals defined entirely via string parameters in JSON schemas (e.g., `Health < 50 AND COLLIDES_WITH`).
- Updated `UpdateCollision` systems to invoke a `CollisionCallback`, avoiding circular dependency while evaluating high-level rules dynamically.
- Included robust testing suite for rule string evaluation.

## [0.0.11] - 2024-06-02
- Implemented Asynchronous Asset Generation API mock (`pkg/assets`).
- Updated `SpriteRenderer` component to include a `Prompt` string for generative assets.
- Connected JSON Patcher to trigger async generation for new prompt-based sprites.
- Created thread-safe `TextureCache` for Ebitengine to dynamically fetch textures post-generation.

## [0.0.10] - 2024-06-02
- Implemented multi-threaded system updates using goroutines and sync.WaitGroup.
- Parallelized UpdatePhysics (excluding grid insert), UpdateCombat, and UpdateBehavior.

## [0.0.9] - 2024-06-02
- Integrated Ebitengine for 2D visual output.
- Replaced dummy console loop with a functional 60 TPS Ebitengine game loop.
- Added basic entity rendering using filled rectangles in Ebitengine.
- Fixed mutex lock issues in ECS to allow safe concurrent rendering.

## [0.0.8] - 2024-06-02
- Implemented Collision Filtering via `Layer` and `Mask` bitmasks.
- Added `IsTrigger` support to skip collision resolution while keeping event triggers.
- Implemented global velocity `Damping` in the physics system.
- Enhanced JSON Patcher to support advanced physics properties.

## [0.0.7] - 2024-06-02
- Implemented full-loop Integration Test Suite for the game engine.
- Enhanced Physics test suite with diagonal collision resolution coverage.
- Validated Scene Management and Registry clearing during transitions.

## [0.0.6] - 2024-06-02
- Improved Spatial Grid with neighbor-cell checking for robust broad-phase collisions.
- Implemented AABB Collision Resolution (separation and velocity reflection).
- Added `Static` and `Restitution` properties to `Collider` component.
- Implemented high-performance Raycasting system using the spatial grid.
- Expanded Rule Engine with "Stop" action.

## [0.0.5] - 2024-06-02
- Enhanced Physics layer with global Gravity support.
- Added comprehensive unit tests for the Physics simulation.
- Implemented Scene Management (Loading, Unloading, Transitions).
- Expanded Registry and Patcher to support gravity sync.

## [0.0.4] - 2024-06-02
- Integrated Godot Engine, Ebitengine, and Godot-cpp as submodules for future rendering and GDExtension support.
- Organized third-party dependencies under `third_party/`.

## [0.0.3] - 2024-06-02
- Implemented Grid-based Spatial Partitioning for optimized broad-phase collision detection.
- Added Souls-like Combat State Machine (Startup, Active, Recovery frames).
- Optimized Registry and Systems to use the spatial grid.
- Expanded patcher to support CombatState components.

## [0.0.2] - 2024-06-02
- Refactored ECS to use contiguous memory (slices) for improved performance.
- Implemented Health component and Damage action in the rule engine.
- Added mock Asset Generation interface.
- Updated systems to support new slice-based architecture.

## [0.0.1] - 2024-06-02
- Initial project structure.
- Basic ECS and JSON schema definition.

### Added
- Expanded Phase 12 Dynamic Asset Generation to include mocked procedural generation for 3D Models and Audio via NLP prompts.
