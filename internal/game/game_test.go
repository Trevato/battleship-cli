package game

import (
	"testing"
)

// ---------------------------------------------------------------------------
// Ship tests
// ---------------------------------------------------------------------------

func TestNewShip_CorrectSizeAndHits(t *testing.T) {
	for _, st := range AllShipTypes() {
		ship := NewShip(st, 0, 0, true)
		if ship.Size() != ShipSize(st) {
			t.Errorf("NewShip(%v): Size() = %d, want %d", st, ship.Size(), ShipSize(st))
		}
		if len(ship.Hits) != ShipSize(st) {
			t.Errorf("NewShip(%v): len(Hits) = %d, want %d", st, len(ship.Hits), ShipSize(st))
		}
		for i, h := range ship.Hits {
			if h {
				t.Errorf("NewShip(%v): Hits[%d] = true, want false", st, i)
			}
		}
	}
}

func TestCells_Horizontal(t *testing.T) {
	ship := NewShip(Cruiser, 2, 3, true) // size 3
	cells := ship.Cells()

	want := []Coord{{2, 3}, {2, 4}, {2, 5}}
	if len(cells) != len(want) {
		t.Fatalf("Cells() returned %d coords, want %d", len(cells), len(want))
	}
	for i, c := range cells {
		if c != want[i] {
			t.Errorf("Cells()[%d] = %v, want %v", i, c, want[i])
		}
	}
}

func TestCells_Vertical(t *testing.T) {
	ship := NewShip(Cruiser, 2, 3, false) // size 3
	cells := ship.Cells()

	want := []Coord{{2, 3}, {3, 3}, {4, 3}}
	if len(cells) != len(want) {
		t.Fatalf("Cells() returned %d coords, want %d", len(cells), len(want))
	}
	for i, c := range cells {
		if c != want[i] {
			t.Errorf("Cells()[%d] = %v, want %v", i, c, want[i])
		}
	}
}

func TestHitAt_NewHitReturnsTrue(t *testing.T) {
	ship := NewShip(Destroyer, 0, 0, true) // size 2: (0,0), (0,1)

	if !ship.HitAt(Coord{0, 0}) {
		t.Error("HitAt on unhit cell should return true")
	}
	if ship.Hits[0] != true {
		t.Error("Hits[0] should be marked true after HitAt")
	}
}

func TestHitAt_DuplicateReturnsFalse(t *testing.T) {
	ship := NewShip(Destroyer, 0, 0, true)
	ship.HitAt(Coord{0, 0})

	if ship.HitAt(Coord{0, 0}) {
		t.Error("HitAt on already-hit cell should return false")
	}
}

func TestHitAt_MissReturnsFalse(t *testing.T) {
	ship := NewShip(Destroyer, 0, 0, true) // occupies (0,0), (0,1)

	if ship.HitAt(Coord{5, 5}) {
		t.Error("HitAt on non-ship cell should return false")
	}
}

func TestIsSunk_NotSunkUntilAllHit(t *testing.T) {
	ship := NewShip(Cruiser, 0, 0, true) // size 3

	if ship.IsSunk() {
		t.Error("ship should not be sunk with no hits")
	}

	ship.HitAt(Coord{0, 0})
	if ship.IsSunk() {
		t.Error("ship should not be sunk with 1 of 3 hits")
	}

	ship.HitAt(Coord{0, 1})
	if ship.IsSunk() {
		t.Error("ship should not be sunk with 2 of 3 hits")
	}

	ship.HitAt(Coord{0, 2})
	if !ship.IsSunk() {
		t.Error("ship should be sunk after all cells hit")
	}
}

func TestShipSize_AllTypes(t *testing.T) {
	expected := map[ShipType]int{
		Carrier:    5,
		Battleship: 4,
		Cruiser:    3,
		Submarine:  3,
		Destroyer:  2,
	}
	for st, want := range expected {
		if got := ShipSize(st); got != want {
			t.Errorf("ShipSize(%v) = %d, want %d", st, got, want)
		}
	}
}

func TestShipSize_UnknownReturnsZero(t *testing.T) {
	if got := ShipSize(ShipType(99)); got != 0 {
		t.Errorf("ShipSize(unknown) = %d, want 0", got)
	}
}

