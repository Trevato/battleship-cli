package server

import (
	"fmt"
	"sync"
	"time"

	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

// Lobby manages a single game between two players.
type Lobby struct {
	Code    string
	Game    *game.Game
	Players [2]*Player
	config  Config

	turnTicker      *time.Ticker
	turnSecondsLeft int

	mu sync.Mutex
}

// NewLobby creates a new game lobby.
func NewLobby(code string, config Config) *Lobby {
	return &Lobby{
		Code:   code,
		Game:   game.NewGame(),
		config: config,
	}
}

// AddPlayer adds a player to the lobby.
func (l *Lobby) AddPlayer(p *Player, role game.PlayerRole) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.Players[role] != nil && l.Players[role] != p {
		return fmt.Errorf("slot %d already occupied", role)
	}

	l.Players[role] = p
	p.SetLobby(l, role)

	// If both players are present, start placement.
	if l.Players[game.Player1] != nil && l.Players[game.Player2] != nil {
		l.Players[game.Player1].Send(protocol.OpponentJoinedMsg{Name: l.Players[game.Player2].Name})
		l.Players[game.Player2].Send(protocol.OpponentJoinedMsg{Name: l.Players[game.Player1].Name})

		l.Game.StartPlacement()
		l.broadcast(protocol.StartPlacementMsg{})
	}

	return nil
}

// HandleAction processes a player action.
func (l *Lobby) HandleAction(p *Player, action protocol.PlayerAction) {
	l.mu.Lock()
	defer l.mu.Unlock()

	switch a := action.(type) {
	case protocol.PlaceShipAction:
		l.handlePlaceShip(p, a)
	case protocol.ReadyAction:
		l.handleReady(p)
	case protocol.FireShotAction:
		l.handleFireShot(p, a)
	case protocol.RematchAction:
		l.handleRematch(p)
	default:
		// Unknown action, ignore.
	}
}

func (l *Lobby) handlePlaceShip(p *Player, a protocol.PlaceShipAction) {
	err := l.Game.PlaceShip(p.Role, &a.Ship)
	if err != nil {
		p.Send(protocol.ErrorMsg{Err: err})
		return
	}

	// Determine remaining ships to place.
	board := l.Game.GetBoard(p.Role)
	placed := make(map[game.ShipType]bool)
	for _, s := range board.Ships {
		placed[s.Type] = true
	}
	var remaining []game.ShipType
	for _, st := range game.AllShipTypes() {
		if !placed[st] {
			remaining = append(remaining, st)
		}
	}

	p.Send(protocol.ShipPlacedMsg{
		Ship:      a.Ship,
		Remaining: remaining,
	})
}

func (l *Lobby) handleReady(p *Player) {
	bothReady := l.Game.MarkReady(p.Role)
	if !bothReady {
		// Notify opponent that this player is ready.
		opponent := l.Players[p.Role.Opponent()]
		if opponent != nil {
			opponent.Send(protocol.OpponentReadyMsg{})
		}
		return
	}

	// Both ready — MarkReady already transitioned to battle phase.
	currentTurn := l.Game.GetCurrentTurn()

	if p := l.Players[game.Player1]; p != nil {
		p.Send(protocol.BattleStartMsg{YourTurn: currentTurn == game.Player1})
	}
	if p := l.Players[game.Player2]; p != nil {
		p.Send(protocol.BattleStartMsg{YourTurn: currentTurn == game.Player2})
	}

	l.startTurnTimer()
}

func (l *Lobby) handleFireShot(p *Player, a protocol.FireShotAction) {
	result, err := l.Game.ProcessShot(p.Role, a.Coord)
	if err != nil {
		p.Send(protocol.ErrorMsg{Err: err})
		return
	}

	l.stopTurnTimer()

	// Broadcast shot result to both players.
	shotMsg := protocol.ShotResultMsg{Result: result, Shooter: p.Role}
	l.broadcast(shotMsg)

	if result.GameOver {
		l.handleGameOver(p.Role)
		return
	}

	// Next turn.
	l.broadcastTurnStart()

	l.startTurnTimer()
}

func (l *Lobby) handleGameOver(winner game.PlayerRole) {
	stats1 := l.Game.GetStats(game.Player1)
	stats2 := l.Game.GetStats(game.Player2)

	if p := l.Players[game.Player1]; p != nil {
		p.Send(protocol.GameOverMsg{
			Winner:        winner,
			YouWin:        winner == game.Player1,
			YourStats:     stats1,
			OpponentStats: stats2,
		})
	}
	if p := l.Players[game.Player2]; p != nil {
		p.Send(protocol.GameOverMsg{
			Winner:        winner,
			YouWin:        winner == game.Player2,
			YourStats:     stats2,
			OpponentStats: stats1,
		})
	}
}

