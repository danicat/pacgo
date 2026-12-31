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
