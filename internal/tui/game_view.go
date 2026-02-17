package tui

const (
	borderHorizontal  = "─"
	borderVertical    = "│"
	borderTopLeft     = "┌"
	borderTopRight    = "┐"
	borderBottomLeft  = "└"
	borderBottomRight = "┘"
	snakeHead         = "█"
	snakeBody         = "▓"
)

func (gameModel GameModel) View() string {
	if !gameModel.Cells.ready() {
		return "Loading..."
	}

	gameModel.Cells.wipe()

	w := gameModel.Cells.width()
	h := gameModel.Cells.height()

	// Draw border
	// Corners
	gameModel.Cells.set(0, 0, borderTopLeft)
	gameModel.Cells.set(w-1, 0, borderTopRight)
	gameModel.Cells.set(0, h-1, borderBottomLeft)
	gameModel.Cells.set(w-1, h-1, borderBottomRight)
	// Top and bottom edges
	for x := 1; x < w-1; x++ {
		gameModel.Cells.set(x, 0, borderHorizontal)
		gameModel.Cells.set(x, h-1, borderHorizontal)
	}
	// Left and right edges
	for y := 1; y < h-1; y++ {
		gameModel.Cells.set(0, y, borderVertical)
		gameModel.Cells.set(w-1, y, borderVertical)
	}

	// Draw snake
	snake := gameModel.SnakeGame.Snake()
	for i, p := range snake.Body {
		// Offset by 1 to account for the border
		char := snakeBody
		if i == 0 {
			char = snakeHead
		}
		gameModel.Cells.set(p.X+1, p.Y+1, char)
	}

	// Draw food
	food := gameModel.SnakeGame.Food
	gameModel.Cells.set(food.X+1, food.Y+1, "●")

	return gameModel.Cells.String()
}
