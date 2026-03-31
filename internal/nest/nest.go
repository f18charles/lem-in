package nest

type Nest struct {
	Rooms     []Room
	Tunnels   Tunnels
	Ants      int
	StartRoom *Room
	EndRoom   *Room
}

type Room struct {
	Name string
	X    int
	Y    int
}

type Tunnels map[string][]Room

func NewNest(rooms []Room, tunnels Tunnels, ants int, start_room, end_room *Room) *Nest {
	return &Nest{rooms, tunnels, ants, start_room, end_room}
}
 
func AddRoom(name string, x, y int) *Room {
	return &Room{name, x, y}
}

func AddTunnel(id string, rooms []Room, t Tunnels) map[string][]Room {
	t[id] = rooms
	return t
}
