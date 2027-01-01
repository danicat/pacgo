# Step 10: Ghosts with power ups!

In this lesson you will learn how to:

- Use a timer 
- When and how to use a Mutex lock

## Overview

In this lesson we will be adding support for the power up pill to the application. We will update the configuration with the new setups and add code to draw the pill in the maze. We will also manage the process after pacman swallows a pill and collides with a ghost. Finally, we will manipulate cases where pacman tries to swallow a pill while the previous one is active and how to tackle this.

## Task 01: Drawing the Pills
Before we even start we should update the configuration to support power up pills! So for both `config_noemoji.json` and `config.json` we have to add the `ghost_blue` (string) and the `pill_duration_secs` (int) configurations.
Accordingly we update our `config` struct (using `int` for `PillDurationSecs`, since JSON stores a whole number of seconds rather than a `time.Duration` in nanoseconds):
```go
const defaultPillDurationSecs = 10

type config struct {
    ...
	GhostBlue        string `json:"ghost_blue"`
	PillDurationSecs int    `json:"pill_duration_secs"`
}
```

In `loadConfig`, we also check that `cfg.PillDurationSecs` is positive and fall back to `defaultPillDurationSecs` if it is omitted or `<= 0`, so the power-up timer never fires immediately on a zero or negative duration.

## Task 02: Enable Pill swallowing
To enable the pill swallowing by pacman we should add another case in the `movePlayer` func for the pill case
```go
case 'X':
	score += 10
	removeDot(player.row, player.col)
	processPill()
```
Where `X` is the pill config character. 

Now, before moving to the `processPill` func, we should add some more code for the ghosts to support the 'Blue Ghosts'! We should add a new `GhostStatus` of string type which will hold the status of a ghost. The two statuses we have to support are the `Normal` and the `Blue`.


```go
type GhostStatus string

const (
	GhostStatusNormal GhostStatus = "Normal"
	GhostStatusBlue   GhostStatus = "Blue"
)
```

Now, each ghost should hold alongside with it's current position, the `initialPosition` where it will be spawned after it's been eaten by the pacman and it's current status.

```go
type ghost struct {
	position sprite
	status   GhostStatus
}
```
So, the `loadMaze` func will initially draw the ghosts with the `Normal` status and store it's initial position.

```go
ghosts = append(ghosts, &ghost{sprite{row, col, row, col}, GhostStatusNormal})
```

The `printScreen` func should be updated as well to support printing ghost of both types - Normal and Blue ghosts!

```go
for _, g := range ghosts {
	moveCursor(g.position.row, g.position.col)
	if g.status == GhostStatusNormal {
		fmt.Print(cfg.Ghost)
	} else if g.status == GhostStatusBlue {
		fmt.Print(cfg.GhostBlue)
	}
}
```

The last thing that has left is the `processPill` func we added just before. This func should change all Ghosts' status to `Blue` for the defined period by the `PillDurationSecs` config.
For the pill processing we are going to use a `Timer` from the [`time` package](https://pkg.go.dev/time). We will use `time.AfterFunc`, which schedules a callback function to run in its own goroutine after the specified duration and returns a `*time.Timer` that we can stop if needed.

```go
var pillTimer *time.Timer

func processPill() {
	updateGhosts(ghosts, GhostStatusBlue)
	duration := time.Duration(cfg.PillDurationSecs) * time.Second
	if duration <= 0 {
		duration = defaultPillDurationSecs * time.Second
	}
	pillTimer = time.AfterFunc(duration, func() {
		updateGhosts(ghosts, GhostStatusNormal)
	})
}
```

## Task 03: Support simultaneous pill swallowing
The `processPill` function we discussed just before has a simple issue. Imagine what can happen if pacman tries to swallow a power-up pill while another pill is still active! When the first pill's timer expires, all ghosts would turn back to `Normal` even though the second pill should still be active.

In order to overcome this, we stop any active timer before scheduling a new one. Using `time.AfterFunc` instead of blocking a goroutine on `<-pillTimer.C` is important here: `time.Timer.Stop()` cancels a timer without closing its channel `C`, so a goroutine blocked on `<-pillTimer.C` would wait forever and leak as an orphaned goroutine. With `time.AfterFunc`, stopping the timer cleanly cancels the pending callback with no blocked goroutine left behind.

## Task 04: Avoiding Race Conditions and Deadlocks
There are two concurrency hazards we need to guard against:

1. **Shared timer races and stale callbacks**: `pillTimer` is shared across calls to `processPill` and the timer callback goroutine. Reading or writing `pillTimer` outside a mutex causes a data race. In addition, if an earlier timer fires right as a second pill is swallowed, its callback could run after the new timer is installed and reset the ghosts too early.

To prevent both issues, we guard `pillTimer` and a `pillGeneration` counter with `pillMx` (`sync.Mutex`), and use `defer pillMx.Unlock()` so the lock is always released:

```go
var pillTimer *time.Timer
var pillGeneration int
var pillMx sync.Mutex

func processPill() {
	pillMx.Lock()
	defer pillMx.Unlock()

	updateGhosts(ghosts, GhostStatusBlue)
	if pillTimer != nil {
		pillTimer.Stop()
	}
	pillGeneration++
	gen := pillGeneration
	duration := time.Duration(cfg.PillDurationSecs) * time.Second
	if duration <= 0 {
		duration = defaultPillDurationSecs * time.Second
	}
	pillTimer = time.AfterFunc(duration, func() {
		pillMx.Lock()
		defer pillMx.Unlock()
		if gen != pillGeneration {
			return
		}
		updateGhosts(ghosts, GhostStatusNormal)
	})
}
```

We also add a `stopPillTimer` helper (called with `defer stopPillTimer()` in `main` and when the player loses a life) so no pending timer fires after a reset or game exit.

2. **Ghost status races and safe read-lock cleanup**: Another race condition arises when the game loop reads a ghost's status while a timer callback updates it. We protect ghost status with `var ghostsStatusMx sync.RWMutex`: multiple readers can hold `RLock()` simultaneously, while writers acquire an exclusive `Lock()`.

```go
var ghostsStatusMx sync.RWMutex

func getGhostStatus(g *ghost) GhostStatus {
	ghostsStatusMx.RLock()
	defer ghostsStatusMx.RUnlock()
	return g.status
}

func updateGhosts(ghosts []*ghost, ghostStatus GhostStatus) {
	ghostsStatusMx.Lock()
	defer ghostsStatusMx.Unlock()
	for _, g := range ghosts {
		g.status = ghostStatus
	}
}
```

Wrapping the read in `getGhostStatus` with `defer ghostsStatusMx.RUnlock()` is crucial for safe lock cleanup. If you call `RLock()` manually inside a collision loop and only call `RUnlock()` inside some branches (for example, forgetting to unlock when the player loses their last life and `lives` reaches `0`), the read lock stays held forever and the next `updateGhosts` call will **deadlock** waiting for `Lock()`. Using a small helper with `defer` keeps the critical section short and guarantees the lock is released on every code path before calling `updateGhosts`.

Now we have a more challenging pacman! Happy gaming/coding! :)

## Running the Automated Tests

Before wrapping up, try running the unit tests for this step (or the whole repository) with Go's race detector enabled:

```sh
$ go test -race ./...
```

The `-race` flag instruments memory accesses at runtime so Go will immediately report any unsynchronized concurrent reads or writes.

## That's All Folks!

Congratulations! You've completed all the steps of the tutorial.

But your journey must not end here. If you are interested in contributing with a new step, have a look at the [TODO list](../TODO.md) or any open issues and submit a PR!
