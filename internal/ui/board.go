package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/game"
)

// RenderBoard produces a styled string for a game board.
//
// Parameters:
//   - title: displayed above the board
//   - board: the game board to render
//   - cursor: optional cursor position (nil to hide)
//   - showShips: whether Ship cells render as ships or as water
//   - highlights: optional per-cell style overrides (e.g., ghost preview)
func RenderBoard(
	title string,
	board *game.Board,
	cursor *game.Coord,
	showShips bool,
	highlights map[game.Coord]lipgloss.Style,
) string {
	var b strings.Builder

	// Title
	b.WriteString(TitleStyle.Render(title))
	b.WriteString("\n")

	// Column headers
	b.WriteString(BoardBorderStyle.Render("   A B C D E F G H I J"))
	b.WriteString("\n")

	for row := 0; row < game.BoardSize; row++ {
		// Row number, right-aligned in 2 chars
		label := fmt.Sprintf("%2d", row+1)
		b.WriteString(BoardBorderStyle.Render(label))
		b.WriteString(" ")

		for col := 0; col < game.BoardSize; col++ {
			coord := game.Coord{Row: row, Col: col}
			state := board.Cells[row][col]

			// Determine the cell character and foreground style.
			var cell string
			if hl, ok := highlights[coord]; ok {
				// Highlight override — use the highlight style for a block char.
				cell = hl.Render("\u2588")
			} else {
				// Normal rendering.
				if !showShips && state == game.CellShip {
					cell = CellStyle(game.CellEmpty)
				} else {
					cell = CellStyle(state)
				}
			}

			// Apply cursor background if this is the cursor position.
			if cursor != nil && cursor.Row == row && cursor.Col == col {
				cell = lipgloss.NewStyle().
					Background(Colors.Cursor).
					Render(cell)
			}

			b.WriteString(cell)
			if col < game.BoardSize-1 {
				b.WriteString(" ")
			}
		}
		b.WriteString("\n")
	}

	return BoardBorderStyle.Render(b.String())
}
