package game

import "time"

type Game struct {
	Width       int
	Height      int
	Speed       time.Duration
	Multiplayer bool
	Powerups    bool
	snake       *Snake
}

func NewGame(width, height int, speed time.Duration, multiplayer, powerups bool) *Game {
	return &Game{
		Width:       width,
		Height:      height,
		Speed:       speed,
		Multiplayer: multiplayer,
		Powerups:    powerups,
	}
}

func (g *Game) Tick() {
	g.snake.MoveSnake()
	// TODO: Add collision detection
}

func (g *Game) Init() {
	g.snake = NewSnake(Point{X: g.Width / 2, Y: g.Height / 2}, Right)
}

func (g *Game) Snake() *Snake {
	return g.snake
}
