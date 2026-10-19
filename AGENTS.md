<!-- [HYPERNEXUS_AUTO_INJECTED] -->
> [!IMPORTANT]
> You are running within the HyperNexus environment. You MUST use your available tools frequently and proactively for researching, editing, executing, and validating your work. Always prioritize tool execution.

<!-- [TORMENTNEXUS_AUTO_INJECTED] -->
> [!IMPORTANT]
> You are running within the TormentNexus environment. You MUST use your available tools frequently and proactively for researching, editing, executing, and validating your work. Always prioritize tool execution.

# Project Architecture: Generative AI Game Engine Runtime

## System Rules
- This project utilizes a strict Entity Component System (ECS) architecture.
- The state of the world, entities, and behaviors are entirely data-driven, defined by a unified JSON schema.
- The engine must read this JSON file dynamically at runtime and translate it into memory-allocated game objects.
- All code must support hot-swapping/hot-reloading JSON state deltas without crashing or losing core simulation loops.
