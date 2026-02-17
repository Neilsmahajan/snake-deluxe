package game

import (
	"math/rand"
	"time"
)

type Game struct {
	Width       int
	Height      int
	Speed       time.Duration
	Multiplayer bool
	Powerups    bool
	SnakeObject *Snake
	GameState   GameState
	Food        Point
	Score       int
	random      *rand.Rand
}

func NewGame(width, height int, speed time.Duration, multiplayer, powerups bool) *Game {
	return &Game{
		Width:       width,
		Height:      height,
		Speed:       speed,
		Multiplayer: multiplayer,
		Powerups:    powerups,
		Score:       0,
		Food:        Point{},
		random:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *Game) Tick() {
	g.SnakeObject.MoveSnake()

	if g.collisionDetected() {
		g.GameState = GameOver
		return
	}

	if g.CheckFoodCollision() {
		g.SnakeObject.GrowCounter++
	}
}

func (g *Game) Init() {
	g.SnakeObject = NewSnake(Point{X: g.Width / 2, Y: g.Height / 2}, Right)
	g.GameState = Playing
	g.SpawnFood()
}

func (g *Game) Snake() *Snake {
	return g.SnakeObject
}

func (g *Game) collisionDetected() bool {
	snake := g.SnakeObject
	head := snake.Body[0]

	// Check wall collisions
	if head.X < 0 || head.X >= g.Width || head.Y < 0 || head.Y >= g.Height {
		return true
	}

	// Check self-collisions
	for i := 1; i < len(snake.Body); i++ {
		if head == snake.Body[i] {
			return true
		}
	}
	return false
}
