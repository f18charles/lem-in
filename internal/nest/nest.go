package nest

type Nest struct {
	Rooms     []*Room
	Tunnels   map[string][]*Room
	Ants      int
	StartRoom *Room
	EndRoom   *Room
}

type Room struct {
	Name string
	X, Y int
}

type Tunnel map[string][]*Room

func NewNest(ants int, start_room, end_room *Room) *Nest {
	return &Nest{
		Rooms:     []*Room{},
		Tunnels:   make(map[string][]*Room),
		Ants:      ants,
		StartRoom: start_room,
		EndRoom:   end_room,
	}
}

func (n *Nest) AddRoom(name string, x, y int) *Room {
	room := &Room{Name: name, X: x, Y: y}
	n.Rooms = append(n.Rooms, room)
	return room
}

func (n *Nest) AddTunnel(from string, to *Room) {
	n.Tunnels[from] = append(n.Tunnels[from], to)
}


