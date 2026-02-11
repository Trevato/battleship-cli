package game

import (
	"errors"
	"math/rand/v2"
)

// RandomPlacement places all standard ships onto the board at random valid positions.
func RandomPlacement(board *Board) error {
	for _, st := range AllShipTypes() {
		placed := false
		for attempts := 0; attempts < 1000; attempts++ {
			row := rand.IntN(BoardSize)
			col := rand.IntN(BoardSize)
			horizontal := rand.IntN(2) == 0

			if board.CanPlaceShip(st, row, col, horizontal) {
				ship := NewShip(st, row, col, horizontal)
				if err := board.PlaceShip(ship); err != nil {
					continue
				}
				placed = true
				break
			}
		}
		if !placed {
			return errors.New("failed to place " + st.String() + " after 1000 attempts")
		}
	}
	return nil
}

// RandomShot returns a coordinate on the board that has not yet been shot.
// The board parameter should be the opponent's board as seen by the shooter.
func RandomShot(board *Board) (Coord, error) {
	var available []Coord
	for r := range BoardSize {
		for c := range BoardSize {
			cell := board.Cells[r][c]
			if cell != CellHit && cell != CellMiss {
				available = append(available, Coord{Row: r, Col: c})
			}
		}
	}

	if len(available) == 0 {
		return Coord{}, errors.New("no available cells to shoot")
	}

	return available[rand.IntN(len(available))], nil
}
