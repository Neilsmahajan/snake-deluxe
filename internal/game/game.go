package game

import (
	"math/rand"
	"time"
)

type Game struct {
	Width        int
	Height       int
	Speed        time.Duration
	Multiplayer  bool
	Powerups     bool
	SnakeObjects []*Snake
	GameState    GameState
	Food         Point
	Score        int
	random       *rand.Rand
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

func (g *Game) Init() {
	s1 := NewSnake(Point{X: g.Width / 2, Y: g.Height / 2}, Right)
	g.SnakeObjects = []*Snake{s1}
	if g.Multiplayer {
		s2 := NewSnake(Point{X: g.Width / 4, Y: g.Height / 4}, Right)
		g.SnakeObjects = append(g.SnakeObjects, s2)
	}
	g.GameState = Playing
	g.SpawnFood()
}

func (g *Game) Tick() {
	for _, snake := range g.SnakeObjects {
		snake.MoveSnake()
	}

	if g.collisionDetected() {
		g.GameState = GameOver
		return
	}

	g.CheckFoodCollision()
}

func (g *Game) Snake() *Snake {
	return g.SnakeObjects[0]
}

func (g *Game) collisionDetected() bool {
	for i, snake := range g.SnakeObjects {
		head := snake.Body[0]

		// Check wall collisions
		if head.X < 0 || head.X >= g.Width || head.Y < 0 || head.Y >= g.Height {
			return true
		}

		// Check self-collisions
		for j := 1; j < len(snake.Body); j++ {
			if head == snake.Body[j] {
				return true
			}
		}

		// Check collisions with other snakes
		for k, other := range g.SnakeObjects {
			if i == k {
				continue
			}
			for _, p := range other.Body {
				if head == p {
					return true
				}
			}
		}
	}
	return false
}
