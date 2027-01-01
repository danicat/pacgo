package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
)

var maze []string

func loadMaze(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	maze = nil
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		maze = append(maze, line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(maze) == 0 || len([]rune(maze[0])) == 0 {
		return errors.New("maze is empty")
	}
	width := len([]rune(maze[0]))
	for _, line := range maze {
		if len([]rune(line)) != width {
			return errors.New("maze rows must have equal length")
		}
	}

	return nil
}

func printScreen() {
	for _, line := range maze {
		fmt.Println(line)
	}
}

func main() {
	// initialize game

	// load resources
	err := loadMaze("maze01.txt")
	if err != nil {
		log.Println("failed to load maze:", err)
		return
	}

	// game loop
	for {
		// update screen
		printScreen()

		// process input

		// process movement

		// process collisions

		// check game over

		// Temp: break infinite loop
		break

		// repeat
	}
}
