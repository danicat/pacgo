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
		want int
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

func TestPathFinderWalkAndGiveDirection(t *testing.T) {
	// Maze with an obstacle forcing a detour around a wall.
	maze = []string{
		"#######",
		"#  #  #",
		"#  #  #",
		"#     #",
		"#######",
	}

	var pf PathFinder
	start := Point{1, 1}
	target := Point{1, 5}
	path := pf.walk(start, target)
	if len(path) == 0 {
		t.Fatal("expected non-empty path around wall, got empty")
	}
	if path[0] != target {
		t.Fatalf("expected path[0] to be target %v, got %v", target, path[0])
	}

	c := NewChaser(start.row, start.col, "C")
	dirs := c.find(start, target)
	if len(dirs) != len(path) {
		t.Fatalf("expected %d directions, got %d (%v)", len(path), len(dirs), dirs)
	}

	// Follow the returned directions and verify we reach the target legally.
	cur := start
	for _, d := range dirs {
		next := makeMove(cur, d)
		if next == cur {
			t.Fatalf("chaser hit a wall or failed to move from %v with dir %q", cur, d)
		}
		cur = next
	}
	if cur != target {
		t.Fatalf("expected following directions %v to reach %v, ended at %v", dirs, target, cur)
	}

	// Start == target returns empty path.
	if empty := pf.walk(start, start); len(empty) != 0 {
		t.Fatalf("expected empty path when start == target, got %v", empty)
	}

	// Cardinal and invalid giveDirection checks.
	dirTests := []struct {
		curr, dest Point
		want       string
	}{
		{Point{2, 2}, Point{1, 2}, "UP"},
		{Point{2, 2}, Point{3, 2}, "DOWN"},
		{Point{2, 2}, Point{2, 1}, "LEFT"},
		{Point{2, 2}, Point{2, 3}, "RIGHT"},
		{Point{2, 2}, Point{2, 2}, "NOP"},
		{Point{1, 1}, Point{3, 5}, "NOP"},
	}
	for _, tc := range dirTests {
		if got := giveDirection(tc.curr, tc.dest); got != tc.want {
			t.Fatalf("giveDirection(%v, %v) = %q, want %q", tc.curr, tc.dest, got, tc.want)
		}
	}
}

func TestPlayerMovementAndUTF8DotRemoval(t *testing.T) {
	maze = []string{
		"#####",
		"#★P.X",
		"#####",
	}
	numDots = 1
	p := NewPlayer(1, 2, 1, "P")

	// Hitting a wall keeps position unchanged.
	p.movePlayer("UP")
	if p.position != (Point{1, 2}) {
		t.Fatalf("expected wall collision to keep player at (1,2), got %v", p.position)
	}

	// Moving right eats the dot without corrupting the multi-byte UTF-8 rune.
	p.movePlayer("RIGHT")
	if p.position != (Point{1, 3}) || numDots != 0 || p.score != 1 {
		t.Fatalf("unexpected state after eating dot: pos=%v numDots=%d score=%d", p.position, numDots, p.score)
	}
	if maze[1] != "#★P X" {
		t.Fatalf("expected maze row %q, got %q", "#★P X", maze[1])
	}

	// Moving right again eats the pill.
	p.movePlayer("RIGHT")
	if p.position != (Point{1, 4}) || p.score != 11 {
		t.Fatalf("unexpected state after eating pill: pos=%v score=%d", p.position, p.score)
	}
	if maze[1] != "#★P  " {
		t.Fatalf("expected maze row %q, got %q", "#★P  ", maze[1])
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
		{name: "buffered multiple arrows uses latest", data: []byte{0x1b, '[', 'A', 0x1b, '[', 'C'}, want: "RIGHT"},
		{name: "truncated escape", data: []byte{0x1b, '['}, want: ""},
		{name: "unknown key", data: []byte("x"), want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseInput(tc.data); got != tc.want {
				t.Fatalf("parseInput(%x) = %q, want %q", tc.data, got, tc.want)
			}
		})
	}
}
