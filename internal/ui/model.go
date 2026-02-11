package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

const (
	minTermWidth  = 40
	minTermHeight = 20
)

// Model is the root Bubbletea model that orchestrates all UI phases.
type Model struct {
	phase      game.Phase
	menu       MenuModel
	waiting    WaitingModel
	placement  PlacementModel
	battle     BattleModel
	gameover   GameOverModel
	width      int
	height     int
	tooSmall   bool
	playerName string
	dispatch   func(protocol.PlayerAction)
}

// NewModel creates the root UI model.
func NewModel(playerName string, dispatch func(protocol.PlayerAction)) Model {
	return Model{
		phase:      game.PhaseMenu,
		menu:       NewMenuModel(),
		playerName: playerName,
		dispatch:   dispatch,
	}
}

// Init returns the initial command.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles all incoming messages and delegates to the active phase.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.tooSmall = msg.Width < minTermWidth || msg.Height < minTermHeight
		m.menu.SetSize(msg.Width, msg.Height)
		m.waiting.SetSize(msg.Width, msg.Height)
		m.placement.SetSize(msg.Width, msg.Height)
		m.battle.SetSize(msg.Width, msg.Height)
		m.gameover.SetSize(msg.Width, msg.Height)
		return m, nil

	// Protocol messages drive phase transitions.
	case protocol.GameCreatedMsg:
		m.waiting = NewWaitingModel(msg.Code)
		m.waiting.SetSize(m.width, m.height)
		m.phase = game.PhaseWaiting
		return m, m.waiting.Init()

	case protocol.OpponentJoinedMsg:
		m.placement = NewPlacementModel()
		m.placement.SetSize(m.width, m.height)
		m.phase = game.PhasePlacement
		return m, m.placement.Init()

	case protocol.StartPlacementMsg:
		m.placement = NewPlacementModel()
		m.placement.SetSize(m.width, m.height)
		m.phase = game.PhasePlacement
		return m, m.placement.Init()

	case protocol.BattleStartMsg:
		m.battle = NewBattleModel(
			m.placement.Board(),
			game.NewBoard(),
			msg.YourTurn,
		)
		m.battle.SetSize(m.width, m.height)
		m.phase = game.PhaseBattle
		return m, m.battle.Init()

	case protocol.GameOverMsg:
		m.gameover = NewGameOverModel(msg.YouWin, msg.YourStats, msg.OpponentStats)
		m.gameover.SetSize(m.width, m.height)
		m.phase = game.PhaseGameOver
		return m, m.gameover.Init()

	case protocol.RematchAcceptedMsg:
		m.placement = NewPlacementModel()
		m.placement.SetSize(m.width, m.height)
		m.phase = game.PhasePlacement
		return m, m.placement.Init()

	// Player actions from sub-models get dispatched to the server.
	case protocol.CreateGameAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.JoinGameAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.QuickMatchAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.PlaceShipAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.ReadyAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.FireShotAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.RematchAction:
		m.dispatchAction(msg)
		return m, nil

	case protocol.QuitAction:
		m.menu = NewMenuModel()
		m.menu.SetSize(m.width, m.height)
		m.phase = game.PhaseMenu
		return m, nil
	}

	// Delegate to the active phase model.
	return m.updatePhase(msg)
}

func (m Model) updatePhase(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch m.phase {
	case game.PhaseMenu:
		m.menu, cmd = m.menu.Update(msg)
	case game.PhaseWaiting:
		m.waiting, cmd = m.waiting.Update(msg)
	case game.PhasePlacement:
		m.placement, cmd = m.placement.Update(msg)
	case game.PhaseBattle:
		m.battle, cmd = m.battle.Update(msg)
	case game.PhaseGameOver:
		m.gameover, cmd = m.gameover.Update(msg)
	}

	return m, cmd
}

func (m Model) dispatchAction(action protocol.PlayerAction) {
	if m.dispatch != nil {
		m.dispatch(action)
	}
}

// SetSize updates the dimensions on the root model and all sub-models.
func (m *Model) SetSize(w, h int) {
	m.width = w
	m.height = h
	m.menu.SetSize(w, h)
	m.waiting.SetSize(w, h)
	m.placement.SetSize(w, h)
	m.battle.SetSize(w, h)
	m.gameover.SetSize(w, h)
}

// View delegates rendering to the active phase model.
func (m Model) View() string {
	if m.tooSmall {
		msg := fmt.Sprintf("Terminal too small. Please resize to at least %dx%d.", minTermWidth, minTermHeight)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			SubtitleStyle.Render(msg),
		)
	}

	switch m.phase {
	case game.PhaseMenu:
		return m.menu.View()
	case game.PhaseWaiting:
		return m.waiting.View()
	case game.PhasePlacement:
		return m.placement.View()
	case game.PhaseBattle:
		return m.battle.View()
	case game.PhaseGameOver:
		return m.gameover.View()
	default:
		return ""
	}
}
