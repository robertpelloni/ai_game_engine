package ecs

import (
	"sync"
	"runtime"

	"fmt"
	"github.com/robertpelloni/ai_game_engine/pkg/schema"
	"math"
	"strings"
)

func (r *Registry) UpdatePhysics(dt float64) {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	r.SpatialGrid.Clear()

	numWorkers := runtime.NumCPU()
	totalEntities := len(r.HasVelocity)
	if totalEntities <= 1 {
		return
	}

	chunkSize := totalEntities / numWorkers
	if chunkSize == 0 {
		chunkSize = 1
	}

	var wg sync.WaitGroup

	// Phase 1: Update positions concurrently
	for i := 1; i < totalEntities; i += chunkSize {
		end := i + chunkSize
		if end > totalEntities {
			end = totalEntities
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				if r.HasVelocity[j] {
					// Apply Gravity
					r.Velocities[j].VX += r.GravityX * dt
					r.Velocities[j].VY += r.GravityY * dt

					// Apply Damping
					r.Velocities[j].VX *= r.Damping
					r.Velocities[j].VY *= r.Damping

					// Apply Friction (global kinetic approximation; 0 = no friction).
					// Scaled by dt so UpdatePhysics(0) stays a no-op for existing
					// collision tests; clamped so friction can only stop, never reverse.
					if r.Friction > 0 {
						if r.Friction >= 1 {
							r.Velocities[j].VX = 0
							r.Velocities[j].VY = 0
						} else {
							factor := 1 - r.Friction*dt
							if factor < 0 {
								factor = 0
							}
							r.Velocities[j].VX *= factor
							r.Velocities[j].VY *= factor
						}
					}

					if j < len(r.HasPosition) && r.HasPosition[j] {
						r.Positions[j].X += r.Velocities[j].VX * dt
						r.Positions[j].Y += r.Velocities[j].VY * dt
					}
				}
			}
		}(i, end)
	}
	wg.Wait()

	// Phase 2: Update spatial grid sequentially (grid is not thread-safe)
	for i := 1; i < len(r.HasPosition); i++ {
		if r.HasPosition[i] {
			r.SpatialGrid.Insert(Entity(i), r.Positions[i].X, r.Positions[i].Y)
		}
	}
}

func (r *Registry) UpdateBehavior() {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	numWorkers := runtime.NumCPU()
	totalEntities := len(r.HasAIBehavior)
	if totalEntities <= 1 {
		return
	}

	chunkSize := totalEntities / numWorkers
	if chunkSize == 0 {
		chunkSize = 1
	}

	var wg sync.WaitGroup

	for i := 1; i < totalEntities; i += chunkSize {
		end := i + chunkSize
		if end > totalEntities {
			end = totalEntities
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				if !r.HasAIBehavior[j] {
					continue
				}
				// Minimal dispatch: only behaviors with pinned, test-covered
				// semantics act. Unknown/empty types are deliberate no-ops so
				// a typo in JSON can never move an entity. Wander/chase/flee
				// need target + tuning data we don't have yet — queued behind
				// runnable verification, not guessed here.
				switch r.AIBehaviors[j].BehaviorType {
				case "Stop", "Idle":
					if j < len(r.HasVelocity) && r.HasVelocity[j] {
						r.Velocities[j] = Velocity{0, 0}
					}
				default:
					continue
				}
			}
		}(i, end)
	}
	wg.Wait()
}

func (r *Registry) UpdateCombat() {
	r.Mu.Lock()
	defer r.Mu.Unlock()

	numWorkers := runtime.NumCPU()
	totalEntities := len(r.HasCombatState)
	if totalEntities == 0 {
		return
	}

	chunkSize := totalEntities / numWorkers
	if chunkSize == 0 {
		chunkSize = 1
	}

	var wg sync.WaitGroup

	for i := 1; i < totalEntities; i += chunkSize {
		end := i + chunkSize
		if end > totalEntities {
			end = totalEntities
		}

		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			for j := start; j < end; j++ {
				if !r.HasCombatState[j] {
					continue
				}

				cs := &r.CombatStates[j]
				if cs.State == "Idle" {
					continue
				}

				cs.FramesLeft--
				if cs.FramesLeft <= 0 {
					switch cs.State {
					case "Startup":
						cs.State = "Active"
						cs.FramesLeft = cs.ActiveFrames
						fmt.Printf("Entity %d: Combat Active!\n", j)
					case "Active":
						cs.State = "Recovery"
						cs.FramesLeft = cs.RecoveryFrames
						fmt.Printf("Entity %d: Combat Recovery...\n", j)
					case "Recovery":
						cs.State = "Idle"
						fmt.Printf("Entity %d: Combat Idle.\n", j)
					}
				}
			}
		}(i, end)
	}
	wg.Wait()
}

func (r *Registry) UpdateCollision(rules []schema.EventAction) {
	// 1. Gather all collisions without firing callbacks
	type collisionEvent struct {
		e1, e2 Entity
	}
	var collisions []collisionEvent

	r.Mu.Lock()
	for i := 1; i < len(r.HasCollider); i++ {
		if !r.HasCollider[i] || !r.HasPosition[i] {
			continue
		}

		nearby := r.SpatialGrid.GetNearby(r.Positions[i].X, r.Positions[i].Y)

		for _, otherID := range nearby {
			j := int(otherID)
			if i >= j {
				continue
			}
			if !r.HasCollider[j] || !r.HasPosition[j] {
				continue
			}

			c1 := r.Colliders[i]
			c2 := r.Colliders[j]

			// Layer/Mask Filtering
			if (c1.Layer&c2.Mask) == 0 && (c2.Layer&c1.Mask) == 0 {
				continue
			}

			if r.checkAABB(i, j) {
				// Only resolve if NEITHER is a trigger
				if !c1.IsTrigger && !c2.IsTrigger {
					r.resolveCollision(i, j)
				}
				collisions = append(collisions, collisionEvent{Entity(i), Entity(j)})
			}
		}
	}
	r.Mu.Unlock() // Unlock BEFORE firing callbacks

	// 2. Process collisions
	for _, c := range collisions {
		r.handleCollision(c.e1, c.e2, rules)
	}
}

