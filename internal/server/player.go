package server

import (
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

// Player bridges a tea.Program to the lobby system.
type Player struct {
	Name    string
	Role    game.PlayerRole
	Program *tea.Program
	Lobby   *Lobby

	mu sync.Mutex
}

// NewPlayer creates a player bridge.
func NewPlayer(name string) *Player {
	return &Player{
		Name: name,
	}
}

// Send dispatches a message to the player's Bubbletea program.
func (p *Player) Send(msg tea.Msg) {
	p.mu.Lock()
	prog := p.Program
	p.mu.Unlock()

	if prog != nil {
		prog.Send(msg)
	}
}

// SetProgram updates the tea.Program reference (used on reconnect).
func (p *Player) SetProgram(prog *tea.Program) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Program = prog
}

// Dispatch sends a player action to the lobby for processing.
func (p *Player) Dispatch(action protocol.PlayerAction) {
	p.mu.Lock()
	lobby := p.Lobby
	p.mu.Unlock()

	if lobby != nil {
		lobby.HandleAction(p, action)
	}
}

// SetLobby assigns this player to a lobby.
func (p *Player) SetLobby(lobby *Lobby, role game.PlayerRole) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Lobby = lobby
	p.Role = role
}

// ClearLobby removes the player from their lobby.
func (p *Player) ClearLobby() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Lobby = nil
}
