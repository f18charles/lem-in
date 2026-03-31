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
