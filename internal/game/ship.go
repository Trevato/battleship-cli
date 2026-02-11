package game

// Coord represents a position on the board.
type Coord struct {
	Row int
	Col int
}

// ShipType identifies the class of a ship.
type ShipType int

const (
	Carrier    ShipType = iota // 5 cells
	Battleship                 // 4 cells
	Cruiser                    // 3 cells
	Submarine                  // 3 cells
	Destroyer                  // 2 cells
)

// String returns the human-readable name of the ship type.
func (s ShipType) String() string {
	switch s {
	case Carrier:
		return "Carrier"
	case Battleship:
		return "Battleship"
	case Cruiser:
		return "Cruiser"
	case Submarine:
		return "Submarine"
	case Destroyer:
		return "Destroyer"
	default:
		return "Unknown"
	}
}

// ShipSize returns the number of cells a ship type occupies.
func ShipSize(st ShipType) int {
	switch st {
	case Carrier:
		return 5
	case Battleship:
		return 4
	case Cruiser:
		return 3
	case Submarine:
		return 3
	case Destroyer:
		return 2
	default:
		return 0
	}
}

// AllShipTypes returns all five ship types in standard order (largest first).
func AllShipTypes() []ShipType {
	return []ShipType{Carrier, Battleship, Cruiser, Submarine, Destroyer}
}

// Ship represents a placed ship on the board.
type Ship struct {
	Type       ShipType
	Row        int
	Col        int
	Horizontal bool
	Hits       []bool
}

// NewShip creates a ship at the given position.
func NewShip(shipType ShipType, row, col int, horizontal bool) *Ship {
	return &Ship{
		Type:       shipType,
		Row:        row,
		Col:        col,
		Horizontal: horizontal,
		Hits:       make([]bool, ShipSize(shipType)),
	}
}

// Size returns the number of cells this ship occupies.
func (s *Ship) Size() int {
	return ShipSize(s.Type)
}

// Cells returns every coordinate this ship occupies.
func (s *Ship) Cells() []Coord {
	cells := make([]Coord, s.Size())
	for i := range cells {
		if s.Horizontal {
			cells[i] = Coord{Row: s.Row, Col: s.Col + i}
		} else {
			cells[i] = Coord{Row: s.Row + i, Col: s.Col}
		}
	}
	return cells
}

// HitAt marks the cell at coord as hit. Returns true if this was a new hit.
func (s *Ship) HitAt(coord Coord) bool {
	for i, c := range s.Cells() {
		if c == coord && !s.Hits[i] {
			s.Hits[i] = true
			return true
		}
	}
	return false
}

// IsSunk returns true if every cell of the ship has been hit.
func (s *Ship) IsSunk() bool {
	for _, h := range s.Hits {
		if !h {
			return false
		}
	}
	return true
}
