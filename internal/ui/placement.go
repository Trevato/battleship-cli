package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

// PlacementModel handles the ship placement phase.
type PlacementModel struct {
	board       *game.Board
	cursor      game.Coord
	horizontal  bool
	currentShip int
	shipsToPlace []game.ShipType
	width       int
	height      int
	keys        KeyMap
}

// NewPlacementModel creates a placement model with all five ships to place.
func NewPlacementModel() PlacementModel {
	return PlacementModel{
		board:        game.NewBoard(),
		cursor:       game.Coord{Row: 0, Col: 0},
		horizontal:   true,
		currentShip:  0,
		shipsToPlace: game.AllShipTypes(),
		keys:         DefaultKeyMap(),
	}
}

// Init returns the initial command for placement.
func (m PlacementModel) Init() tea.Cmd {
	return nil
}

// Update processes messages for the placement model.
func (m PlacementModel) Update(msg tea.Msg) (PlacementModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.cursor.Row > 0 {
				m.cursor.Row--
			}
		case key.Matches(msg, m.keys.Down):
			if m.cursor.Row < game.BoardSize-1 {
				m.cursor.Row++
			}
		case key.Matches(msg, m.keys.Left):
			if m.cursor.Col > 0 {
				m.cursor.Col--
			}
		case key.Matches(msg, m.keys.Right):
			if m.cursor.Col < game.BoardSize-1 {
				m.cursor.Col++
			}
		case key.Matches(msg, m.keys.Rotate):
			m.horizontal = !m.horizontal
		case key.Matches(msg, m.keys.Select):
			return m.placeCurrentShip()
		case key.Matches(msg, m.keys.Back):
			return m, func() tea.Msg { return protocol.QuitAction{} }
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m PlacementModel) placeCurrentShip() (PlacementModel, tea.Cmd) {
	if m.currentShip >= len(m.shipsToPlace) {
		return m, nil
	}

	st := m.shipsToPlace[m.currentShip]
	if !m.board.CanPlaceShip(st, m.cursor.Row, m.cursor.Col, m.horizontal) {
		return m, nil
	}

	ship := game.NewShip(st, m.cursor.Row, m.cursor.Col, m.horizontal)
	if err := m.board.PlaceShip(ship); err != nil {
		return m, nil
	}

	// Send placement to server.
	placedShip := *ship
	m.currentShip++

	// All ships placed — send placement + ready.
	if m.currentShip >= len(m.shipsToPlace) {
		return m, tea.Batch(
			func() tea.Msg { return protocol.PlaceShipAction{Ship: placedShip} },
			func() tea.Msg { return protocol.ReadyAction{} },
		)
	}

	return m, func() tea.Msg {
		return protocol.PlaceShipAction{Ship: placedShip}
	}
}

// ghostCells returns the coordinates where the current ship would be placed.
func (m PlacementModel) ghostCells() []game.Coord {
	if m.currentShip >= len(m.shipsToPlace) {
		return nil
	}
	st := m.shipsToPlace[m.currentShip]
	ship := game.NewShip(st, m.cursor.Row, m.cursor.Col, m.horizontal)
	return ship.Cells()
}

// View renders the placement screen.
func (m PlacementModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("Place Your Fleet"))
	b.WriteString("\n\n")

	// Build highlight map for the ghost preview.
	highlights := make(map[game.Coord]lipgloss.Style)
	if m.currentShip < len(m.shipsToPlace) {
		st := m.shipsToPlace[m.currentShip]
		valid := m.board.CanPlaceShip(st, m.cursor.Row, m.cursor.Col, m.horizontal)

		var ghostStyle lipgloss.Style
		if valid {
			ghostStyle = lipgloss.NewStyle().Foreground(Colors.CursorValid)
		} else {
			ghostStyle = lipgloss.NewStyle().Foreground(Colors.CursorInvalid)
		}

		for _, c := range m.ghostCells() {
			if game.IsValidCoord(c) {
				highlights[c] = ghostStyle
			}
		}
	}

	cursor := m.cursor
	boardView := RenderBoard("Your Fleet", m.board, &cursor, true, highlights)
	b.WriteString(boardView)
	b.WriteString("\n")

	// Ship progress indicator.
	b.WriteString(m.renderProgress())
	b.WriteString("\n")

	// Controls.
	orient := "horizontal"
	if !m.horizontal {
		orient = "vertical"
	}
	b.WriteString(HelpStyle.Render(fmt.Sprintf(
		"  hjkl move  r rotate (%s)  enter place  q quit", orient,
	)))

	content := b.String()
	if m.width > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

func (m PlacementModel) renderProgress() string {
	var parts []string
	for i, st := range m.shipsToPlace {
		name := fmt.Sprintf("%s (%d)", st.String(), game.ShipSize(st))
		if i < m.currentShip {
			parts = append(parts, StatusStyle.Render("  [x] "+name))
		} else if i == m.currentShip {
			parts = append(parts, SelectedStyle.Render("  [ ] "+name+" <"))
		} else {
			parts = append(parts, SubtitleStyle.Render("  [ ] "+name))
		}
	}
	return strings.Join(parts, "\n")
}

// Board returns the placement board for use by the parent model.
func (m PlacementModel) Board() *game.Board {
	return m.board
}

// SetSize updates the placement model dimensions.
func (m *PlacementModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}