func TestAllShipTypes_ReturnsFiveInOrder(t *testing.T) {
	types := AllShipTypes()
	want := []ShipType{Carrier, Battleship, Cruiser, Submarine, Destroyer}

	if len(types) != len(want) {
		t.Fatalf("AllShipTypes() returned %d types, want %d", len(types), len(want))
	}
	for i, st := range types {
		if st != want[i] {
			t.Errorf("AllShipTypes()[%d] = %v, want %v", i, st, want[i])
		}
	}
}

// ---------------------------------------------------------------------------
// Board tests
// ---------------------------------------------------------------------------

func TestNewBoard_AllCellsEmpty(t *testing.T) {
	b := NewBoard()
	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			if b.Cells[r][c] != CellEmpty {
				t.Errorf("NewBoard cell (%d,%d) = %d, want CellEmpty", r, c, b.Cells[r][c])
			}
		}
	}
}

func TestPlaceShip_ValidPlacement(t *testing.T) {
	b := NewBoard()
	ship := NewShip(Destroyer, 0, 0, true)

	if err := b.PlaceShip(ship); err != nil {
		t.Fatalf("PlaceShip returned unexpected error: %v", err)
	}
	if len(b.Ships) != 1 {
		t.Fatalf("expected 1 ship on board, got %d", len(b.Ships))
	}
	if b.Cells[0][0] != CellShip || b.Cells[0][1] != CellShip {
		t.Error("ship cells should be marked CellShip")
	}
}

func TestPlaceShip_OutOfBounds_Horizontal(t *testing.T) {
	b := NewBoard()
	ship := NewShip(Carrier, 0, 8, true) // size 5 starting at col 8 => cols 8..12

	if err := b.PlaceShip(ship); err == nil {
		t.Error("PlaceShip should fail for horizontal ship extending out of bounds")
	}
}

func TestPlaceShip_OutOfBounds_Vertical(t *testing.T) {
	b := NewBoard()
	ship := NewShip(Carrier, 8, 0, false) // size 5 starting at row 8 => rows 8..12

	if err := b.PlaceShip(ship); err == nil {
		t.Error("PlaceShip should fail for vertical ship extending out of bounds")
	}
}

func TestPlaceShip_Overlapping(t *testing.T) {
	b := NewBoard()
	ship1 := NewShip(Destroyer, 0, 0, true) // (0,0), (0,1)
	ship2 := NewShip(Cruiser, 0, 0, false)  // (0,0), (1,0), (2,0)

	if err := b.PlaceShip(ship1); err != nil {
		t.Fatalf("first PlaceShip failed: %v", err)
	}
	if err := b.PlaceShip(ship2); err == nil {
		t.Error("PlaceShip should fail for overlapping ships")
	}
}

func TestCanPlaceShip_MatchesPlaceShipValidation(t *testing.T) {
	b := NewBoard()

	// Valid placement
	if !b.CanPlaceShip(Destroyer, 0, 0, true) {
		t.Error("CanPlaceShip should return true for valid placement")
	}

	// Out of bounds
	if b.CanPlaceShip(Carrier, 0, 8, true) {
		t.Error("CanPlaceShip should return false for out-of-bounds placement")
	}

	// Place a ship then check overlap
	b.PlaceShip(NewShip(Destroyer, 0, 0, true))
	if b.CanPlaceShip(Cruiser, 0, 0, false) {
		t.Error("CanPlaceShip should return false for overlapping placement")
	}
}

func TestReceiveShot_MissOnEmpty(t *testing.T) {
	b := NewBoard()
	result, err := b.ReceiveShot(Coord{5, 5})

	if err != nil {
		t.Fatalf("ReceiveShot returned unexpected error: %v", err)
	}
	if result.Hit {
		t.Error("shot on empty cell should be a miss")
	}
	if b.Cells[5][5] != CellMiss {
		t.Error("cell should be CellMiss after miss")
	}
}

func TestReceiveShot_HitOnShip(t *testing.T) {
	b := NewBoard()
	b.PlaceShip(NewShip(Destroyer, 0, 0, true)) // (0,0), (0,1)

	result, err := b.ReceiveShot(Coord{0, 0})
	if err != nil {
		t.Fatalf("ReceiveShot returned unexpected error: %v", err)
	}
	if !result.Hit {
		t.Error("shot on ship cell should be a hit")
	}
	if b.Cells[0][0] != CellHit {
		t.Error("cell should be CellHit after hit")
	}
}

