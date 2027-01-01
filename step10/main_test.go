package main

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestLoadMazeValidation(t *testing.T) {
	if err := loadMaze("maze01.txt"); err != nil {
		t.Fatalf("expected default maze01.txt to load, got error: %v", err)
	}

	tests := []struct {
		name    string
		content string
	}{
		{name: "empty file", content: ""},
		{name: "uneven rows", content: "###\n#P\n###\n"},
		{name: "missing player marker", content: "###\n#G#\n###\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "maze.txt")
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write temp maze: %v", err)
			}
			if err := loadMaze(path); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestMakeMoveBottomEdgeWrapAround(t *testing.T) {
	maze = []string{
		"   ",
		" P ",
		"   ",
	}

	r, c := makeMove(1, 1, "DOWN")
	if r != 2 || c != 1 {
		t.Fatalf("expected (2,1), got (%d,%d)", r, c)
	}
	r, c = makeMove(2, 1, "DOWN")
	if r != 0 || c != 1 {
		t.Fatalf("expected (0,1), got (%d,%d)", r, c)
	}
}

func TestMakeMoveWallsAndWrapAround(t *testing.T) {
	maze = []string{
		"# #",
		" P ",
		"# #",
	}

	tests := []struct {
		name           string
		row, col       int
		dir            string
		wantRow, wantC int
	}{
		{name: "move up", row: 1, col: 1, dir: "UP", wantRow: 0, wantC: 1},
		{name: "wrap up", row: 0, col: 1, dir: "UP", wantRow: 2, wantC: 1},
		{name: "wrap left", row: 1, col: 0, dir: "LEFT", wantRow: 1, wantC: 2},
		{name: "wrap right", row: 1, col: 2, dir: "RIGHT", wantRow: 1, wantC: 0},
		{name: "blocked by wall", row: 0, col: 1, dir: "LEFT", wantRow: 0, wantC: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotR, gotC := makeMove(tc.row, tc.col, tc.dir)
			if gotR != tc.wantRow || gotC != tc.wantC {
				t.Fatalf("makeMove(%d,%d,%q) = (%d,%d), want (%d,%d)", tc.row, tc.col, tc.dir, gotR, gotC, tc.wantRow, tc.wantC)
			}
		})
	}
}

func TestMovePlayerRemovesDotUTF8(t *testing.T) {
	defer stopPillTimer()
	maze = []string{
		"#####",
		"#★P.X",
		"#####",
	}
	player = sprite{row: 1, col: 2, startRow: 1, startCol: 2}
	numDots = 1
	score = 0
	cfg.PillDurationSecs = 5

	movePlayer("RIGHT")
	if player.row != 1 || player.col != 3 {
		t.Fatalf("expected player at (1,3), got (%d,%d)", player.row, player.col)
	}
	if numDots != 0 || score != 1 {
		t.Fatalf("expected numDots=0 score=1, got numDots=%d score=%d", numDots, score)
	}
	if maze[1] != "#★P X" {
		t.Fatalf("expected UTF-8 row %q, got %q", "#★P X", maze[1])
	}

	movePlayer("RIGHT")
	if score != 11 {
		t.Fatalf("expected score=11 after pill, got %d", score)
	}
	if maze[1] != "#★P  " {
		t.Fatalf("expected UTF-8 row %q after pill, got %q", "#★P  ", maze[1])
	}
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{name: "esc", data: []byte{0x1b}, want: "ESC"},
		{name: "up", data: []byte{0x1b, '[', 'A'}, want: "UP"},
		{name: "down", data: []byte{0x1b, '[', 'B'}, want: "DOWN"},
		{name: "right", data: []byte{0x1b, '[', 'C'}, want: "RIGHT"},
		{name: "left", data: []byte{0x1b, '[', 'D'}, want: "LEFT"},
		{name: "buffered multiple arrows uses latest", data: []byte{0x1b, '[', 'A', 0x1b, '[', 'D'}, want: "LEFT"},
		{name: "truncated escape", data: []byte{0x1b, '['}, want: ""},
		{name: "regular key", data: []byte("q"), want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseInput(tc.data); got != tc.want {
				t.Fatalf("parseInput(%x) = %q, want %q", tc.data, got, tc.want)
			}
		})
	}
}

func TestLoadConfigPillDurationValidation(t *testing.T) {
	tests := []struct {
		name string
		json string
		want int
	}{
		{name: "missing defaults to 10", json: `{}`, want: defaultPillDurationSecs},
		{name: "zero defaults to 10", json: `{"pill_duration_secs": 0}`, want: defaultPillDurationSecs},
		{name: "negative defaults to 10", json: `{"pill_duration_secs": -5}`, want: defaultPillDurationSecs},
		{name: "positive preserved", json: `{"pill_duration_secs": 15}`, want: 15},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.json), 0o600); err != nil {
				t.Fatalf("write temp config: %v", err)
			}
			if err := loadConfig(path); err != nil {
				t.Fatalf("loadConfig failed: %v", err)
			}
			if cfg.PillDurationSecs != tc.want {
				t.Fatalf("expected PillDurationSecs=%d, got %d", tc.want, cfg.PillDurationSecs)
			}
		})
	}
}

func TestProcessCollisionsLastLifeNoDeadlockAndNoNegativeLives(t *testing.T) {
	maze = []string{
		"###",
		"#P#",
		"###",
	}
	player = sprite{row: 1, col: 1, startRow: 1, startCol: 1}
	ghosts = []*ghost{
		{position: sprite{row: 1, col: 1, startRow: 1, startCol: 1}, status: GhostStatusNormal},
		{position: sprite{row: 1, col: 1, startRow: 1, startCol: 1}, status: GhostStatusNormal},
	}
	lives = 1

	processCollisions()

	if lives != 0 {
		t.Fatalf("expected lives to be 0 after simultaneous hits on last life, got %d", lives)
	}

	// Verify read lock was released: acquiring write lock via updateGhosts must not deadlock.
	done := make(chan struct{})
	go func() {
		updateGhosts(ghosts, GhostStatusBlue)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock detected: ghostsStatusMx write lock blocked after losing last life")
	}

	if got := getGhostStatus(ghosts[0]); got != GhostStatusBlue {
		t.Fatalf("expected ghost status %q, got %q", GhostStatusBlue, got)
	}
}

func TestProcessPillNoRaceAndNoOrphanedGoroutines(t *testing.T) {
	defer stopPillTimer()

	ghosts = []*ghost{
		{position: sprite{row: 1, col: 1}, status: GhostStatusNormal},
		{position: sprite{row: 1, col: 2}, status: GhostStatusNormal},
	}
	cfg.PillDurationSecs = 10

	// Warm up runtime and capture baseline goroutines.
	runtime.GC()
	before := runtime.NumGoroutine()

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			processPill()
		}()
		go func() {
			defer wg.Done()
			_ = getGhostStatus(ghosts[0])
		}()
	}
	wg.Wait()
	stopPillTimer()

	runtime.GC()
	after := runtime.NumGoroutine()
	if after > before+2 {
		t.Fatalf("possible goroutine leak: before=%d after=%d", before, after)
	}
}
