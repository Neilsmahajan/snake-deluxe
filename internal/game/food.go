package game

func (g *Game) SpawnFood() {
	occupied := make(map[Point]bool)
	for _, snake := range g.SnakeObjects {
		for _, p := range snake.Body {
			occupied[p] = true
		}
	}

	for {
		p := Point{X: g.random.Intn(g.Width), Y: g.random.Intn(g.Height)}
		if !occupied[p] {
			g.Food = p
			return
		}
	}
}

func (g *Game) CheckFoodCollision() bool {
	for _, snake := range g.SnakeObjects {
		head := snake.Body[0]
		if head == g.Food {
			snake.GrowCounter++
			snake.Score++
			g.SpawnFood()
			return true
		}
	}
	return false
}
