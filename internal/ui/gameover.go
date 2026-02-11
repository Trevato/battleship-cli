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

const victoryArt = `
 _   __ ____ ______ ______ ____   ___  __  __ __
| | / //  _// ____//_  __// __ \ / _ \ \ \/ // /
| |/ / / / / /      / /  / / / // , _/  \  // /
|___/_/___/\____/  /_/  /____/ /_/|_|   /_//_/`

const defeatArt = `
 ___   ____ ______ ______ ___  ______
/ _ \ / __// ____// __  // _ \/_  __/
/ // // _/ / __/ / _/  // __ | / /
/____//___//_/   /____//_/ |_|/_/`

// GameOverModel handles the post-game screen.
type GameOverModel struct {
	youWin        bool
	yourStats     *game.GameStats
	opponentStats *game.GameStats
	cursor        int
	choices       []string
	width         int
	height        int
	keys          KeyMap
}

// NewGameOverModel creates a game over screen.
func NewGameOverModel(youWin bool, yourStats, opponentStats *game.GameStats) GameOverModel {
	return GameOverModel{
		youWin:        youWin,
		yourStats:     yourStats,
		opponentStats: opponentStats,
		cursor:        0,
		choices:       []string{"Rematch", "Main Menu", "Quit"},
		keys:          DefaultKeyMap(),
	}
}

// Init returns the initial command for the game over screen.
func (m GameOverModel) Init() tea.Cmd {
	return nil
}

// Update processes messages for the game over model.
func (m GameOverModel) Update(msg tea.Msg) (GameOverModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, m.keys.Down):
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case key.Matches(msg, m.keys.Select):
			return m.selectChoice()
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m GameOverModel) selectChoice() (GameOverModel, tea.Cmd) {
	switch m.cursor {
	case 0: // Rematch
		return m, func() tea.Msg {
			return protocol.RematchAction{}
		}
	case 1: // Main Menu
		return m, func() tea.Msg {
			return protocol.QuitAction{}
		}
	case 2: // Quit
		return m, tea.Quit
	}
	return m, nil
}

// View renders the game over screen.
func (m GameOverModel) View() string {
	var b strings.Builder

	// Winner banner.
	if m.youWin {
		b.WriteString(lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.CursorValid).
			Render(victoryArt))
	} else {
		b.WriteString(lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Hit).
			Render(defeatArt))
	}
	b.WriteString("\n\n")

	// Stats comparison table.
	b.WriteString(m.renderStats())
	b.WriteString("\n\n")

	// Choices.
	for i, choice := range m.choices {
		if i == m.cursor {
			b.WriteString("  " + SelectedStyle.Render("> "+choice))
		} else {
			b.WriteString("    " + UnselectedStyle.Render(choice))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("  j/k navigate  enter select  q quit"))

	content := b.String()
	if m.width > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

func (m GameOverModel) renderStats() string {
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(Colors.Text)
	valueStyle := lipgloss.NewStyle().Foreground(Colors.Subtext)

	var b strings.Builder

	b.WriteString(headerStyle.Render(fmt.Sprintf(
		"  %-18s %8s %8s", "", "You", "Opponent",
	)))
	b.WriteString("\n")

	rows := []struct {
		label    string
		yours    string
		theirs   string
	}{
		{"Shots Fired", fmt.Sprintf("%d", m.yourStats.ShotsFired), fmt.Sprintf("%d", m.opponentStats.ShotsFired)},
		{"Hits", fmt.Sprintf("%d", m.yourStats.ShotsHit), fmt.Sprintf("%d", m.opponentStats.ShotsHit)},
		{"Ships Sunk", fmt.Sprintf("%d", m.yourStats.ShipsSunk), fmt.Sprintf("%d", m.opponentStats.ShipsSunk)},
		{"Accuracy", fmt.Sprintf("%.0f%%", m.yourStats.Accuracy()*100), fmt.Sprintf("%.0f%%", m.opponentStats.Accuracy()*100)},
		{"Turns", fmt.Sprintf("%d", m.yourStats.Turns), fmt.Sprintf("%d", m.opponentStats.Turns)},
	}

	for _, row := range rows {
		b.WriteString(valueStyle.Render(fmt.Sprintf(
			"  %-18s %8s %8s", row.label, row.yours, row.theirs,
		)))
		b.WriteString("\n")
	}

	return b.String()
}

// SetSize updates the game over model dimensions.
func (m *GameOverModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}
