package server

import (
	"sync"
	"testing"
	"time"

	"github.com/trevato/inter-face/internal/game"
	"github.com/trevato/inter-face/internal/protocol"
)

// msgCollector collects messages sent to a player for assertions.
type msgCollector struct {
	mu   sync.Mutex
	msgs []interface{}
}

func (c *msgCollector) collect(msg interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.msgs = append(c.msgs, msg)
}

func (c *msgCollector) all() []interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := make([]interface{}, len(c.msgs))
	copy(cp, c.msgs)
	return cp
}

func (c *msgCollector) last() interface{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.msgs) == 0 {
		return nil
	}
	return c.msgs[len(c.msgs)-1]
}

func (c *msgCollector) hasType(t string) bool {
	for _, m := range c.all() {
		if typeName(m) == t {
			return true
		}
	}
	return false
}

func typeName(v interface{}) string {
	switch v.(type) {
	case protocol.GameCreatedMsg:
		return "GameCreated"
	case protocol.OpponentJoinedMsg:
		return "OpponentJoined"
	case protocol.StartPlacementMsg:
		return "StartPlacement"
	case protocol.ShipPlacedMsg:
		return "ShipPlaced"
	case protocol.OpponentReadyMsg:
		return "OpponentReady"
	case protocol.BattleStartMsg:
		return "BattleStart"
	case protocol.ShotResultMsg:
		return "ShotResult"
	case protocol.TurnStartMsg:
		return "TurnStart"
	case protocol.GameOverMsg:
		return "GameOver"
	case protocol.TurnTimerTickMsg:
		return "TurnTimerTick"
	case protocol.TurnTimeoutMsg:
		return "TurnTimeout"
	case protocol.OpponentDisconnectedMsg:
		return "OpponentDisconnected"
	case protocol.ErrorMsg:
		return "Error"
	case protocol.RematchAcceptedMsg:
		return "RematchAccepted"
	default:
		return "Unknown"
	}
}

// stubPlayer creates a Player that collects messages instead of sending to a tea.Program.
func stubPlayer(name string, collector *msgCollector) *Player {
	p := NewPlayer(name)
	// We can't set a real tea.Program, so we'll call lobby methods directly.
	// The collector captures messages via a wrapper.
	return p
}

// sendCollector wraps a Player's Send to collect messages.
type sendCollector struct {
	player    *Player
	collector *msgCollector
}

func (sc *sendCollector) Send(msg interface{}) {
	sc.collector.collect(msg)
}

func TestFullGameFlow(t *testing.T) {
	config := Config{
		TurnTimeout:       30 * time.Second,
		DisconnectTimeout: 2 * time.Minute,
	}

	manager := NewManager(config)

	// Register two players.
	p1, _ := manager.RegisterPlayer("alice")
	p2, _ := manager.RegisterPlayer("bob")

	// Create a lobby.
	code, err := manager.CreateLobby(p1)
	if err != nil {
		t.Fatalf("CreateLobby: %v", err)
	}
	if len(code) != 4 {
		t.Fatalf("expected 4-char code, got %q", code)
	}
	t.Logf("Game code: %s", code)

	lobby := p1.Lobby
	if lobby == nil {
		t.Fatal("player1 should be in a lobby")
	}

	// Player 2 joins.
	err = manager.JoinLobby(p2, code)
	if err != nil {
		t.Fatalf("JoinLobby: %v", err)
	}

	// Verify game is in placement phase.
	if lobby.Game.GetPhase() != game.PhasePlacement {
		t.Fatalf("expected PhasePlacement, got %s", lobby.Game.GetPhase())
	}
	t.Log("Both players joined, placement phase started")

	// Both players place ships.
	ships := game.AllShipTypes()
	for i, st := range ships {
		ship1 := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p1, protocol.PlaceShipAction{Ship: *ship1})

		ship2 := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p2, protocol.PlaceShipAction{Ship: *ship2})
	}
	t.Log("All ships placed for both players")

	// Both players signal ready.
	lobby.HandleAction(p1, protocol.ReadyAction{})
	lobby.HandleAction(p2, protocol.ReadyAction{})

	if lobby.Game.GetPhase() != game.PhaseBattle {
		t.Fatalf("expected PhaseBattle, got %s", lobby.Game.GetPhase())
	}
	t.Log("Battle phase started")

	// Stop any turn timers to avoid interference.
	lobby.mu.Lock()
	lobby.stopTurnTimer()
	lobby.mu.Unlock()

	// Play the game: fire shots alternating turns.
	// Both boards have ships in rows 0-4, cols 0 through ship-size.
	// Fire systematically at all cells in those rows.
	shotCount := 0
	for !lobby.Game.IsGameOver() {
		currentTurn := lobby.Game.GetCurrentTurn()
		shooter := p1
		if currentTurn == game.Player2 {
			shooter = p2
		}

		// Find an un-shot cell on opponent's board.
		opponent := game.Opponent(currentTurn)
		board := lobby.Game.GetBoard(opponent)
		found := false
		for r := 0; r < game.BoardSize && !found; r++ {
			for c := 0; c < game.BoardSize && !found; c++ {
				if board.Cells[r][c] != game.CellHit && board.Cells[r][c] != game.CellMiss {
					// Stop turn timer before action to avoid races.
					lobby.mu.Lock()
					lobby.stopTurnTimer()
					lobby.mu.Unlock()

					lobby.HandleAction(shooter, protocol.FireShotAction{
						Coord: game.Coord{Row: r, Col: c},
					})

					// Stop any new timer that HandleAction started.
					lobby.mu.Lock()
					lobby.stopTurnTimer()
					lobby.mu.Unlock()

					shotCount++
					found = true
				}
			}
		}
		if !found {
			t.Fatal("no available cells to shoot — should not happen")
		}
	}

	t.Logf("Game over after %d shots", shotCount)

	winner := lobby.Game.GetWinner()
	t.Logf("Winner: Player%d", winner+1)

	// Verify stats are sensible.
	stats1 := lobby.Game.GetStats(game.Player1)
	stats2 := lobby.Game.GetStats(game.Player2)

	t.Logf("Player1 stats: %d shots, %d hits, %d sunk, %.0f%% accuracy",
		stats1.ShotsFired, stats1.ShotsHit, stats1.ShipsSunk, stats1.Accuracy()*100)
	t.Logf("Player2 stats: %d shots, %d hits, %d sunk, %.0f%% accuracy",
		stats2.ShotsFired, stats2.ShotsHit, stats2.ShipsSunk, stats2.Accuracy()*100)

	if stats1.ShotsFired == 0 && stats2.ShotsFired == 0 {
		t.Error("no shots were fired")
	}

	// Winner should have sunk all 5 ships.
	winnerStats := stats1
	if winner == game.Player2 {
		winnerStats = stats2
	}
	if winnerStats.ShipsSunk != 5 {
		t.Errorf("winner sunk %d ships, expected 5", winnerStats.ShipsSunk)
	}
}

