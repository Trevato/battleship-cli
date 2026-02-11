package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

// shotAnimTickMsg drives the shot animation frames.
type shotAnimTickMsg struct{}

const (
	maxLogEntries   = 8
	sideBySideWidth = 55
)

// BattleModel handles the battle phase where players take turns firing shots.
type BattleModel struct {
	ownBoard      *game.Board
	opponentBoard *game.Board
	cursor        game.Coord
	yourTurn      bool
	weArePlayer1  bool
	timer         int
	gameLog       []string
	width         int
	height        int
	showOwnBoard  bool
	keys          KeyMap
	animating     bool
	animFrame     int
	animCoord     game.Coord
	pendingBell   bool
}

// NewBattleModel creates a battle model with the given boards and turn state.
func NewBattleModel(ownBoard, opponentBoard *game.Board, yourTurn bool) BattleModel {
	return BattleModel{
		ownBoard:      ownBoard,
		opponentBoard: opponentBoard,
		cursor:        game.Coord{Row: 0, Col: 0},
		yourTurn:      yourTurn,
		weArePlayer1:  yourTurn, // Player1 always goes first
		timer:         30,
		showOwnBoard:  false,
		keys:          DefaultKeyMap(),
	}
}

// Init returns the initial command for the battle phase.
func (m BattleModel) Init() tea.Cmd {
	return nil
}

// Update processes messages for the battle model.
func (m BattleModel) Update(msg tea.Msg) (BattleModel, tea.Cmd) {
	// Clear bell after one render cycle.
	m.pendingBell = false

	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKey(msg)

	case protocol.ShotResultMsg:
		return m.handleShotResult(msg)

	case shotAnimTickMsg:
		return m.handleAnimTick()

	case protocol.TurnStartMsg:
		m.yourTurn = msg.YourTurn
		m.timer = 30
		if msg.YourTurn {
			m.pendingBell = true
		}
		return m, nil

	case protocol.TurnTimerTickMsg:
		m.timer = msg.SecondsLeft
		return m, nil
	}

	return m, nil
}

func (m BattleModel) handleKey(msg tea.KeyMsg) (BattleModel, tea.Cmd) {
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
	case key.Matches(msg, m.keys.Select):
		if m.yourTurn {
			coord := m.cursor
			return m, func() tea.Msg {
				return protocol.FireShotAction{Coord: coord}
			}
		}
	case key.Matches(msg, m.keys.ToggleBoard):
		m.showOwnBoard = !m.showOwnBoard
	case key.Matches(msg, m.keys.Back):
		return m, func() tea.Msg { return protocol.QuitAction{} }
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	}
	return m, nil
}

func (m BattleModel) handleShotResult(msg protocol.ShotResultMsg) (BattleModel, tea.Cmd) {
	coord := msg.Result.Coord

	// Update the board state so hits and misses render.
	ourRole := game.Player2
	if m.weArePlayer1 {
		ourRole = game.Player1
	}
	weShot := msg.Shooter == ourRole
	if weShot {
		// We fired — update opponent board.
		if msg.Result.Hit {
			m.opponentBoard.Cells[coord.Row][coord.Col] = game.CellHit
		} else {
			m.opponentBoard.Cells[coord.Row][coord.Col] = game.CellMiss
		}
	} else {
		// Opponent fired — update own board.
		if msg.Result.Hit {
			m.ownBoard.Cells[coord.Row][coord.Col] = game.CellHit
		} else {
			m.ownBoard.Cells[coord.Row][coord.Col] = game.CellMiss
		}
	}

	letter := rune('A' + coord.Col)
	pos := fmt.Sprintf("%c%d", letter, coord.Row+1)

	if msg.Result.Hit {
		if msg.Result.SunkShip != nil {
			m.pendingBell = true
			m.gameLog = append(m.gameLog, LogSinkStyle.Render(
				fmt.Sprintf("SUNK %s at %s!", msg.Result.SunkShip.String(), pos),
			))
		} else {
			m.gameLog = append(m.gameLog, LogHitStyle.Render(
				fmt.Sprintf("HIT at %s!", pos),
			))
		}
	} else {
		m.gameLog = append(m.gameLog, LogMissStyle.Render(
			fmt.Sprintf("Miss at %s", pos),
		))
	}

	// Trim to max entries.
	if len(m.gameLog) > maxLogEntries {
		m.gameLog = m.gameLog[len(m.gameLog)-maxLogEntries:]
	}

	// Start shot animation.
	m.animating = true
	m.animFrame = 0
	m.animCoord = msg.Result.Coord

	return m, tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
		return shotAnimTickMsg{}
	})
}

func (m BattleModel) handleAnimTick() (BattleModel, tea.Cmd) {
	m.animFrame++
	if m.animFrame >= 5 {
		m.animating = false
		return m, nil
	}
	return m, tea.Tick(80*time.Millisecond, func(time.Time) tea.Msg {
		return shotAnimTickMsg{}
	})
}

// View renders the battle screen.
func (m BattleModel) View() string {
	var b strings.Builder

	// Terminal bell for key events (sunk ship, turn start).
	if m.pendingBell {
		b.WriteString("\a")
	}

	// Turn status header.
	if m.yourTurn {
		b.WriteString(StatusStyle.Render(fmt.Sprintf("YOUR TURN  [%ds]", m.timer)))
	} else {
		b.WriteString(SubtitleStyle.Render(fmt.Sprintf("Opponent's turn  [%ds]", m.timer)))
	}
	b.WriteString("\n\n")

	// Build animation highlights.
	var animHighlights map[game.Coord]lipgloss.Style
	if m.animating {
		animHighlights = make(map[game.Coord]lipgloss.Style)
		var color lipgloss.Color
		if m.animFrame%2 == 0 {
			color = Colors.Hit
		} else {
			color = Colors.Accent
		}
		animHighlights[m.animCoord] = lipgloss.NewStyle().Foreground(color)
	}

	// Board rendering.
	cursor := m.cursor
	ownView := RenderBoard("Your Fleet", m.ownBoard, nil, true, nil)

	var opponentCursor *game.Coord
	if m.yourTurn {
		opponentCursor = &cursor
	}
	enemyView := RenderBoard("Enemy Waters", m.opponentBoard, opponentCursor, false, animHighlights)

	if m.width >= sideBySideWidth {
		// Side-by-side layout.
		boards := lipgloss.JoinHorizontal(lipgloss.Top, ownView, "   ", enemyView)
		b.WriteString(boards)
	} else {
		// Stacked layout with toggle.
		if m.showOwnBoard {
			b.WriteString(ownView)
		} else {
			b.WriteString(enemyView)
		}
		b.WriteString("\n")
		b.WriteString(HelpStyle.Render("  tab toggle board"))
	}

	b.WriteString("\n")

	// Game log.
	if len(m.gameLog) > 0 {
		b.WriteString(SubtitleStyle.Render("Battle Log"))
		b.WriteString("\n")
		for _, entry := range m.gameLog {
			b.WriteString("  " + entry + "\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(HelpStyle.Render("  hjkl move  enter fire  tab toggle  q quit"))

	content := b.String()
	if m.width > 0 {
		content = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

// SetSize updates the battle model dimensions.
func (m *BattleModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}
