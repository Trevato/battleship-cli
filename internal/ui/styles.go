package ui

import (
	catppuccin "github.com/catppuccin/go"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/game"
)

// Theme holds the Catppuccin Mocha color palette for the entire UI.
type Theme struct {
	Water        lipgloss.Color
	Ship         lipgloss.Color
	Hit          lipgloss.Color
	Miss         lipgloss.Color
	Cursor       lipgloss.Color
	CursorValid  lipgloss.Color
	CursorInvalid lipgloss.Color
	Title        lipgloss.Color
	Accent       lipgloss.Color
	Text         lipgloss.Color
	Subtext      lipgloss.Color
	Muted        lipgloss.Color
	Surface      lipgloss.Color
	Base         lipgloss.Color
	Mantle       lipgloss.Color
	Crust        lipgloss.Color
}

// Colors is the package-level theme instance using Catppuccin Mocha.
var Colors = func() Theme {
	m := catppuccin.Mocha
	return Theme{
		Water:         lipgloss.Color(m.Blue().Hex),
		Ship:          lipgloss.Color(m.Lavender().Hex),
		Hit:           lipgloss.Color(m.Red().Hex),
		Miss:          lipgloss.Color(m.Overlay0().Hex),
		Cursor:        lipgloss.Color(m.Surface1().Hex),
		CursorValid:   lipgloss.Color(m.Green().Hex),
		CursorInvalid: lipgloss.Color(m.Maroon().Hex),
		Title:         lipgloss.Color(m.Mauve().Hex),
		Accent:        lipgloss.Color(m.Flamingo().Hex),
		Text:          lipgloss.Color(m.Text().Hex),
		Subtext:       lipgloss.Color(m.Subtext0().Hex),
		Muted:         lipgloss.Color(m.Overlay0().Hex),
		Surface:       lipgloss.Color(m.Surface0().Hex),
		Base:          lipgloss.Color(m.Base().Hex),
		Mantle:        lipgloss.Color(m.Mantle().Hex),
		Crust:         lipgloss.Color(m.Crust().Hex),
	}
}()

// Styles for text rendering across the UI.
var (
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Title)

	SubtitleStyle = lipgloss.NewStyle().
			Foreground(Colors.Subtext)

	StatusStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Accent)

	ErrorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Hit)

	HelpStyle = lipgloss.NewStyle().
			Foreground(Colors.Muted)

	BoardBorderStyle = lipgloss.NewStyle().
				Foreground(Colors.Subtext)

	LogHitStyle = lipgloss.NewStyle().
			Foreground(Colors.Hit)

	LogMissStyle = lipgloss.NewStyle().
			Foreground(Colors.Miss)

	LogSinkStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Accent)

	SelectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Accent)

	UnselectedStyle = lipgloss.NewStyle().
			Foreground(Colors.Text)
)

// CellStyle returns a styled string for the given cell state.
func CellStyle(state game.CellState) string {
	switch state {
	case game.CellShip:
		return lipgloss.NewStyle().Foreground(Colors.Ship).Render("\u2588")
	case game.CellHit:
		return lipgloss.NewStyle().Foreground(Colors.Hit).Render("X")
	case game.CellMiss:
		return lipgloss.NewStyle().Foreground(Colors.Miss).Render("\u00b7")
	default:
		return lipgloss.NewStyle().Foreground(Colors.Water).Render("~")
	}
}
