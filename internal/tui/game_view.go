package tui

func (gameModel GameModel) View() string {
	gameModel.cells.wipe()
	// TODO: Draw boarder
	// TODO: Draw snake
	return gameModel.cells.String()
}
