# inter-face

Multiplayer SSH Battleship — Go + Bubbletea + Wish + Lip Gloss.

## Build & Run

```sh
go build ./...          # build
go vet ./...            # lint
go test ./...           # test
go test -race ./...     # test with race detector
go run .                # start server on :23234
ssh localhost -p 23234  # connect and play
```

Binary is named `battleship` when installed via Nix (`nix run github:Trevato/battleship-cli`).
The Go module produces `inter-face` — the flake renames it in `postInstall`.

## Architecture

Three-tier: **Manager** (singleton, matchmaking) → **Lobby** (per game, mutex-protected) → **Player** (tea.Program bridge per SSH session).

UI uses phase sub-models: Menu → Waiting → Placement → Battle → GameOver. Root model in `internal/ui/model.go` delegates to the active phase.

### Critical Pattern

Dispatch from UI → server **must** run async (`go func() { ... }()`). Synchronous dispatch deadlocks because `player.Send()` writes to the tea.Program channel, which blocks until `Update()` returns — but `Update()` is the caller. See `main.go:57`.

### Protocol

- **PlayerAction** (client → server): CreateGame, JoinGame, QuickMatch, PlaceShip, Ready, FireShot, Rematch, Quit
- **tea.Msg** types (server → client): GameCreated, OpponentJoined, StartPlacement, BattleStart, ShotResult, TurnStart, GameOver, etc.

## Key Files

- `main.go` — Wish SSH server, wires manager + dispatch
- `internal/game/` — Pure game logic, fully tested
- `internal/server/lobby.go` — Per-game orchestration, turn timer, disconnect handling
- `internal/server/manager.go` — Lobby creation, matchmaking queue, 4-char codes
- `internal/ui/model.go` — Root Bubbletea model, phase transitions
- `internal/ui/battle.go` — Most complex UI: dual boards, shot animation, game log

## Style

Catppuccin Mocha theme via `github.com/catppuccin/go`. All styles in `internal/ui/styles.go`.

## Deploy

Fly.io with TCP passthrough on port 22. SSH host keys on persistent volume at `/data/.ssh/`.
