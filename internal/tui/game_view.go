package tui

func (gameModel GameModel) View() string {
	return gameModel.cells.String()
}
