package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadMazeValidation(t *testing.T) {
	origMaze := *mazeFile
	t.Cleanup(func() { *mazeFile = origMaze })

	*mazeFile = "maze01.txt"
	if err := loadMaze(); err != nil {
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
			*mazeFile = path
			if err := loadMaze(); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestLoadConfigFrameRateClamping(t *testing.T) {
	origCfg := *configFile
	t.Cleanup(func() { *configFile = origCfg })

	tests := []struct {
		name string
		json string
		want time.Duration
	}{
		{name: "zero defaults to 5", json: `{"frame_rate": 0}`, want: 5},
		{name: "negative clamped to 1", json: `{"frame_rate": -10}`, want: 1},
		{name: "too high clamped to 60", json: `{"frame_rate": 120}`, want: 60},
		{name: "in-range preserved", json: `{"frame_rate": 30}`, want: 30},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.json), 0o600); err != nil {
				t.Fatalf("write temp config: %v", err)
			}
			*configFile = path
			if err := loadConfig(); err != nil {
				t.Fatalf("loadConfig failed: %v", err)
			}
			if cfg.FrameRate != tc.want {
				t.Fatalf("expected FrameRate=%d, got %d", tc.want, cfg.FrameRate)
			}
		})
	}
}

func TestChaserWrappedEdgePathfinding(t *testing.T) {
	// Horizontal wrap: (1,0) to (1,4) is 1 step LEFT through the edge, vs 4 steps RIGHT.
	maze = []string{
		"#####",
		"     ",
		"#####",
	}
	if d := distance(Point{1, 0}, Point{1, 4}); d != 1 {
		t.Fatalf("expected wrapped horizontal distance 1, got %d", d)
	}
	if dir := giveDirection(Point{1, 0}, Point{1, 4}); dir != "LEFT" {
		t.Fatalf("expected LEFT across wrap edge, got %q", dir)
	}
	if dir := giveDirection(Point{1, 4}, Point{1, 0}); dir != "RIGHT" {
		t.Fatalf("expected RIGHT across wrap edge, got %q", dir)
	}

	c := NewChaser(1, 0, "C")
	dirs := c.find(Point{1, 0}, Point{1, 4})
	if len(dirs) != 1 || dirs[0] != "LEFT" {
		t.Fatalf("expected 1-step wrapped path [LEFT], got %v", dirs)
	}

	// Vertical wrap: (0,1) to (4,1) is 1 step UP through the edge.
	maze = []string{
		"# #",
		"# #",
		"# #",
		"# #",
		"# #",
	}
	if d := distance(Point{0, 1}, Point{4, 1}); d != 1 {
		t.Fatalf("expected wrapped vertical distance 1, got %d", d)
	}
	if dir := giveDirection(Point{0, 1}, Point{4, 1}); dir != "UP" {
		t.Fatalf("expected UP across wrap edge, got %q", dir)
	}
	if dir := giveDirection(Point{4, 1}, Point{0, 1}); dir != "DOWN" {
		t.Fatalf("expected DOWN across wrap edge, got %q", dir)
	}

	c = NewChaser(0, 1, "C")
	dirs = c.find(Point{0, 1}, Point{4, 1})
	if len(dirs) != 1 || dirs[0] != "UP" {
		t.Fatalf("expected 1-step wrapped path [UP], got %v", dirs)
	}
}

func TestChaserEmptyPathGuard(t *testing.T) {
	maze = []string{
		"#####",
		"#P#C#",
		"#####",
	}
	player = NewPlayer(1, 1, 1, "P")

	// Unreachable target must return NOP, not panic.
	c := NewChaser(1, 3, "C")
	if got := c.drawDirection(); got != "NOP" {
		t.Fatalf("expected NOP for unreachable target, got %q", got)
	}

	// Same tile as player must return NOP, not panic.
	cSame := NewChaser(1, 1, "C")
	if got := cSame.drawDirection(); got != "NOP" {
		t.Fatalf("expected NOP when already on target, got %q", got)
	}
}

func TestPlayerKillAndInputReader(t *testing.T) {
	maze = []string{
		"###",
		"# #",
		"###",
	}

	p := NewPlayer(1, 1, 1, "P")
	p.Kill()
	p.Kill()
	if p.lives != 0 {
		t.Fatalf("expected lives to stay at 0, got %d", p.lives)
	}

	// Input reader closes channel on EOF and player.Move stops the game cleanly.
	p2 := NewPlayer(1, 1, 1, "P")
	p2.input = startInputReader(strings.NewReader(""))
	deadline := time.Now().Add(time.Second)
	for p2.lives > 0 && time.Now().Before(deadline) {
		p2.Move()
		time.Sleep(5 * time.Millisecond)
	}
	if p2.lives != 0 {
		t.Fatalf("expected EOF to set player lives to 0, got %d", p2.lives)
	}

	// Input reader handles ESC and terminates cleanly.
	pr, pw := io.Pipe()
	defer pr.Close()
	ch := startInputReader(pr)
	if _, err := pw.Write([]byte{0x1b}); err != nil {
		t.Fatalf("write ESC: %v", err)
	}
	got, ok := <-ch
	if !ok || got != "ESC" {
		t.Fatalf("expected ESC from input reader, got (%q, %v)", got, ok)
	}
	// Channel should close immediately after ESC without blocking on pr.
	select {
	case _, stillOpen := <-ch:
		if stillOpen {
			t.Fatal("expected input channel to close after ESC")
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for input reader goroutine to exit after ESC")
	}
	_ = pw.Close()
}