func TestQuickMatchFlow(t *testing.T) {
	config := Config{
		TurnTimeout:       30 * time.Second,
		DisconnectTimeout: 2 * time.Minute,
	}

	manager := NewManager(config)

	p1, _ := manager.RegisterPlayer("quickA")
	p2, _ := manager.RegisterPlayer("quickB")

	// Player1 queues.
	_, matched := manager.QuickMatch(p1)
	if matched {
		t.Fatal("should not be matched yet")
	}

	// Player2 queues — should match.
	lobby, matched := manager.QuickMatch(p2)
	if !matched {
		t.Fatal("should be matched")
	}
	if lobby == nil {
		t.Fatal("lobby should not be nil")
	}

	// Both should be in placement.
	if lobby.Game.GetPhase() != game.PhasePlacement {
		t.Fatalf("expected PhasePlacement, got %s", lobby.Game.GetPhase())
	}

	t.Log("Quick match successful, placement started")
}

func TestDisconnectForfeit(t *testing.T) {
	config := Config{
		TurnTimeout:       30 * time.Second,
		DisconnectTimeout: 2 * time.Minute,
	}

	manager := NewManager(config)

	p1, _ := manager.RegisterPlayer("dcA")
	p2, _ := manager.RegisterPlayer("dcB")

	code, _ := manager.CreateLobby(p1)
	manager.JoinLobby(p2, code)

	lobby := p1.Lobby

	// Place ships and start battle.
	for i, st := range game.AllShipTypes() {
		ship := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p1, protocol.PlaceShipAction{Ship: *ship})
		ship2 := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p2, protocol.PlaceShipAction{Ship: *ship2})
	}
	lobby.HandleAction(p1, protocol.ReadyAction{})
	lobby.HandleAction(p2, protocol.ReadyAction{})

	lobby.mu.Lock()
	lobby.stopTurnTimer()
	lobby.mu.Unlock()

	if lobby.Game.GetPhase() != game.PhaseBattle {
		t.Fatalf("expected battle, got %s", lobby.Game.GetPhase())
	}

	// Player1 disconnects — player2 should win.
	lobby.DisconnectPlayer(p1)

	if lobby.Game.GetPhase() != game.PhaseGameOver {
		t.Fatalf("expected GameOver after disconnect, got %s", lobby.Game.GetPhase())
	}
	if lobby.Game.GetWinner() != game.Player2 {
		t.Fatalf("expected Player2 to win, got Player%d", lobby.Game.GetWinner()+1)
	}

	t.Log("Disconnect forfeit works — Player2 wins")
}

