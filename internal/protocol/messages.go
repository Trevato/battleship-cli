package protocol

import (
	"github.com/trevato/inter-face/internal/game"
)

// PlayerAction is the interface for all actions a player can send.
type PlayerAction interface {
	isPlayerAction()
}

// --- Player Actions ---

// CreateGameAction requests creation of a new game lobby.
type CreateGameAction struct{}

func (CreateGameAction) isPlayerAction() {}

// JoinGameAction requests joining an existing game by code.
type JoinGameAction struct {
	Code string
}

func (JoinGameAction) isPlayerAction() {}

// QuickMatchAction requests automatic matchmaking.
type QuickMatchAction struct{}

func (QuickMatchAction) isPlayerAction() {}

// PlaceShipAction places a ship on the player's board.
type PlaceShipAction struct {
	Ship game.Ship
}

func (PlaceShipAction) isPlayerAction() {}

// ReadyAction signals the player has finished placing ships.
type ReadyAction struct{}

func (ReadyAction) isPlayerAction() {}

// FireShotAction fires a shot at the given coordinate.
type FireShotAction struct {
	Coord game.Coord
}

func (FireShotAction) isPlayerAction() {}

// RematchAction requests or accepts a rematch.
type RematchAction struct{}

func (RematchAction) isPlayerAction() {}

// QuitAction signals the player is leaving.
type QuitAction struct{}

func (QuitAction) isPlayerAction() {}

// --- Messages (tea.Msg types) ---

// GameCreatedMsg is sent when a new game lobby has been created.
type GameCreatedMsg struct {
	Code string
}

// OpponentJoinedMsg is sent when the other player connects.
type OpponentJoinedMsg struct {
	Name string
}

// StartPlacementMsg signals the placement phase has begun.
type StartPlacementMsg struct{}

// ShipPlacedMsg confirms a ship was placed and lists remaining types.
type ShipPlacedMsg struct {
	Ship      game.Ship
	Remaining []game.ShipType
}

// OpponentReadyMsg signals the opponent has finished placing ships.
type OpponentReadyMsg struct{}

// BattleStartMsg signals the battle phase has begun.
type BattleStartMsg struct {
	YourTurn bool
}

// ShotResultMsg carries the result of a shot for both players.
type ShotResultMsg struct {
	Result  game.ShotResult
	Shooter game.PlayerRole
}

// TurnStartMsg signals whose turn it is now.
type TurnStartMsg struct {
	YourTurn bool
}

// TurnTimerTickMsg carries the remaining seconds for the current turn.
type TurnTimerTickMsg struct {
	SecondsLeft int
}

// TurnTimeoutMsg signals the current player ran out of time.
type TurnTimeoutMsg struct{}

// GameOverMsg carries the final game results.
type GameOverMsg struct {
	Winner        game.PlayerRole
	YouWin        bool
	YourStats     *game.GameStats
	OpponentStats *game.GameStats
}

// OpponentDisconnectedMsg signals the opponent has disconnected.
type OpponentDisconnectedMsg struct{}

// OpponentReconnectedMsg signals the opponent has reconnected.
type OpponentReconnectedMsg struct{}

// ErrorMsg carries an error from the server.
type ErrorMsg struct {
	Err error
}

// Error implements the error interface for convenience.
func (e ErrorMsg) Error() string {
	return e.Err.Error()
}

// RematchAcceptedMsg signals both players agreed to a rematch.
type RematchAcceptedMsg struct{}

// RematchRequestedMsg signals the opponent wants a rematch.
type RematchRequestedMsg struct{}