func (l *Lobby) handleRematch(_ *Player) {
	// Reset game for rematch.
	l.Game = game.NewGame()
	l.Game.StartPlacement()
	l.broadcast(protocol.RematchAcceptedMsg{})
	l.broadcast(protocol.StartPlacementMsg{})
}

// DisconnectPlayer handles a player disconnecting.
func (l *Lobby) DisconnectPlayer(p *Player) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.stopTurnTimer()

	opponent := l.Players[p.Role.Opponent()]
	if opponent != nil {
		opponent.Send(protocol.OpponentDisconnectedMsg{})
	}

	// Immediate forfeit — opponent wins.
	phase := l.Game.GetPhase()
	if phase == game.PhaseBattle || phase == game.PhasePlacement {
		l.Game.Forfeit(p.Role.Opponent())
		l.handleGameOver(p.Role.Opponent())
	}
}

// ReconnectPlayer handles a player reconnecting.
func (l *Lobby) ReconnectPlayer(p *Player) {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Notify opponent.
	opponent := l.Players[p.Role.Opponent()]
	if opponent != nil {
		opponent.Send(protocol.OpponentReconnectedMsg{})
	}

	// Re-send game state to reconnected player.
	l.resendState(p)
}

func (l *Lobby) resendState(p *Player) {
	phase := l.Game.GetPhase()

	switch phase {
	case game.PhasePlacement:
		p.Send(protocol.StartPlacementMsg{})
	case game.PhaseBattle:
		currentTurn := l.Game.GetCurrentTurn()
		p.Send(protocol.BattleStartMsg{
			YourTurn: currentTurn == p.Role,
		})
	case game.PhaseGameOver:
		winner := l.Game.GetWinner()
		p.Send(protocol.GameOverMsg{
			Winner:        winner,
			YouWin:        winner == p.Role,
			YourStats:     l.Game.GetStats(p.Role),
			OpponentStats: l.Game.GetStats(p.Role.Opponent()),
		})
	}
}

// broadcast sends a message to both players.
func (l *Lobby) broadcast(msg interface{}) {
	for _, p := range l.Players {
		if p != nil {
			p.Send(msg)
		}
	}
}

// broadcastTurnStart notifies each player whose turn it is.
func (l *Lobby) broadcastTurnStart() {
	currentTurn := l.Game.GetCurrentTurn()
	if p := l.Players[game.Player1]; p != nil {
		p.Send(protocol.TurnStartMsg{YourTurn: currentTurn == game.Player1})
	}
	if p := l.Players[game.Player2]; p != nil {
		p.Send(protocol.TurnStartMsg{YourTurn: currentTurn == game.Player2})
	}
}

func (l *Lobby) startTurnTimer() {
	l.turnSecondsLeft = int(l.config.TurnTimeout.Seconds())

	// Capture ticker locally so the goroutine never reads the field
	// (which may be niled by stopTurnTimer on another goroutine).
	ticker := time.NewTicker(1 * time.Second)
	l.turnTicker = ticker
	go func() {
		for range ticker.C {
			l.mu.Lock()
			// If this ticker was superseded, exit cleanly.
			if l.turnTicker != ticker {
				l.mu.Unlock()
				return
			}
			l.turnSecondsLeft--
			seconds := l.turnSecondsLeft
			currentTurn := l.Game.GetCurrentTurn()
			l.mu.Unlock()

			if seconds <= 0 {
				l.handleTurnTimeout()
				return
			}

			l.mu.Lock()
			if p := l.Players[currentTurn]; p != nil {
				p.Send(protocol.TurnTimerTickMsg{SecondsLeft: seconds})
			}
			l.mu.Unlock()
		}
	}()
}

func (l *Lobby) stopTurnTimer() {
	if l.turnTicker != nil {
		l.turnTicker.Stop()
		l.turnTicker = nil
	}
}

func (l *Lobby) handleTurnTimeout() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.stopTurnTimer()

	// Skip turn — no shot fired.
	l.Game.SkipTurn()

	l.broadcast(protocol.TurnTimeoutMsg{})
	l.broadcastTurnStart()

	l.startTurnTimer()
}
