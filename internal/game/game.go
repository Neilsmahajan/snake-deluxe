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
	Powerups     map[Point]bool
	SnakeObjects []*Snake
	GameState    GameState
	Food         map[Point]bool
	random       *rand.Rand
	Winner       int
}

func NewGame(width, height int, speed time.Duration, multiplayer, powerups bool) *Game {
	newGame := &Game{
		Width:       width,
		Height:      height,
		Speed:       speed,
		Multiplayer: multiplayer,
		GameState:   Paused,
		Food:        make(map[Point]bool),
		random:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	if powerups {
		newGame.Powerups = make(map[Point]bool)
	}
	return newGame
}

func (g *Game) Init() {
	s1 := NewSnake(Point{X: g.Width / 2, Y: g.Height / 2}, Right)
	g.SnakeObjects = []*Snake{s1}
	if g.Multiplayer {
		s2 := NewSnake(Point{X: g.Width / 4, Y: g.Height / 4}, Right)
		g.SnakeObjects = append(g.SnakeObjects, s2)
	}
	g.Winner = 0
	if g.Powerups != nil {
		g.SpawnPowerup()
	}
	g.SpawnFood()
}

func (g *Game) Tick() {
	for _, snake := range g.SnakeObjects {
		if snake.ShouldMove() {
			snake.MoveSnake()
			if time.Now().After(snake.BoostUntil) {
				snake.MoveEveryNTicks = 2
			}
		}
	}

	if g.collisionDetected() {
		g.GameState = GameOver
		g.DeleteAllFood()
		g.DeleteAllPowerups()
		return
	}

	g.CheckFoodCollision()
	g.CheckPowerupCollision()
}

func (g *Game) Snake() *Snake {
	return g.SnakeObjects[0]
}

func (g *Game) collisionDetected() bool {
	diedThisTick := make([]bool, len(g.SnakeObjects))

	for i, snake := range g.SnakeObjects {
		if !snake.Alive {
			continue
		}
		head := snake.Body[0]

		// Check wall collisions
		if head.X < 0 || head.X >= g.Width || head.Y < 0 || head.Y >= g.Height {
			diedThisTick[i] = true
			continue
		}

		// Check self-collisions
		for j := 1; j < len(snake.Body); j++ {
			if head == snake.Body[j] {
				diedThisTick[i] = true
				break
			}
		}
		if diedThisTick[i] {
			continue
		}

		// Check collisions with other snakes
		for k, other := range g.SnakeObjects {
			if i == k {
				continue
			}
			for _, p := range other.Body {
				if head == p {
					diedThisTick[i] = true
					break
				}
			}
			if diedThisTick[i] {
				break
			}
		}
	}

	anyDied := false
	for i, died := range diedThisTick {
		if died {
			g.SnakeObjects[i].Alive = false
			anyDied = true
		}
	}

	if anyDied {
		g.determineWinner()
	}

	return anyDied
}

// determineWinner sets g.Winner based on which snakes are still alive.
// Winner > 0 means that player won (1-indexed). Winner == -1 means draw.
func (g *Game) determineWinner() {
	var alive []int
	for i, s := range g.SnakeObjects {
		if s.Alive {
			alive = append(alive, i)
		}
	}

	switch {
	case len(alive) == 1:
		g.Winner = alive[0] + 1
	case len(alive) == 0 && g.Multiplayer:
		// Both died on the same tick — higher score wins, else draw
		s0 := g.SnakeObjects[0].Score
		s1 := g.SnakeObjects[1].Score
		if s0 > s1 {
			g.Winner = 1
		} else if s1 > s0 {
			g.Winner = 2
		} else {
			g.Winner = -1 // draw
		}
	}
}
