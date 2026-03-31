package nest

import (
	"reflect"
	"testing"
)

func TestNewNest(t *testing.T) {
	test_rooms := []*Room{
		{"0", 1, 2},
		{"1", 2, 4},
	}

	test_tunnels := make(map[string][]*Room)
	test_tunnels["l1-2"] = test_rooms

	test_ants := 8
	test_start_room := &Room{"9", 3, 8}
	test_end_room := &Room{"7", 4, 8}

	want := &Nest{
		Rooms:     test_rooms,
		Tunnels:   test_tunnels,
		Ants:      test_ants,
		StartRoom: test_start_room,
		EndRoom:   test_end_room,
	}

	got := &Nest{
		Rooms:     test_rooms,
		Tunnels:   test_tunnels,
		Ants:      test_ants,
		StartRoom: test_start_room,
		EndRoom:   test_end_room,
	}

	if !reflect.DeepEqual(want, got) {
		t.Errorf("error creating nest %v", got)
	}
}