func TestReceiveShot_AlreadyShotError(t *testing.T) {
	b := NewBoard()
	b.ReceiveShot(Coord{5, 5}) // miss

	_, err := b.ReceiveShot(Coord{5, 5})
	if err == nil {
		t.Error("ReceiveShot should error on already-shot cell")
	}
}

func TestReceiveShot_AlreadyShotError_OnHit(t *testing.T) {
	b := NewBoard()
	b.PlaceShip(NewShip(Destroyer, 0, 0, true))
	b.ReceiveShot(Coord{0, 0}) // hit

	_, err := b.ReceiveShot(Coord{0, 0})
	if err == nil {
		t.Error("ReceiveShot should error on already-hit cell")
	}
}

func TestReceiveShot_DetectsSunkShip(t *testing.T) {
	b := NewBoard()
	b.PlaceShip(NewShip(Destroyer, 0, 0, true)) // size 2: (0,0), (0,1)

	b.ReceiveShot(Coord{0, 0})
	result, err := b.ReceiveShot(Coord{0, 1})
	if err != nil {
		t.Fatalf("ReceiveShot returned unexpected error: %v", err)
	}
	if result.SunkShip == nil {
		t.Fatal("SunkShip should be non-nil when ship is sunk")
	}
	if *result.SunkShip != Destroyer {
		t.Errorf("SunkShip = %v, want Destroyer", *result.SunkShip)
	}
}

func TestReceiveShot_DetectsGameOver(t *testing.T) {
	b := NewBoard()
	b.PlaceShip(NewShip(Destroyer, 0, 0, true)) // only ship: (0,0), (0,1)

	b.ReceiveShot(Coord{0, 0})
	result, _ := b.ReceiveShot(Coord{0, 1})

	if !result.GameOver {
		t.Error("GameOver should be true when all ships are sunk")
	}
}

func TestAllSunk_NoShipsReturnsFalse(t *testing.T) {
	b := NewBoard()
	if b.AllSunk() {
		t.Error("AllSunk should return false with no ships")
	}
}

func TestAllSunk_UnsunkShipsReturnsFalse(t *testing.T) {
	b := NewBoard()
	b.PlaceShip(NewShip(Destroyer, 0, 0, true))

	if b.AllSunk() {
		t.Error("AllSunk should return false with unsunk ships")
	}
}

func TestShipAt_FindsCorrectShip(t *testing.T) {
	b := NewBoard()
	destroyer := NewShip(Destroyer, 0, 0, true)
	cruiser := NewShip(Cruiser, 2, 0, true)
	b.PlaceShip(destroyer)
	b.PlaceShip(cruiser)

	ship := b.ShipAt(Coord{2, 1})
	if ship == nil {
		t.Fatal("ShipAt should find ship at occupied coordinate")
	}
	if ship.Type != Cruiser {
		t.Errorf("ShipAt returned %v, want Cruiser", ship.Type)
	}
}

func TestShipAt_ReturnsNilForEmpty(t *testing.T) {
	b := NewBoard()
	if b.ShipAt(Coord{5, 5}) != nil {
		t.Error("ShipAt should return nil for unoccupied coordinate")
	}
}

// ---------------------------------------------------------------------------
// Game tests
// ---------------------------------------------------------------------------

func TestNewGame_StartsInPhaseMenu(t *testing.T) {
	g := NewGame()
	if g.GetPhase() != PhaseMenu {
		t.Errorf("NewGame phase = %v, want PhaseMenu", g.GetPhase())
	}
}

func TestStartPlacement_TransitionsPhase(t *testing.T) {
	g := NewGame()
	g.StartPlacement()
	if g.GetPhase() != PhasePlacement {
		t.Errorf("phase after StartPlacement = %v, want PhasePlacement", g.GetPhase())
	}
}

func TestPlaceShip_WorksDuringPlacement(t *testing.T) {
	g := NewGame()
	g.StartPlacement()

	ship := NewShip(Destroyer, 0, 0, true)
	if err := g.PlaceShip(Player1, ship); err != nil {
		t.Errorf("PlaceShip during placement should succeed: %v", err)
	}
}

func TestPlaceShip_FailsDuringMenuPhase(t *testing.T) {
	g := NewGame()
	ship := NewShip(Destroyer, 0, 0, true)

	if err := g.PlaceShip(Player1, ship); err == nil {
		t.Error("PlaceShip during menu phase should fail")
	}
}

