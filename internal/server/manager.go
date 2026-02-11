package server

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"sync"

	"github.com/trevato/inter-face/internal/game"
)

// Ambiguity-free charset: no I/1/O/0.
const codeCharset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
const codeLength = 4

// Manager is the singleton lobby manager handling matchmaking.
type Manager struct {
	config  Config
	lobbies map[string]*Lobby
	players map[string]*Player // keyed by username
	queue   []*Player          // quick match queue

	mu sync.Mutex
}

// NewManager creates a new lobby manager.
func NewManager(config Config) *Manager {
	return &Manager{
		config:  config,
		lobbies: make(map[string]*Lobby),
		players: make(map[string]*Player),
	}
}

// RegisterPlayer registers or reconnects a player by username.
// Returns the player and whether they were already in a lobby.
func (m *Manager) RegisterPlayer(name string) (*Player, *Lobby) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.players[name]; ok {
		return existing, existing.Lobby
	}

	p := NewPlayer(name)
	m.players[name] = p
	return p, nil
}

// UnregisterPlayer handles a player disconnecting.
func (m *Manager) UnregisterPlayer(name string) {
	m.mu.Lock()
	p, ok := m.players[name]
	if !ok {
		m.mu.Unlock()
		return
	}

	// Remove from quick match queue.
	for i, qp := range m.queue {
		if qp == p {
			m.queue = append(m.queue[:i], m.queue[i+1:]...)
			break
		}
	}
	m.mu.Unlock()

	// Notify lobby of disconnect.
	if p.Lobby != nil {
		p.Lobby.DisconnectPlayer(p)
	}
}

// RemovePlayer fully removes a player from tracking.
func (m *Manager) RemovePlayer(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.players, name)
}

// CreateLobby creates a new game lobby, returns the lobby code.
func (m *Manager) CreateLobby(host *Player) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	code := m.generateCode()
	lobby := NewLobby(code, m.config)
	m.lobbies[code] = lobby

	lobby.AddPlayer(host, game.Player1)
	return code, nil
}

// JoinLobby joins an existing lobby by code.
func (m *Manager) JoinLobby(player *Player, code string) error {
	m.mu.Lock()
	lobby, ok := m.lobbies[code]
	m.mu.Unlock()

	if !ok {
		return fmt.Errorf("game %s not found", code)
	}

	return lobby.AddPlayer(player, game.Player2)
}

// QuickMatch adds a player to the quick match queue.
// If a match is found, creates a lobby and returns it.
func (m *Manager) QuickMatch(player *Player) (*Lobby, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.queue) > 0 {
		opponent := m.queue[0]
		m.queue = m.queue[1:]

		code := m.generateCode()
		lobby := NewLobby(code, m.config)
		m.lobbies[code] = lobby

		lobby.AddPlayer(opponent, game.Player1)
		lobby.AddPlayer(player, game.Player2)
		return lobby, true
	}

	m.queue = append(m.queue, player)
	return nil, false
}

// generateCode creates a random 4-char ambiguity-free code.
// Must be called with m.mu held.
func (m *Manager) generateCode() string {
	for {
		code := make([]byte, codeLength)
		for i := range code {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeCharset))))
			if err != nil {
				// Fallback shouldn't happen, but handle gracefully.
				code[i] = codeCharset[0]
				continue
			}
			code[i] = codeCharset[n.Int64()]
		}
		c := string(code)
		if _, exists := m.lobbies[c]; !exists {
			return c
		}
	}
}
