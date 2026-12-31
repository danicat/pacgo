package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/danicat/simpleansi"
)

const (
	defaultFrameRate time.Duration = 5
	minFrameRate     time.Duration = 1
	maxFrameRate     time.Duration = 60
)

var (
	configFile = flag.String("config-file", "config.json", "path to custom configuration file")
	mazeFile   = flag.String("maze-file", "maze01.txt", "path to a custom maze file")
)

var player *Player
var sprites []Sprite

// Config holds the emoji configuration
type Config struct {
	Player    string        `json:"player"`
	Ghost     string        `json:"ghost"`
	Wall      string        `json:"wall"`
	Dot       string        `json:"dot"`
	Pill      string        `json:"pill"`
	Death     string        `json:"death"`
	Space     string        `json:"space"`
	Chaser    string        `json:"chaser"`
	UseEmoji  bool          `json:"use_emoji"`
	FrameRate time.Duration `json:"frame_rate"`
}

var cfg Config

func loadConfig() error {
	f, err := os.Open(*configFile)
	if err != nil {
		return err
	}
	defer f.Close()

	cfg = Config{}
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		return err
	}

	// Default: 5 FPS, clamped to [1, 60] FPS
	if cfg.FrameRate == 0 {
		cfg.FrameRate = defaultFrameRate
	} else if cfg.FrameRate < minFrameRate {
		cfg.FrameRate = minFrameRate
	} else if cfg.FrameRate > maxFrameRate {
		cfg.FrameRate = maxFrameRate
	}

	return nil
}

func loadMaze() error {
	f, err := os.Open(*mazeFile)
	if err != nil {
		return err
	}
	defer f.Close()

	maze = nil
	sprites = nil
	player = nil
	numDots = 0
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		maze = append(maze, line)
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	if len(maze) == 0 || len(maze[0]) == 0 {
		return errors.New("maze is empty")
	}
	width := len(maze[0])
	for _, line := range maze {
		if len(line) != width {
			return errors.New("maze rows must have equal length")
		}
	}

	for row, line := range maze {
		for col, char := range line {
			switch char {
			case 'P':
				player = NewPlayer(row, col, 1, cfg.Player)
				sprites = append(sprites, player)
			case 'G':
				sprites = append(sprites, NewGhost(row, col, cfg.Ghost))
			case 'C':
				sprites = append(sprites, NewChaser(row, col, cfg.Chaser))
			case '.':
				numDots++
			}
		}
	}
	if player == nil {
		return errors.New("maze does not contain a player start marker ('P')")
	}

	return nil
}

var maze []string
var numDots int

func printScreen() {
	simpleansi.ClearScreen()
	for _, line := range maze {
		for _, chr := range line {
			switch chr {
			case '#':
				fmt.Print(simpleansi.WithBlueBackground(cfg.Wall))
			case '.':
				fmt.Print(cfg.Dot)
			case 'X':
				fmt.Print(cfg.Pill)
			default:
				fmt.Print(cfg.Space)
			}
		}
		fmt.Println()
	}

	for _, s := range sprites {
		moveCursor(s.Pos())
		fmt.Print(s.Img())
	}

	moveCursor(len(maze)+1, 0)
	fmt.Println("Score:", player.score, "\tLives:", player.lives)
}

func main() {
	flag.Parse()

	// initialise game
	initialise()
	defer cleanup()

	// load resources
	err := loadConfig()
	if err != nil {
		log.Println("Error loading configuration:", err)
		return
	}

	err = loadMaze()
	if err != nil {
		log.Println("Error loading maze:", err)
		return
	}

	// process input (async)
	player.input = startInputReader(os.Stdin)

	// game loop
	ticker := time.NewTicker(time.Second / cfg.FrameRate)
	defer ticker.Stop()

	for {
		// process movement
		for _, s := range sprites {
			s.Move()
		}

		// update screen
		printScreen()

		// check game over
		if numDots == 0 || player.lives <= 0 {
			if player.lives <= 0 {
				moveCursor(player.Pos())
				fmt.Print(cfg.Death)
				moveCursor(len(maze)+2, 0)
			}
			break
		}

		// wait before rendering next frame
		<-ticker.C
	}
}
