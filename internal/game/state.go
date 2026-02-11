package game

// Phase represents the current stage of a game.
type Phase int

const (
	PhaseMenu     Phase = iota // Main menu / lobby
	PhaseWaiting               // Waiting for opponent
	PhasePlacement             // Players placing ships
	PhaseBattle                // Alternating shots
	PhaseGameOver              // Game complete
)

// String returns the human-readable name of the phase.
func (p Phase) String() string {
	switch p {
	case PhaseMenu:
		return "Menu"
	case PhaseWaiting:
		return "Waiting"
	case PhasePlacement:
		return "Placement"
	case PhaseBattle:
		return "Battle"
	case PhaseGameOver:
		return "Game Over"
	default:
		return "Unknown"
	}
}

// PlayerRole identifies which side a player is on.
type PlayerRole int

const (
	Player1 PlayerRole = iota
	Player2
)

// Opponent returns the other player role (free function).
func Opponent(role PlayerRole) PlayerRole {
	if role == Player1 {
		return Player2
	}
	return Player1
}

// Opponent returns the other player role (method form).
func (r PlayerRole) Opponent() PlayerRole {
	return Opponent(r)
}

// GameStats tracks a player's performance during a game.
type GameStats struct {
	ShotsFired int
	ShotsHit   int
	ShipsSunk  int
	Turns      int
}

// Accuracy returns the hit ratio as a float between 0 and 1.
// Returns 0 if no shots have been fired.
func (s *GameStats) Accuracy() float64 {
	if s.ShotsFired == 0 {
		return 0
	}
	return float64(s.ShotsHit) / float64(s.ShotsFired)
}
