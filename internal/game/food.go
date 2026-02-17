package game

func (g *Game) SpawnFood() {
	occupied := make(map[Point]bool, len(g.SnakeObject.Body))
	for _, p := range g.SnakeObject.Body {
		occupied[p] = true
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
	head := g.SnakeObject.Body[0]
	if head == g.Food {
		g.Score++
		g.SpawnFood()
		return true
	}
	return false
}
