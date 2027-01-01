package main

import (
	"io"
	"log"
	"os"
)

// Player is the player character \o/
type Player struct {
	position Point
	origin   Point
	img      string
	lives    int
	score    int
	input    <-chan string
}

// NewPlayer creates a new player
func NewPlayer(row, col, lives int, img string) *Player {
	var p Player
	p.position = Point{row, col}
	p.origin = Point{row, col}
	p.lives = lives
	p.img = img
	return &p
}

func (p *Player) Pos() (row, col int) {
	row = p.position.row
	col = p.position.col
	return
}

func (p *Player) Img() string {
	return p.img
}

func (p *Player) Kill() {
	if p.lives <= 0 {
		return
	}
	p.lives--
	if p.lives > 0 {
		p.position = p.origin
	}
}

// Move processes player input
func (p *Player) Move() {
	if p.input == nil {
		return
	}
	select {
	case input, ok := <-p.input:
		if !ok || input == "ESC" {
			p.lives = 0
			return
		}
		p.movePlayer(input)
	default:
	}
}

func (p *Player) movePlayer(dir string) {
	p.position = makeMove(p.position, dir)
	row := p.position.row
	col := p.position.col

	removeDot := func(row, col int) {
		runes := []rune(maze[row])
		runes[col] = ' '
		maze[row] = string(runes)
	}

	switch []rune(maze[row])[col] {
	case '.':
		numDots--
		p.score++
		removeDot(row, col)
	case 'X':
		p.score += 10
		removeDot(row, col)
	}
}

func startInputReader(r io.Reader) <-chan string {
	ch := make(chan string, 1)
	go func() {
		defer close(ch)
		for {
			input, err := readInputFrom(r)
			if err != nil {
				log.Print("Error reading input:", err)
				return
			}
			ch <- input
			if input == "ESC" {
				return
			}
		}
	}()
	return ch
}

func readInput() (string, error) {
	return readInputFrom(os.Stdin)
}

func parseInput(data []byte) string {
	if len(data) == 1 && data[0] == 0x1b {
		return "ESC"
	}
	for i := len(data) - 3; i >= 0; i-- {
		if data[i] == 0x1b && data[i+1] == '[' {
			switch data[i+2] {
			case 'A':
				return "UP"
			case 'B':
				return "DOWN"
			case 'C':
				return "RIGHT"
			case 'D':
				return "LEFT"
			}
		}
	}
	return ""
}

func readInputFrom(r io.Reader) (string, error) {
	buffer := make([]byte, 100)

	cnt, err := r.Read(buffer)
	if err != nil {
		return "", err
	}

	return parseInput(buffer[:cnt]), nil
}
