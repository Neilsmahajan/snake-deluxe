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
	if !gameModel.cells.ready() {
		return "Loading..."
	}

	gameModel.cells.wipe()

	w := gameModel.cells.width()
	h := gameModel.cells.height()

	// Draw border
	// Corners
	gameModel.cells.set(0, 0, borderTopLeft)
	gameModel.cells.set(w-1, 0, borderTopRight)
	gameModel.cells.set(0, h-1, borderBottomLeft)
	gameModel.cells.set(w-1, h-1, borderBottomRight)
	// Top and bottom edges
	for x := 1; x < w-1; x++ {
		gameModel.cells.set(x, 0, borderHorizontal)
		gameModel.cells.set(x, h-1, borderHorizontal)
	}
	// Left and right edges
	for y := 1; y < h-1; y++ {
		gameModel.cells.set(0, y, borderVertical)
		gameModel.cells.set(w-1, y, borderVertical)
	}

	// Draw snake
	snake := gameModel.snakeGame.Snake()
	for i, p := range snake.Body {
		// Offset by 1 to account for the border
		char := snakeBody
		if i == 0 {
			char = snakeHead
		}
		gameModel.cells.set(p.X+1, p.Y+1, char)
	}

	return gameModel.cells.String()
}
