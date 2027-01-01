# Step XX: Endgame

This is an experimental step which is not part of the tutorial sequence. I use step XX to advance the implementation faster and see possible paths to take the tutorial forward.

Use the code here at your own risk.

## Overview

The following are the modifications made to the code after the last official step.

## Task ??: Make the frame rate configurable

`config.json` accepts a `frame_rate` field (an `int` in frames per second). In `loadConfig`, omitted values default to `5` FPS and out-of-range values are clamped to `[1, 60]` FPS so `time.NewTicker(time.Second / time.Duration(cfg.FrameRate))` never panics on zero or negative intervals or busy-spins at extreme rates. The game loop calls `defer ticker.Stop()` to release the ticker cleanly on exit, and `main` installs an `os/signal` handler for `os.Interrupt` and `syscall.SIGTERM` so `Ctrl+C` always restores normal terminal mode.

## Task ??: Split main.go into multiple files

The code is organized by responsibility across `main.go`, `screen.go`, `sprite.go`, `player.go`, `ghost.go`, and `chaser.go`. `loadMaze` validates `scanner.Err()`, rejects empty or uneven mazes, and returns an error if the player start marker (`'P'`) is missing so `player` is never `nil`.

## Task ??: Refactor Player and Ghosts as Sprites

Every game character implements the `Sprite` interface (`Move()`, `Pos() (int, int)`, `Img() string`).

Instead of spawning a goroutine for every sprite on every tick (which causes data races on shared game state and leaks blocking `os.Stdin.Read` goroutines when no key is pressed), `main` starts a **single** keyboard reader goroutine (`startInputReader`) that sends keystrokes over a channel and closes it cleanly on read error or end-of-file. Each frame, the game loop calls `s.Move()` synchronously on every sprite, and `Player.Move()` uses a non-blocking `select` to consume the latest input without blocking the loop. `Player.Kill()` guards against `lives <= 0` so simultaneous hits never drive lives negative.

## Current

The following modifications are work in progress (partial code may be committed)

## Task ??: Use A* path finding algorithm to chase the player

`Chaser` embeds `Ghost` and uses A* pathfinding (`PathFinder.walk`) to pursue the player:

- **Wrapped-edge heuristic (`distance`)**: Because the maze wraps horizontally and vertically at the edges, `distance` computes the shorter of the direct and wrapped Manhattan distances along each axis. Keeping the heuristic admissible ensures A* finds true shortest paths through wrap-around tunnels.
- **Wrapped-edge movement (`giveDirection`)**: Translating two adjacent path points into `"UP"`, `"DOWN"`, `"LEFT"`, or `"RIGHT"` recognizes steps that cross from `0` to `width-1` (or `height-1`) and back.
- **Empty-path guard (`drawDirection`)**: If the chaser is already on the player or the target is unreachable, `find` returns an empty slice and `drawDirection` returns `"NOP"` instead of panicking on `c.path[0]`.

## Task ??: Add automated tests

`main_test.go` covers maze validation, frame-rate clamping, player movement and UTF-8 rune-safe dot removal, buffered arrow-key input parsing, A* pathfinding walks, and chase direction logic. Run the full suite with:

```sh
go test -race -v ./...
```

## Future

The following modifications are on the roadmap but have not been implemented yet.

## Task ??: Add power up mechanics
## Task ??: Add animations
## Task ??: Add support for multiple players
## Task ??: Add support for real graphics (SDL)
## Task ??: Add support for real graphics (Ebiten)