func TestPlaceShip_FailsDuringBattlePhase(t *testing.T) {
	g := NewGame()
	g.StartPlacement()
	g.MarkReady(Player1)
	g.MarkReady(Player2) // transitions to battle

	ship := NewShip(Destroyer, 0, 0, true)
	if err := g.PlaceShip(Player1, ship); err == nil {
		t.Error("PlaceShip during battle phase should fail")
	}
}

func TestMarkReady_ReturnsFalseForOnePlayer(t *testing.T) {
	g := NewGame()
	g.StartPlacement()

	if g.MarkReady(Player1) {
		t.Error("MarkReady should return false when only one player is ready")
	}
}

func TestMarkReady_ReturnsTrueWhenBothReady(t *testing.T) {
	g := NewGame()
	g.StartPlacement()
	g.MarkReady(Player1)

	if !g.MarkReady(Player2) {
		t.Error("MarkReady should return true when both players are ready")
	}
	if g.GetPhase() != PhaseBattle {
		t.Errorf("phase after both ready = %v, want PhaseBattle", g.GetPhase())
	}
}

func setupBattleGame(t *testing.T) *Game {
	t.Helper()
	g := NewGame()
	g.StartPlacement()

	// Place a single destroyer on each board for quick testing
	if err := g.PlaceShip(Player1, NewShip(Destroyer, 0, 0, true)); err != nil {
		t.Fatalf("setup: PlaceShip P1 failed: %v", err)
	}
	if err := g.PlaceShip(Player2, NewShip(Destroyer, 0, 0, true)); err != nil {
		t.Fatalf("setup: PlaceShip P2 failed: %v", err)
	}

	g.MarkReady(Player1)
	g.MarkReady(Player2)
	return g
}

func TestProcessShot_WorksOnCorrectTurn(t *testing.T) {
	g := setupBattleGame(t)

	// Player1 goes first
	result, err := g.ProcessShot(Player1, Coord{5, 5})
	if err != nil {
		t.Fatalf("ProcessShot on correct turn failed: %v", err)
	}
	if result.Hit {
		t.Error("shot at (5,5) should miss (ship at (0,0)-(0,1))")
	}
}

func TestProcessShot_FailsOnWrongTurn(t *testing.T) {
	g := setupBattleGame(t)

	// Player2 tries to shoot first
	_, err := g.ProcessShot(Player2, Coord{0, 0})
	if err == nil {
		t.Error("ProcessShot on wrong turn should fail")
	}
}

func TestProcessShot_FailsDuringNonBattlePhase(t *testing.T) {
	g := NewGame()
	_, err := g.ProcessShot(Player1, Coord{0, 0})
	if err == nil {
		t.Error("ProcessShot during non-battle phase should fail")
	}
}

func TestProcessShot_UpdatesStats(t *testing.T) {
	g := setupBattleGame(t)

	// Player1 hits P2's ship at (0,0)
	g.ProcessShot(Player1, Coord{0, 0})

	stats := g.GetStats(Player1)
	if stats.ShotsFired != 1 {
		t.Errorf("ShotsFired = %d, want 1", stats.ShotsFired)
	}
	if stats.ShotsHit != 1 {
		t.Errorf("ShotsHit = %d, want 1", stats.ShotsHit)
	}
	if stats.Turns != 1 {
		t.Errorf("Turns = %d, want 1", stats.Turns)
	}
}

func TestProcessShot_UpdatesStats_OnMiss(t *testing.T) {
	g := setupBattleGame(t)

	g.ProcessShot(Player1, Coord{5, 5}) // miss

	stats := g.GetStats(Player1)
	if stats.ShotsFired != 1 {
		t.Errorf("ShotsFired = %d, want 1", stats.ShotsFired)
	}
	if stats.ShotsHit != 0 {
		t.Errorf("ShotsHit = %d, want 0", stats.ShotsHit)
	}
}

func TestProcessShot_UpdatesStats_ShipsSunk(t *testing.T) {
	g := setupBattleGame(t)

	// Sink P2's destroyer: (0,0), (0,1)
	g.ProcessShot(Player1, Coord{0, 0}) // hit, turn passes to P2
	g.ProcessShot(Player2, Coord{5, 5}) // miss, turn passes to P1
	g.ProcessShot(Player1, Coord{0, 1}) // hit + sunk + game over

	stats := g.GetStats(Player1)
	if stats.ShipsSunk != 1 {
		t.Errorf("ShipsSunk = %d, want 1", stats.ShipsSunk)
	}
}

