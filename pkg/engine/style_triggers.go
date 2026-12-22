package engine

import (
	"fmt"
	"strings"

	"github.com/robertpelloni/ai_game_engine/pkg/ecs"
)

type StyleConfig struct {
	Resolution        [2]int
	RaycastingEnabled bool
	PaletteClamping   bool
	DeferredLighting  bool
	RainEffect        bool
	FrameStateMachine bool
	GravityModifier   float64
	DampingModifier   float64
	AssetPromptSuffix string
}

func GetStyleConfig(keywords []string) StyleConfig {
	config := StyleConfig{
		Resolution:        [2]int{1920, 1080},
		GravityModifier:   1.0,
		DampingModifier:   1.0,
		AssetPromptSuffix: "",
	}

	for _, kw := range keywords {
		switch kw {
		case "Retro Raycaster":
			config.Resolution = [2]int{320, 240}
			config.RaycastingEnabled = true
			config.PaletteClamping = true
			config.AssetPromptSuffix = appendSuffix(config.AssetPromptSuffix, ", retro doom style pixel art, 32-bit")
		case "Gritty Noir":
			config.DeferredLighting = true
			config.RainEffect = true
			config.AssetPromptSuffix = appendSuffix(config.AssetPromptSuffix, ", dark gritty neo-noir detective, black and white style")
		case "Souls Combat":
			config.FrameStateMachine = true
			config.GravityModifier = 1.5 // Heavier gravity for souls-like physics
			config.DampingModifier = 0.8
		case "Cyberpunk":
			config.AssetPromptSuffix = appendSuffix(config.AssetPromptSuffix, ", neon cyberpunk high tech low life, synthwave lighting")
		}
	}

	return config
}

// appendSuffix accumulates art-direction suffixes so combined style keywords
// keep every direction instead of the last one overwriting the rest.
func appendSuffix(current, addition string) string {
	if addition == "" || strings.Contains(current, addition) {
		return current
	}
	return current + addition
}

// ApplyStyle applies global configuration from the StyleConfig directly into the ECS Registry.
// Gravity derives from the unstyled base every call, so repeated applications
// (e.g. schema hot-reloads) produce the same result instead of compounding
// the modifier the way the old in-place multiply did.
func ApplyStyle(reg *ecs.Registry, config StyleConfig) {
	fmt.Printf("Applying Style Config: %+v\n", config)

	reg.Mu.Lock()
	defer reg.Mu.Unlock()

	// First direct application snapshots live gravity as the base, so older
	// callers that set Gravity without PatchRegistry keep working and stay
	// idempotent on repeat calls.
	if reg.BaseGravityX == 0 && reg.BaseGravityY == 0 &&
		(reg.GravityX != 0 || reg.GravityY != 0) {
		reg.BaseGravityX = reg.GravityX
		reg.BaseGravityY = reg.GravityY
	}

	// Apply modifiers to ECS global state
	reg.GravityX = reg.BaseGravityX
	reg.GravityY = reg.BaseGravityY * config.GravityModifier
	reg.Damping = 1.0 // Reset to default before multiplier
	reg.Damping *= config.DampingModifier
}