func TestRematch(t *testing.T) {
	config := Config{
		TurnTimeout:       30 * time.Second,
		DisconnectTimeout: 2 * time.Minute,
	}

	manager := NewManager(config)

	p1, _ := manager.RegisterPlayer("rematchA")
	p2, _ := manager.RegisterPlayer("rematchB")

	code, _ := manager.CreateLobby(p1)
	manager.JoinLobby(p2, code)

	lobby := p1.Lobby

	// Play a quick game.
	for i, st := range game.AllShipTypes() {
		ship := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p1, protocol.PlaceShipAction{Ship: *ship})
		ship2 := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p2, protocol.PlaceShipAction{Ship: *ship2})
	}
	lobby.HandleAction(p1, protocol.ReadyAction{})
	lobby.HandleAction(p2, protocol.ReadyAction{})

	lobby.mu.Lock()
	lobby.stopTurnTimer()
	lobby.mu.Unlock()

	// Fire until game over.
	for !lobby.Game.IsGameOver() {
		ct := lobby.Game.GetCurrentTurn()
		shooter := p1
		if ct == game.Player2 {
			shooter = p2
		}
		opponent := game.Opponent(ct)
		board := lobby.Game.GetBoard(opponent)
		for r := 0; r < game.BoardSize; r++ {
			for c := 0; c < game.BoardSize; c++ {
				if board.Cells[r][c] != game.CellHit && board.Cells[r][c] != game.CellMiss {
					lobby.mu.Lock()
					lobby.stopTurnTimer()
					lobby.mu.Unlock()
					lobby.HandleAction(shooter, protocol.FireShotAction{
						Coord: game.Coord{Row: r, Col: c},
					})
					lobby.mu.Lock()
					lobby.stopTurnTimer()
					lobby.mu.Unlock()
					goto nextTurn
				}
			}
		}
	nextTurn:
	}

	if lobby.Game.GetPhase() != game.PhaseGameOver {
		t.Fatal("game should be over")
	}
	t.Logf("Game 1 winner: Player%d", lobby.Game.GetWinner()+1)

	// Rematch.
	lobby.HandleAction(p1, protocol.RematchAction{})

	if lobby.Game.GetPhase() != game.PhasePlacement {
		t.Fatalf("expected placement after rematch, got %s", lobby.Game.GetPhase())
	}
	t.Log("Rematch successful — back to placement")

	// Verify boards are fresh.
	b1 := lobby.Game.GetBoard(game.Player1)
	b2 := lobby.Game.GetBoard(game.Player2)
	if len(b1.Ships) != 0 || len(b2.Ships) != 0 {
		t.Error("boards should be empty after rematch")
	}
}

func TestTurnTimeout(t *testing.T) {
	config := Config{
		TurnTimeout:       1 * time.Second, // Short for testing.
		DisconnectTimeout: 2 * time.Minute,
	}

	manager := NewManager(config)

	p1, _ := manager.RegisterPlayer("timerA")
	p2, _ := manager.RegisterPlayer("timerB")

	code, _ := manager.CreateLobby(p1)
	manager.JoinLobby(p2, code)

	lobby := p1.Lobby

	for i, st := range game.AllShipTypes() {
		ship := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p1, protocol.PlaceShipAction{Ship: *ship})
		ship2 := game.NewShip(st, i, 0, true)
		lobby.HandleAction(p2, protocol.PlaceShipAction{Ship: *ship2})
	}
	lobby.HandleAction(p1, protocol.ReadyAction{})
	lobby.HandleAction(p2, protocol.ReadyAction{})

	// Turn starts with Player1.
	firstTurn := lobby.Game.GetCurrentTurn()
	if firstTurn != game.Player1 {
		t.Fatalf("expected Player1 first, got Player%d", firstTurn+1)
	}

	// Wait just past the first timeout (1s turn + margin for ticker).
	// Check quickly before the second timeout bounces it back.
	time.Sleep(1500 * time.Millisecond)

	lobby.mu.Lock()
	lobby.stopTurnTimer() // Stop immediately so it doesn't bounce back.
	lobby.mu.Unlock()

	newTurn := lobby.Game.GetCurrentTurn()
	if newTurn == firstTurn {
		t.Error("turn should have changed after timeout")
	}
	t.Logf("Turn timeout works: Player%d → Player%d", firstTurn+1, newTurn+1)
}

func TestCreateJoinFlow(t *testing.T) {
	config := DefaultConfig()
	manager := NewManager(config)

	p1, lobby1 := manager.RegisterPlayer("host")
	if lobby1 != nil {
		t.Fatal("new player should not have a lobby")
	}

	code, err := manager.CreateLobby(p1)
	if err != nil {
		t.Fatalf("CreateLobby: %v", err)
	}
	t.Logf("Created lobby: %s", code)

	// Verify code is 4 chars from valid charset.
	if len(code) != 4 {
		t.Fatalf("code length %d, expected 4", len(code))
	}
	for _, c := range code {
		if !isValidCodeChar(c) {
			t.Errorf("invalid char %c in code", c)
		}
	}

	// Join with wrong code.
	p2, _ := manager.RegisterPlayer("joiner")
	err = manager.JoinLobby(p2, "ZZZZ")
	if err == nil {
		t.Error("expected error joining nonexistent lobby")
	}

	// Join with correct code.
	err = manager.JoinLobby(p2, code)
	if err == nil {
		t.Log("Player2 joined successfully")
	} else {
		t.Fatalf("JoinLobby: %v", err)
	}
}

func isValidCodeChar(c rune) bool {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	for _, ch := range charset {
		if c == ch {
			return true
		}
	}
	return false
}
