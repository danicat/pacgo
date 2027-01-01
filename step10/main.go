package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/danicat/simpleansi"
)

var (
	configFile = flag.String("config-file", "config.json", "path to custom configuration file")
	mazeFile   = flag.String("maze-file", "maze01.txt", "path to a custom maze file")
)

type sprite struct {
	row      int
	col      int
	startRow int
	startCol int
}

type ghost struct {
	position sprite
	status   GhostStatus
}

type GhostStatus string

const (
	GhostStatusNormal GhostStatus = "Normal"
	GhostStatusBlue   GhostStatus = "Blue"
)

var ghostsStatusMx sync.RWMutex
var pillMx sync.Mutex

const defaultPillDurationSecs = 10

type config struct {
	Player           string `json:"player"`
	Ghost            string `json:"ghost"`
	GhostBlue        string `json:"ghost_blue"`
	Wall             string `json:"wall"`
	Dot              string `json:"dot"`
	Pill             string `json:"pill"`
	Death            string `json:"death"`
	Space            string `json:"space"`
	UseEmoji         bool   `json:"use_emoji"`
	PillDurationSecs int    `json:"pill_duration_secs"`
}

var cfg config
var player sprite
var ghosts []*ghost
var maze []string
var score int
var numDots int
var lives = 3

func loadConfig(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	cfg = config{}
	decoder := json.NewDecoder(f)
	err = decoder.Decode(&cfg)
	if err != nil {
		return err
	}

	if cfg.PillDurationSecs <= 0 {
		cfg.PillDurationSecs = defaultPillDurationSecs
	}

	return nil
}

func loadMaze(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	maze = nil
	ghosts = nil
	numDots = 0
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

	playerFound := false
	for row, line := range maze {
		for col, char := range []rune(line) {
			switch char {
			case 'P':
				player = sprite{row, col, row, col}
				playerFound = true
			case 'G':
				ghosts = append(ghosts, &ghost{sprite{row, col, row, col}, GhostStatusNormal})
			case '.':
				numDots++
			}
		}
	}
	if !playerFound {
		return errors.New("maze does not contain a player start marker ('P')")
	}

	return nil
}

func moveCursor(row, col int) {
	if cfg.UseEmoji {
		simpleansi.MoveCursor(row, col*2)
	} else {
		simpleansi.MoveCursor(row, col)
	}
}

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

	moveCursor(player.row, player.col)
	fmt.Print(cfg.Player)

	ghostsStatusMx.RLock()
	for _, g := range ghosts {
		moveCursor(g.position.row, g.position.col)
		if g.status == GhostStatusNormal {
			fmt.Print(cfg.Ghost)
		} else if g.status == GhostStatusBlue {
			fmt.Print(cfg.GhostBlue)
		}
	}
	ghostsStatusMx.RUnlock()

	moveCursor(len(maze)+1, 0)

	livesRemaining := strconv.Itoa(lives) //converts lives int to a string
	if cfg.UseEmoji {
		livesRemaining = getLivesAsEmoji()
	}

	fmt.Println("Score:", score, "\tLives:", livesRemaining)
}