func TestProcessShot_DetectsGameOverAndSetsWinner(t *testing.T) {
	g := setupBattleGame(t)

	g.ProcessShot(Player1, Coord{0, 0}) // hit
	g.ProcessShot(Player2, Coord{5, 5}) // miss
	result, _ := g.ProcessShot(Player1, Coord{0, 1}) // hit + sunk + game over

	if !result.GameOver {
		t.Error("result.GameOver should be true")
	}
	if !g.IsGameOver() {
		t.Error("game should be over")
	}
	if g.GetWinner() != Player1 {
		t.Errorf("winner = %v, want Player1", g.GetWinner())
	}
}

func TestProcessShot_AlternatesTurns(t *testing.T) {
	g := setupBattleGame(t)

	if g.GetCurrentTurn() != Player1 {
		t.Fatal("initial turn should be Player1")
	}

	g.ProcessShot(Player1, Coord{5, 5})
	if g.GetCurrentTurn() != Player2 {
		t.Error("turn should pass to Player2 after Player1 shoots")
	}

	g.ProcessShot(Player2, Coord{5, 5})
	if g.GetCurrentTurn() != Player1 {
		t.Error("turn should pass back to Player1")
	}
}

func TestSkipTurn_AlternatesCurrentTurn(t *testing.T) {
	g := setupBattleGame(t)

	if g.GetCurrentTurn() != Player1 {
		t.Fatal("initial turn should be Player1")
	}

	g.SkipTurn()
	if g.GetCurrentTurn() != Player2 {
		t.Error("after SkipTurn, should be Player2's turn")
	}

	g.SkipTurn()
	if g.GetCurrentTurn() != Player1 {
		t.Error("after second SkipTurn, should be Player1's turn")
	}
}

func TestSkipTurn_NoOpOutsideBattle(t *testing.T) {
	g := NewGame() // PhaseMenu
	g.SkipTurn()   // should not panic or change anything
	if g.GetCurrentTurn() != Player1 {
		t.Error("SkipTurn outside battle should not change turn")
	}
}

func TestThreadSafeGetters(t *testing.T) {
	g := setupBattleGame(t)

	// Verify getters return correct values
	if g.GetPhase() != PhaseBattle {
		t.Errorf("GetPhase() = %v, want PhaseBattle", g.GetPhase())
	}
	if g.GetCurrentTurn() != Player1 {
		t.Errorf("GetCurrentTurn() = %v, want Player1", g.GetCurrentTurn())
	}
	board := g.GetBoard(Player1)
	if board == nil {
		t.Error("GetBoard(Player1) should not be nil")
	}
	stats := g.GetStats(Player1)
	if stats == nil {
		t.Error("GetStats(Player1) should not be nil")
	}
	if g.IsGameOver() {
		t.Error("IsGameOver() should be false during battle")
	}
}

// ---------------------------------------------------------------------------
// AI tests
// ---------------------------------------------------------------------------

func TestRandomPlacement_PlacesAllFiveShips(t *testing.T) {
	b := NewBoard()
	if err := RandomPlacement(b); err != nil {
		t.Fatalf("RandomPlacement failed: %v", err)
	}
	if len(b.Ships) != 5 {
		t.Errorf("expected 5 ships, got %d", len(b.Ships))
	}
}

func TestRandomPlacement_ValidBoard(t *testing.T) {
	// Run multiple times to catch nondeterministic issues
	for i := 0; i < 20; i++ {
		b := NewBoard()
		if err := RandomPlacement(b); err != nil {
			t.Fatalf("iteration %d: RandomPlacement failed: %v", i, err)
		}

		// Verify no cell is claimed by more than one ship
		occupied := make(map[Coord]ShipType)
		for _, ship := range b.Ships {
			for _, c := range ship.Cells() {
				if existing, found := occupied[c]; found {
					t.Errorf("iteration %d: cell %v claimed by both %v and %v", i, c, existing, ship.Type)
				}
				occupied[c] = ship.Type
			}
		}

		// Verify all cells are within bounds
		for _, ship := range b.Ships {
			for _, c := range ship.Cells() {
				if !IsValidCoord(c) {
					t.Errorf("iteration %d: ship %v has out-of-bounds cell %v", i, ship.Type, c)
				}
			}
		}

		// Verify total occupied cells = sum of ship sizes
		totalCells := 0
		for _, st := range AllShipTypes() {
			totalCells += ShipSize(st)
		}
		if len(occupied) != totalCells {
			t.Errorf("iteration %d: expected %d occupied cells, got %d", i, totalCells, len(occupied))
		}
	}
}