func (r *Registry) checkAABB(i, j int) bool {
	p1 := r.Positions[i]
	p2 := r.Positions[j]
	c1 := r.Colliders[i]
	c2 := r.Colliders[j]

	return p1.X < p2.X+c2.Width &&
		p1.X+c1.Width > p2.X &&
		p1.Y < p2.Y+c2.Height &&
		p1.Y+c1.Height > p2.Y
}

func (r *Registry) resolveCollision(i, j int) {
	c1 := r.Colliders[i]
	c2 := r.Colliders[j]

	// If both are static, do nothing
	if c1.Static && c2.Static {
		return
	}

	p1 := &r.Positions[i]
	p2 := &r.Positions[j]

	// Calculate overlap on both axes
	overlapX := math.Min(p1.X+c1.Width, p2.X+c2.Width) - math.Max(p1.X, p2.X)
	overlapY := math.Min(p1.Y+c1.Height, p2.Y+c2.Height) - math.Max(p1.Y, p2.Y)

	if overlapX < overlapY {
		// Resolve on X axis
		separation := overlapX
		if p1.X < p2.X {
			separation = -overlapX
		}
		if !c1.Static && !c2.Static {
			p1.X += separation / 2
			p2.X -= separation / 2
		} else if !c1.Static {
			p1.X += separation
		} else {
			p2.X -= separation
		}
		r.reflectVelocity(i, j, true)
	} else {
		// Resolve on Y axis
		separation := overlapY
		if p1.Y < p2.Y {
			separation = -overlapY
		}
		if !c1.Static && !c2.Static {
			p1.Y += separation / 2
			p2.Y -= separation / 2
		} else if !c1.Static {
			p1.Y += separation
		} else {
			p2.Y -= separation
		}
		r.reflectVelocity(i, j, false)
	}
}

func (r *Registry) reflectVelocity(i, j int, axisX bool) {
	c1 := r.Colliders[i]
	c2 := r.Colliders[j]

	if axisX {
		if r.HasVelocity[i] && !c1.Static {
			r.Velocities[i].VX *= -c1.Restitution
		}
		if r.HasVelocity[j] && !c2.Static {
			r.Velocities[j].VX *= -c2.Restitution
		}
	} else {
		if r.HasVelocity[i] && !c1.Static {
			r.Velocities[i].VY *= -c1.Restitution
		}
		if r.HasVelocity[j] && !c2.Static {
			r.Velocities[j].VY *= -c2.Restitution
		}
	}
}

func (r *Registry) handleCollision(e1, e2 Entity, rules []schema.EventAction) {
	if r.CollisionCallback != nil {
		r.CollisionCallback(e1, e2, rules)
	} else {
		// Fallback
		for _, rule := range rules {
			if strings.Contains(rule.Trigger, "COLLIDES_WITH") {
				if rule.Action == "Damage" {
					r.ApplyDamage(e1, 10)
					r.ApplyDamage(e2, 10)
				} else if rule.Action == "Stop" {
					r.Mu.Lock()
					if r.HasVelocity[e1] { r.Velocities[e1] = Velocity{0, 0} }
					if r.HasVelocity[e2] { r.Velocities[e2] = Velocity{0, 0} }
					r.Mu.Unlock()
				}
			}
		}
	}
}

func (r *Registry) ApplyDamage(e Entity, amount float64) {
	r.Mu.Lock()
	defer r.Mu.Unlock()
	if int(e) < len(r.HasHealth) && r.HasHealth[e] {
		r.Healths[e].Current -= amount
		fmt.Printf("Entity %d damaged. Health: %.2f/%.2f\n", e, r.Healths[e].Current, r.Healths[e].Max)
	}
}

func (r *Registry) UpdateRender() {
	r.Mu.RLock()
	defer r.Mu.RUnlock()

	for i := 1; i < len(r.HasSprite); i++ {
		if r.HasSprite[i] && r.HasPosition[i] {
			fmt.Printf("Rendering entity %d (sprite: %s) at (%.2f, %.2f)\n", i, r.Sprites[i].SpriteID, r.Positions[i].X, r.Positions[i].Y)
		}
	}
}

func (r *Registry) Raycast(x, y, dx, dy float64, maxDist float64) (Entity, float64) {
	r.Mu.RLock()
	defer r.Mu.RUnlock()

	// Normalize direction
	mag := math.Sqrt(dx*dx + dy*dy)
	if mag == 0 { return 0, 0 }
	dx /= mag
	dy /= mag

	step := r.SpatialGrid.CellSize / 2
	for dist := 0.0; dist < maxDist; dist += step {
		currX := x + dx*dist
		currY := y + dy*dist
		nearby := r.SpatialGrid.GetNearby(currX, currY)
		for _, e := range nearby {
			if !r.HasCollider[e] || !r.HasPosition[e] { continue }
			p := r.Positions[e]
			c := r.Colliders[e]
			if currX >= p.X && currX <= p.X+c.Width && currY >= p.Y && currY <= p.Y+c.Height {
				return e, dist
			}
		}
	}
	return 0, 0
}
