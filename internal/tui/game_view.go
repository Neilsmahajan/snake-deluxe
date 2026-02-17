package tui

const (
	borderHorizontal  = "─"
	borderVertical    = "│"
	borderTopLeft     = "┌"
	borderTopRight    = "┐"
	borderBottomLeft  = "└"
	borderBottomRight = "┘"
	foodChar          = "●"
)

// Per-player snake characters.
var snakeChars = [][2]string{
	{"█", "▓"}, // Player 1: head, body
	{"▇", "░"}, // Player 2: head, body
}

func (gameModel GameModel) View() string {
	if !gameModel.Cells.ready() {
		return "Loading..."
	}

	gameModel.Cells.wipe()

	w := gameModel.Cells.width()
	h := gameModel.Cells.height()

	// Draw border
	gameModel.Cells.set(0, 0, borderTopLeft)
	gameModel.Cells.set(w-1, 0, borderTopRight)
	gameModel.Cells.set(0, h-1, borderBottomLeft)
	gameModel.Cells.set(w-1, h-1, borderBottomRight)
	for x := 1; x < w-1; x++ {
		gameModel.Cells.set(x, 0, borderHorizontal)
		gameModel.Cells.set(x, h-1, borderHorizontal)
	}
	for y := 1; y < h-1; y++ {
		gameModel.Cells.set(0, y, borderVertical)
		gameModel.Cells.set(w-1, y, borderVertical)
	}

	// Draw all snakes
	for si, snake := range gameModel.SnakeGame.SnakeObjects {
		chars := snakeChars[si%len(snakeChars)]
		for i, p := range snake.Body {
			char := chars[1] // body
			if i == 0 {
				char = chars[0] // head
			}
			gameModel.Cells.set(p.X+1, p.Y+1, char)
		}
	}

	// Draw food
	food := gameModel.SnakeGame.Food
	gameModel.Cells.set(food.X+1, food.Y+1, foodChar)

	return gameModel.Cells.String()
}