func TestRandomShot_ReturnsUnshotCoordinate(t *testing.T) {
	b := NewBoard()

	coord, err := RandomShot(b)
	if err != nil {
		t.Fatalf("RandomShot failed: %v", err)
	}
	if !IsValidCoord(coord) {
		t.Errorf("RandomShot returned out-of-bounds coord: %v", coord)
	}
	cell := b.Cells[coord.Row][coord.Col]
	if cell == CellHit || cell == CellMiss {
		t.Error("RandomShot should return an unshot coordinate")
	}
}

func TestRandomShot_ErrorsWhenNoCellsAvailable(t *testing.T) {
	b := NewBoard()

	// Mark every cell as shot (miss)
	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			b.Cells[r][c] = CellMiss
		}
	}

	_, err := RandomShot(b)
	if err == nil {
		t.Error("RandomShot should error when no cells are available")
	}
}

func TestRandomShot_SkipsHitAndMiss(t *testing.T) {
	b := NewBoard()

	// Fill all but one cell
	for r := 0; r < BoardSize; r++ {
		for c := 0; c < BoardSize; c++ {
			b.Cells[r][c] = CellMiss
		}
	}
	// Leave exactly one cell open
	b.Cells[7][3] = CellEmpty

	coord, err := RandomShot(b)
	if err != nil {
		t.Fatalf("RandomShot failed: %v", err)
	}
	if coord.Row != 7 || coord.Col != 3 {
		t.Errorf("RandomShot = %v, want {7, 3} (only available cell)", coord)
	}
}

// ---------------------------------------------------------------------------
// State tests
// ---------------------------------------------------------------------------

func TestPhase_String(t *testing.T) {
	tests := []struct {
		phase Phase
		want  string
	}{
		{PhaseMenu, "Menu"},
		{PhaseWaiting, "Waiting"},
		{PhasePlacement, "Placement"},
		{PhaseBattle, "Battle"},
		{PhaseGameOver, "Game Over"},
		{Phase(99), "Unknown"},
	}
	for _, tt := range tests {
		if got := tt.phase.String(); got != tt.want {
			t.Errorf("Phase(%d).String() = %q, want %q", tt.phase, got, tt.want)
		}
	}
}

func TestOpponent_ReturnsOtherRole(t *testing.T) {
	if Opponent(Player1) != Player2 {
		t.Error("Opponent(Player1) should be Player2")
	}
	if Opponent(Player2) != Player1 {
		t.Error("Opponent(Player2) should be Player1")
	}
}

func TestOpponent_MethodForm(t *testing.T) {
	if Player1.Opponent() != Player2 {
		t.Error("Player1.Opponent() should be Player2")
	}
	if Player2.Opponent() != Player1 {
		t.Error("Player2.Opponent() should be Player1")
	}
}

func TestGameStats_Accuracy(t *testing.T) {
	stats := &GameStats{ShotsFired: 10, ShotsHit: 7}
	got := stats.Accuracy()
	want := 0.7

	if got != want {
		t.Errorf("Accuracy() = %f, want %f", got, want)
	}
}

func TestGameStats_Accuracy_NoShotsFired(t *testing.T) {
	stats := &GameStats{}
	if stats.Accuracy() != 0 {
		t.Errorf("Accuracy() with no shots = %f, want 0", stats.Accuracy())
	}
}

func TestShipType_String(t *testing.T) {
	tests := []struct {
		st   ShipType
		want string
	}{
		{Carrier, "Carrier"},
		{Battleship, "Battleship"},
		{Cruiser, "Cruiser"},
		{Submarine, "Submarine"},
		{Destroyer, "Destroyer"},
		{ShipType(99), "Unknown"},
	}
	for _, tt := range tests {
		if got := tt.st.String(); got != tt.want {
			t.Errorf("ShipType(%d).String() = %q, want %q", tt.st, got, tt.want)
		}
	}
}
