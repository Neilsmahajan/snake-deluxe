package game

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
			g.Powerups = p
			return
		}
	}
}

func (g *Game) CheckPowerupCollision() bool {
	for _, snake := range g.SnakeObjects {
		head := snake.Body[0]
		if head == g.Powerups {
			g.SpawnPowerup()
			return true
		}
	}
	return false
}
