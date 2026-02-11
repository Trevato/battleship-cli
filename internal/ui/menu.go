package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/protocol"
)

const battleshipArt = `
 ___   __  ______ ______ __    ______ _____ __  __ __ ___
/ _ ) / / /_  __//_  __// /   / __  // ___// / / // // _ \
/ _  |/ _ \ / /    / /  / /__ / _/  /_\ \ / /_/ // // ___/
/____//_/ /_//_/    /_/  /____//____//___/ /_//_/ /_//_/`

// MenuModel handles the main menu phase.
type MenuModel struct {
	choices   []string
	cursor    int
	textInput textinput.Model
	inputMode bool
	width     int
	height    int
	keys      KeyMap
}

// NewMenuModel creates a new menu with the default choices.
func NewMenuModel() MenuModel {
	ti := textinput.New()
	ti.Placeholder = "ABCD"
	ti.CharLimit = 4
	ti.Width = 6
	ti.Prompt = "> "

	return MenuModel{
		choices:   []string{"Create Game", "Join Game", "Quick Match"},
		cursor:    0,
		textInput: ti,
		keys:      DefaultKeyMap(),
	}
}

// Init returns the initial command for the menu.
func (m MenuModel) Init() tea.Cmd {
	return nil
}

// Update processes messages for the menu model.
func (m MenuModel) Update(msg tea.Msg) (MenuModel, tea.Cmd) {
	if m.inputMode {
		return m.updateInput(msg)
	}
	return m.updateMenu(msg)
}

func (m MenuModel) updateMenu(msg tea.Msg) (MenuModel, tea.Cmd) {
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

func (m MenuModel) updateInput(msg tea.Msg) (MenuModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Back):
			m.inputMode = false
			m.textInput.Blur()
			m.textInput.SetValue("")
			return m, nil
		case key.Matches(msg, m.keys.Select):
			code := strings.ToUpper(strings.TrimSpace(m.textInput.Value()))
			if len(code) == 4 {
				return m, func() tea.Msg {
					return protocol.JoinGameAction{Code: code}
				}
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m MenuModel) selectChoice() (MenuModel, tea.Cmd) {
	switch m.cursor {
	case 0: // Create Game
		return m, func() tea.Msg {
			return protocol.CreateGameAction{}
		}
	case 1: // Join Game
		m.inputMode = true
		m.textInput.SetValue("")
		m.textInput.Focus()
		return m, m.textInput.Cursor.SetMode(0) // Blink
	case 2: // Quick Match
		return m, func() tea.Msg {
			return protocol.QuickMatchAction{}
		}
	}
	return m, nil
}

// View renders the menu.
func (m MenuModel) View() string {
	var b strings.Builder

	// ASCII art title
	art := TitleStyle.Render(battleshipArt)
	b.WriteString(art)
	b.WriteString("\n\n")

	if m.inputMode {
		b.WriteString(SubtitleStyle.Render("Enter 4-character game code:"))
		b.WriteString("\n\n")
		b.WriteString("  " + m.textInput.View())
		b.WriteString("\n\n")
		b.WriteString(HelpStyle.Render("  enter confirm  esc back"))
	} else {
		b.WriteString(SubtitleStyle.Render("Navigate the seas"))
		b.WriteString("\n\n")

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
	}

	// Center the content within available space.
	content := b.String()
	if m.width > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

// SetSize updates the menu dimensions.
func (m *MenuModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}
