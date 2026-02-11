package game

import (
	"errors"
	"fmt"
)

// BoardSize is the width and height of the game grid.
const BoardSize = 10

// CellState represents the visual state of a single cell.
type CellState int

const (
	CellEmpty CellState = iota
	CellShip
	CellHit
	CellMiss
)

// ShotResult carries the outcome of a single shot.
type ShotResult struct {
	Hit      bool
	SunkShip *ShipType // non-nil when the shot sinks a ship
	GameOver bool
	Coord    Coord
}

// Board holds the grid and placed ships for one player.
type Board struct {
	Cells [BoardSize][BoardSize]CellState
	Ships []*Ship
}

// NewBoard creates an empty board.
func NewBoard() *Board {
	return &Board{}
}

// IsValidCoord returns true if the coordinate is within board bounds.
func IsValidCoord(c Coord) bool {
	return c.Row >= 0 && c.Row < BoardSize && c.Col >= 0 && c.Col < BoardSize
}

// PlaceShip validates and places a ship on the board.
// Returns an error if the ship extends out of bounds or overlaps another ship.
func (b *Board) PlaceShip(ship *Ship) error {
	cells := ship.Cells()

	for _, c := range cells {
		if !IsValidCoord(c) {
			return fmt.Errorf("ship %s at (%d,%d) extends out of bounds", ship.Type, ship.Row, ship.Col)
		}
		if b.Cells[c.Row][c.Col] == CellShip {
			return fmt.Errorf("ship %s at (%d,%d) overlaps another ship at (%d,%d)", ship.Type, ship.Row, ship.Col, c.Row, c.Col)
		}
	}

	b.Ships = append(b.Ships, ship)
	for _, c := range cells {
		b.Cells[c.Row][c.Col] = CellShip
	}
	return nil
}

// CanPlaceShip returns true if a ship of the given type can be placed at the position.
func (b *Board) CanPlaceShip(shipType ShipType, row, col int, horizontal bool) bool {
	ship := NewShip(shipType, row, col, horizontal)
	for _, c := range ship.Cells() {
		if !IsValidCoord(c) {
			return false
		}
		if b.Cells[c.Row][c.Col] == CellShip {
			return false
		}
	}
	return true
}

// ReceiveShot processes an incoming shot at the given coordinate.
// Returns a ShotResult describing the outcome, or an error if the shot is invalid.
func (b *Board) ReceiveShot(coord Coord) (ShotResult, error) {
	if !IsValidCoord(coord) {
		return ShotResult{}, fmt.Errorf("coordinate (%d,%d) is out of bounds", coord.Row, coord.Col)
	}

	cell := b.Cells[coord.Row][coord.Col]
	if cell == CellHit || cell == CellMiss {
		return ShotResult{}, errors.New("cell has already been shot")
	}

	result := ShotResult{Coord: coord}

	if cell == CellShip {
		b.Cells[coord.Row][coord.Col] = CellHit
		result.Hit = true

		if ship := b.ShipAt(coord); ship != nil {
			ship.HitAt(coord)
			if ship.IsSunk() {
				st := ship.Type
				result.SunkShip = &st
			}
		}

		if b.AllSunk() {
			result.GameOver = true
		}
	} else {
		b.Cells[coord.Row][coord.Col] = CellMiss
	}

	return result, nil
}

// AllSunk returns true if every ship on the board has been sunk.
func (b *Board) AllSunk() bool {
	if len(b.Ships) == 0 {
		return false
	}
	for _, s := range b.Ships {
		if !s.IsSunk() {
			return false
		}
	}
	return true
}

// ShipAt returns the ship occupying the given coordinate, or nil.
func (b *Board) ShipAt(coord Coord) *Ship {
	for _, s := range b.Ships {
		for _, c := range s.Cells() {
			if c == coord {
				return s
			}
		}
	}
	return nil
}
