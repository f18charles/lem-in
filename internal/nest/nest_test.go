package nest

import (
	"testing"
)

// --- NewNest ---

func TestNewNest_InitializesFields(t *testing.T) {
	start := &Room{Name: "start", X: 0, Y: 0}
	end := &Room{Name: "end", X: 10, Y: 10}
	n := NewNest(5, start, end)

	if n.Ants != 5 {
		t.Errorf("expected Ants=5, got %d", n.Ants)
	}
	if n.StartRoom != start {
		t.Errorf("expected StartRoom to be set")
	}
	if n.EndRoom != end {
		t.Errorf("expected EndRoom to be set")
	}
	if n.Rooms == nil {
		t.Error("expected Rooms to be initialized, got nil")
	}
	if n.Tunnels == nil {
		t.Error("expected Tunnels to be initialized, got nil")
	}
}

func TestNewNest_NilStartAndEnd(t *testing.T) {
	n := NewNest(1, nil, nil)
	if n.StartRoom != nil {
		t.Errorf("expected StartRoom=nil, got %v", n.StartRoom)
	}
	if n.EndRoom != nil {
		t.Errorf("expected EndRoom=nil, got %v", n.EndRoom)
	}
}

func TestNewNest_EmptyRoomsAndTunnels(t *testing.T) {
	n := NewNest(3, nil, nil)
	if len(n.Rooms) != 0 {
		t.Errorf("expected 0 rooms, got %d", len(n.Rooms))
	}
	if len(n.Tunnels) != 0 {
		t.Errorf("expected 0 tunnels, got %d", len(n.Tunnels))
	}
}

// --- AddRoom ---

func TestAddRoom_ReturnsCorrectRoom(t *testing.T) {
	n := NewNest(1, nil, nil)
	r := n.AddRoom("A", 3, 7)

	if r.Name != "A" {
		t.Errorf("expected Name=A, got %s", r.Name)
	}
	if r.X != 3 || r.Y != 7 {
		t.Errorf("expected X=3 Y=7, got X=%d Y=%d", r.X, r.Y)
	}
}

func TestAddRoom_AppendsToRooms(t *testing.T) {
	n := NewNest(1, nil, nil)
	n.AddRoom("A", 0, 0)
	n.AddRoom("B", 1, 1)
	n.AddRoom("C", 2, 2)

	if len(n.Rooms) != 3 {
		t.Errorf("expected 3 rooms, got %d", len(n.Rooms))
	}
	if n.Rooms[0].Name != "A" || n.Rooms[1].Name != "B" || n.Rooms[2].Name != "C" {
		t.Error("rooms not appended in order")
	}
}

func TestAddRoom_NegativeCoordinates(t *testing.T) {
	n := NewNest(1, nil, nil)
	r := n.AddRoom("X", -5, -10)
	if r.X != -5 || r.Y != -10 {
		t.Errorf("expected X=-5 Y=-10, got X=%d Y=%d", r.X, r.Y)
	}
}

func TestAddRoom_ZeroCoordinates(t *testing.T) {
	n := NewNest(1, nil, nil)
	r := n.AddRoom("origin", 0, 0)
	if r.X != 0 || r.Y != 0 {
		t.Errorf("expected X=0 Y=0, got X=%d Y=%d", r.X, r.Y)
	}
}

// --- AddTunnel ---

func TestAddTunnel_AddsConnection(t *testing.T) {
	n := NewNest(1, nil, nil)
	a := n.AddRoom("A", 0, 0)
	b := n.AddRoom("B", 1, 0)

	n.AddTunnel("A", b)

	neighbors := n.Tunnels["A"]
	if len(neighbors) != 1 {
		t.Fatalf("expected 1 neighbor for A, got %d", len(neighbors))
	}
	if neighbors[0] != b {
		t.Errorf("expected neighbor to be room B")
	}
	_ = a
}

func TestAddTunnel_MultipleNeighbors(t *testing.T) {
	n := NewNest(1, nil, nil)
	n.AddRoom("A", 0, 0)
	b := n.AddRoom("B", 1, 0)
	c := n.AddRoom("C", 2, 0)
	d := n.AddRoom("D", 3, 0)

	n.AddTunnel("A", b)
	n.AddTunnel("A", c)
	n.AddTunnel("A", d)

	if len(n.Tunnels["A"]) != 3 {
		t.Errorf("expected 3 neighbors for A, got %d", len(n.Tunnels["A"]))
	}
}

func TestAddTunnel_IndependentDirections(t *testing.T) {
	n := NewNest(1, nil, nil)
	n.AddRoom("A", 0, 0)
	b := n.AddRoom("B", 1, 0)
	a := n.Rooms[0]

	// Manually add bidirectional (as parser does)
	n.AddTunnel("A", b)
	n.AddTunnel("B", a)

	if len(n.Tunnels["A"]) != 1 {
		t.Errorf("A should have 1 neighbor, got %d", len(n.Tunnels["A"]))
	}
	if len(n.Tunnels["B"]) != 1 {
		t.Errorf("B should have 1 neighbor, got %d", len(n.Tunnels["B"]))
	}
}

func TestAddTunnel_UnknownFromKeyCreatesEntry(t *testing.T) {
	n := NewNest(1, nil, nil)
	b := n.AddRoom("B", 1, 0)

	// AddTunnel doesn't validate that "from" exists in Rooms — it just uses the map key
	n.AddTunnel("ghost", b)
	if len(n.Tunnels["ghost"]) != 1 {
		t.Errorf("expected tunnel entry for ghost key")
	}
}

// --- Room struct ---

func TestRoom_FieldsStoredCorrectly(t *testing.T) {
	r := &Room{Name: "hall", X: 4, Y: 9}
	if r.Name != "hall" || r.X != 4 || r.Y != 9 {
		t.Errorf("room fields not stored correctly: %+v", r)
	}
}
