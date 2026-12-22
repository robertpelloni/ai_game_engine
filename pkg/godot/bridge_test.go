package godot

import "testing"

func TestBridgeInitialization(t *testing.T) {
	Bridge.Initialize()

	Bridge.mu.RLock()
	if !Bridge.isActive {
		t.Error("Bridge should be active after initialization")
	}
	Bridge.mu.RUnlock()

	Bridge.SyncEntity("player", 1, 10.5, 20.0)

	Bridge.mu.RLock()
	if Bridge.nodeRegistry["player"] != 1 {
		t.Error("Entity was not synced to the registry correctly")
	}
	Bridge.mu.RUnlock()

	Bridge.Shutdown()

	Bridge.mu.RLock()
	if Bridge.isActive {
		t.Error("Bridge should be inactive after shutdown")
	}
	Bridge.mu.RUnlock()
}

func TestBridgeDestroyEntity(t *testing.T) {
	Bridge.Initialize()
	Bridge.SyncEntity("player", 1, 0, 0)
	Bridge.SyncEntity("enemy", 2, 5, 5)

	if !Bridge.DestroyEntity("enemy") {
		t.Error("DestroyEntity should return true for a known id")
	}

	Bridge.mu.RLock()
	if _, ok := Bridge.nodeRegistry["enemy"]; ok {
		t.Error("enemy should be removed from the registry")
	}
	if Bridge.nodeRegistry["player"] != 1 {
		t.Error("player should survive a sibling destroy")
	}
	Bridge.mu.RUnlock()

	if Bridge.DestroyEntity("missing") {
		t.Error("DestroyEntity should return false for an unknown id")
	}

	Bridge.Shutdown()
}
