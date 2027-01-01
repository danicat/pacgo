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

func TestMovePlayerRemovesDotUTF8(t *testing.T) {
	maze = []string{
		"####",
		"#★P.",
		"####",
	}
	player = sprite{row: 1, col: 2}
	numDots = 1
	score = 0

	movePlayer("RIGHT")
	if player.row != 1 || player.col != 3 {
		t.Fatalf("expected player at (1,3), got (%d,%d)", player.row, player.col)
	}
	if numDots != 0 || score != 1 {
		t.Fatalf("expected numDots=0 score=1, got numDots=%d score=%d", numDots, score)
	}
	if maze[1] != "#★P " {
		t.Fatalf("expected UTF-8 row %q, got %q", "#★P ", maze[1])
	}
}
