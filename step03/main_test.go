package main

import (
	"os"
	"path/filepath"
	"testing"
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
		{name: "missing player marker", content: "###\n# #\n###\n"},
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

func TestMakeMoveAndParseInput(t *testing.T) {
	maze = []string{
		"# #",
		" P ",
		"# #",
	}

	if r, c := makeMove(1, 1, "UP"); r != 0 || c != 1 {
		t.Fatalf("expected (0,1), got (%d,%d)", r, c)
	}
	if r, c := makeMove(0, 1, "LEFT"); r != 0 || c != 1 {
		t.Fatalf("expected wall to block move at (0,1), got (%d,%d)", r, c)
	}
	if r, c := makeMove(1, 0, "LEFT"); r != 1 || c != 2 {
		t.Fatalf("expected horizontal wrap to (1,2), got (%d,%d)", r, c)
	}

	if got := parseInput([]byte{0x1b}); got != "ESC" {
		t.Fatalf("expected ESC, got %q", got)
	}
	if got := parseInput([]byte{0x1b, '[', 'A', 0x1b, '[', 'D'}); got != "LEFT" {
		t.Fatalf("expected latest buffered arrow LEFT, got %q", got)
	}
}