// concatenate the correct number of player emojis based on lives
func getLivesAsEmoji() string {
	buf := bytes.Buffer{}
	for i := lives; i > 0; i-- {
		buf.WriteString(cfg.Player)
	}
	return buf.String()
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

func readInput() (string, error) {
	buffer := make([]byte, 100)

	cnt, err := os.Stdin.Read(buffer)
	if err != nil {
		return "", err
	}

	return parseInput(buffer[:cnt]), nil
}

func makeMove(oldRow, oldCol int, dir string) (newRow, newCol int) {
	newRow, newCol = oldRow, oldCol
	width := len([]rune(maze[0]))

	switch dir {
	case "UP":
		newRow = newRow - 1
		if newRow < 0 {
			newRow = len(maze) - 1
		}
	case "DOWN":
		newRow = newRow + 1
		if newRow == len(maze) {
			newRow = 0
		}
	case "RIGHT":
		newCol = newCol + 1
		if newCol == width {
			newCol = 0
		}
	case "LEFT":
		newCol = newCol - 1
		if newCol < 0 {
			newCol = width - 1
		}
	}

	if []rune(maze[newRow])[newCol] == '#' {
		newRow = oldRow
		newCol = oldCol
	}

	return
}

func movePlayer(dir string) {
	player.row, player.col = makeMove(player.row, player.col, dir)

	removeDot := func(row, col int) {
		runes := []rune(maze[row])
		runes[col] = ' '
		maze[row] = string(runes)
	}

	switch []rune(maze[player.row])[player.col] {
	case '.':
		numDots--
		score++
		removeDot(player.row, player.col)
	case 'X':
		score += 10
		removeDot(player.row, player.col)
		processPill()
	}
}

func getGhostStatus(g *ghost) GhostStatus {
	ghostsStatusMx.RLock()
	defer ghostsStatusMx.RUnlock()
	return g.status
}

func updateGhosts(ghosts []*ghost, ghostStatus GhostStatus) {
	ghostsStatusMx.Lock()
	defer ghostsStatusMx.Unlock()
	for _, g := range ghosts {
		g.status = ghostStatus
	}
}

var pillTimer *time.Timer
var pillGeneration int

func processPill() {
	pillMx.Lock()
	defer pillMx.Unlock()

	updateGhosts(ghosts, GhostStatusBlue)
	if pillTimer != nil {
		pillTimer.Stop()
	}
	pillGeneration++
	gen := pillGeneration
	duration := time.Duration(cfg.PillDurationSecs) * time.Second
	if duration <= 0 {
		duration = defaultPillDurationSecs * time.Second
	}
	pillTimer = time.AfterFunc(duration, func() {
		pillMx.Lock()
		defer pillMx.Unlock()
		if gen != pillGeneration {
			return
		}
		updateGhosts(ghosts, GhostStatusNormal)
	})
}

func stopPillTimer() {
	pillMx.Lock()
	defer pillMx.Unlock()
	pillGeneration++
	if pillTimer != nil {
		pillTimer.Stop()
		pillTimer = nil
	}
}

func processCollisions() {
	for _, g := range ghosts {
		if player.row == g.position.row && player.col == g.position.col {
			status := getGhostStatus(g)
			if status == GhostStatusNormal {
				lives = lives - 1
				if lives > 0 {
					moveCursor(player.row, player.col)
					fmt.Print(cfg.Death)
					moveCursor(len(maze)+2, 0)
					stopPillTimer()
					updateGhosts(ghosts, GhostStatusNormal)
					time.Sleep(1000 * time.Millisecond) //dramatic pause before resetting player position
					player.row, player.col = player.startRow, player.startCol
				}
				break
			} else if status == GhostStatusBlue {
				updateGhosts([]*ghost{g}, GhostStatusNormal)
				g.position.row, g.position.col = g.position.startRow, g.position.startCol
			}
		}
	}
}

var directions = []string{"UP", "DOWN", "RIGHT", "LEFT"}

func drawDirection() string {
	return directions[rand.Intn(len(directions))]
}

func moveGhosts() {
	for _, g := range ghosts {
		dir := drawDirection()
		g.position.row, g.position.col = makeMove(g.position.row, g.position.col, dir)
	}
}

func initialise() {
	cbTerm := exec.Command("stty", "cbreak", "-echo")
	cbTerm.Stdin = os.Stdin

	err := cbTerm.Run()
	if err != nil {
		log.Fatalln("unable to activate cbreak mode:", err)
	}
}

func cleanup() {
	cookedTerm := exec.Command("stty", "-cbreak", "echo")
	cookedTerm.Stdin = os.Stdin

	err := cookedTerm.Run()
	if err != nil {
		log.Println("unable to restore cooked mode:", err)
	}
}

func main() {
	flag.Parse()

	// initialize game
	initialise()
	defer cleanup()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sig)
	go func() {
		<-sig
		cleanup()
		os.Exit(0)
	}()

	// load resources
	err := loadMaze(*mazeFile)
	if err != nil {
		log.Println("failed to load maze:", err)
		return
	}

	err = loadConfig(*configFile)
	if err != nil {
		log.Println("failed to load configuration:", err)
		return
	}

	// process input (async)
	input := make(chan string)
	go func(ch chan<- string) {
		for {
			input, err := readInput()
			if err != nil {
				log.Print("error reading input:", err)
				ch <- "ESC"
				return
			}
			ch <- input
		}
	}(input)

	// game loop
	defer stopPillTimer()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		// process movement
		select {
		case inp := <-input:
			if inp == "ESC" {
				lives = 0
			}
			movePlayer(inp)
		default:
		}

		moveGhosts()

		// process collisions
		processCollisions()

		// update screen
		printScreen()

		// check game over
		if numDots == 0 || lives <= 0 {
			if lives <= 0 {
				moveCursor(player.row, player.col)
				fmt.Print(cfg.Death)
				moveCursor(player.startRow, max(0, player.startCol-1))
				fmt.Print("GAME OVER")
				moveCursor(len(maze)+2, 0)
			}
			break
		}

		// repeat
		<-ticker.C
	}
}
