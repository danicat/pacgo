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

func TestMakeMoveWrapAround(t *testing.T) {
	maze = []string{
		"   ",
		" P ",
		"   ",
	}

	// Moving DOWN from row 1 must reach bottom row 2 (not wrap early).
	r, c := makeMove(1, 1, "DOWN")
	if r != 2 || c != 1 {
		t.Fatalf("expected (2,1), got (%d,%d)", r, c)
	}

	// Moving DOWN from bottom row 2 must wrap to row 0.
	r, c = makeMove(2, 1, "DOWN")
	if r != 0 || c != 1 {
		t.Fatalf("expected (0,1), got (%d,%d)", r, c)
	}

	// Moving UP from top row 0 must wrap to bottom row 2.
	r, c = makeMove(0, 1, "UP")
	if r != 2 || c != 1 {
		t.Fatalf("expected (2,1), got (%d,%d)", r, c)
	}

	// Horizontal wrap-around.
	r, c = makeMove(1, 0, "LEFT")
	if r != 1 || c != 2 {
		t.Fatalf("expected (1,2), got (%d,%d)", r, c)
	}
	r, c = makeMove(1, 2, "RIGHT")
	if r != 1 || c != 0 {
		t.Fatalf("expected (1,0), got (%d,%d)", r, c)
	}
}
