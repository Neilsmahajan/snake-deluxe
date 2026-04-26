package game

import "time"

func (g *Game) SpawnPowerup() {
	occupied := make(map[Point]bool)
	for _, snake := range g.SnakeObjects {
		for _, p := range snake.Body {
			occupied[p] = true
		}
	}

	for {
		p := Point{X: g.random.Intn(g.Width), Y: g.random.Intn(g.Height)}
		if !occupied[p] {
			g.Powerups[p] = true
			return
		}
	}
}

func (g *Game) CheckPowerupCollision() bool {
	for _, snake := range g.SnakeObjects {
		head := snake.Body[0]
		for powerup, _ := range g.Powerups {
			if head == powerup {
				g.Speed = g.Speed * 2
				time.AfterFunc(5*time.Second, func() {
					g.Speed = g.Speed / 2
				})
				delete(g.Powerups, powerup)
				g.SpawnPowerup()
				return true
			}
		}

	}
	return false
}
