package game

import (
	"errors"
	"fmt"
	"sync"
)

// Game orchestrates a two-player Battleship match.
type Game struct {
	Phase      Phase
	Boards     [2]*Board
	Ready      [2]bool
	CurrentTurn PlayerRole
	Stats      [2]*GameStats
	Winner     PlayerRole
	HasWinner  bool

	mu sync.Mutex
}

// NewGame creates a game in the menu phase with empty boards.
func NewGame() *Game {
	return &Game{
		Phase:  PhaseMenu,
		Boards: [2]*Board{NewBoard(), NewBoard()},
		Stats:  [2]*GameStats{{}, {}},
	}
}

// StartPlacement transitions the game into the placement phase.
func (g *Game) StartPlacement() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.Phase = PhasePlacement
}

// PlaceShip places a ship on the specified player's board.
func (g *Game) PlaceShip(role PlayerRole, ship *Ship) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Phase != PhasePlacement {
		return fmt.Errorf("cannot place ships during %s phase", g.Phase)
	}

	return g.Boards[role].PlaceShip(ship)
}

// MarkReady marks a player as ready. Returns true if both players are now ready.
func (g *Game) MarkReady(role PlayerRole) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.Ready[role] = true

	if g.Ready[Player1] && g.Ready[Player2] {
		g.Phase = PhaseBattle
		g.CurrentTurn = Player1
		return true
	}
	return false
}

// ProcessShot fires a shot at the opponent's board and updates game state.
// Returns an error if it is not the caller's turn or the game is not in the battle phase.
func (g *Game) ProcessShot(role PlayerRole, coord Coord) (ShotResult, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.Phase != PhaseBattle {
		return ShotResult{}, errors.New("game is not in the battle phase")
	}
	if g.CurrentTurn != role {
		return ShotResult{}, errors.New("it is not your turn")
	}

	opponent := Opponent(role)
	result, err := g.Boards[opponent].ReceiveShot(coord)
	if err != nil {
		return ShotResult{}, err
	}

	// Update stats for the shooter.
	stats := g.Stats[role]
	stats.ShotsFired++
	stats.Turns++
	if result.Hit {
		stats.ShotsHit++
	}
	if result.SunkShip != nil {
		stats.ShipsSunk++
	}

	// Check for game over.
	if result.GameOver {
		g.Phase = PhaseGameOver
		g.Winner = role
		g.HasWinner = true
	} else {
		g.CurrentTurn = opponent
	}

	return result, nil
}

// GetPhase returns the current game phase (thread-safe).
func (g *Game) GetPhase() Phase {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Phase
}

// GetCurrentTurn returns which player's turn it is (thread-safe).
func (g *Game) GetCurrentTurn() PlayerRole {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.CurrentTurn
}

// GetBoard returns a player's board (thread-safe).
func (g *Game) GetBoard(role PlayerRole) *Board {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Boards[role]
}

// GetStats returns a player's game stats (thread-safe).
func (g *Game) GetStats(role PlayerRole) *GameStats {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Stats[role]
}

// IsGameOver returns true if the game has ended.
func (g *Game) IsGameOver() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Phase == PhaseGameOver
}

// GetWinner returns the winning player role.
// Only meaningful when IsGameOver returns true.
func (g *Game) GetWinner() PlayerRole {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.Winner
}

// Forfeit ends the game with the given winner. Used for disconnects.
func (g *Game) Forfeit(winner PlayerRole) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.Phase = PhaseGameOver
	g.Winner = winner
	g.HasWinner = true
}

// SkipTurn advances the turn to the other player without firing a shot.
// Used when the turn timer expires.
func (g *Game) SkipTurn() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.Phase == PhaseBattle {
		g.CurrentTurn = Opponent(g.CurrentTurn)
	}
}
