package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/protocol"
)

// dotTickMsg drives the waiting animation.
type dotTickMsg struct{}

// WaitingModel shows a game code and waits for an opponent to join.
type WaitingModel struct {
	code   string
	dots   int
	width  int
	height int
	keys   KeyMap
}

// NewWaitingModel creates a new waiting screen with the given game code.
func NewWaitingModel(code string) WaitingModel {
	return WaitingModel{
		code: code,
		keys: DefaultKeyMap(),
	}
}

// Init starts the dot animation ticker.
func (m WaitingModel) Init() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
		return dotTickMsg{}
	})
}

// Update processes messages for the waiting model.
func (m WaitingModel) Update(msg tea.Msg) (WaitingModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Back):
			return m, func() tea.Msg { return protocol.QuitAction{} }
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	case dotTickMsg:
		m.dots = (m.dots + 1) % 4
		return m, tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
			return dotTickMsg{}
		})
	}
	return m, nil
}

// View renders the waiting screen.
func (m WaitingModel) View() string {
	var b strings.Builder

	b.WriteString(TitleStyle.Render("Waiting for Opponent"))
	b.WriteString("\n\n")

	// Game code displayed prominently.
	codeStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(Colors.Text).
		Background(Colors.Surface).
		Padding(0, 2)

	b.WriteString(SubtitleStyle.Render("Share this code:"))
	b.WriteString("\n\n")
	b.WriteString("  " + codeStyle.Render(m.code))
	b.WriteString("\n\n")

	// Animated dots.
	dots := strings.Repeat(".", m.dots+1)
	padding := strings.Repeat(" ", 3-m.dots)
	b.WriteString(StatusStyle.Render("  Waiting for opponent" + dots + padding))
	b.WriteString("\n\n")
	b.WriteString(HelpStyle.Render("  esc back  q quit"))

	content := b.String()
	if m.width > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

// SetSize updates the waiting model dimensions.
func (m *WaitingModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}
