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
			g.Food[p] = false
			return
		}
	}
}

func (g *Game) CheckFoodCollision() bool {
	for _, snake := range g.SnakeObjects {
		head := snake.Body[0]
		for food, _ := range g.Food {
			if head == food {
				snake.GrowCounter++
				snake.Score++
				delete(g.Food, food)
				g.SpawnFood()
				return true
			}
		}
	}
	return false
}

func (g *Game) DeleteAllFood() {
	for food, _ := range g.Food {
		delete(g.Food, food)
	}
}
