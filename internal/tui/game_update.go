package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type frameMsg struct{}

func (gameModel GameModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case tea.KeyMsg:
		return gameModel, tea.Quit
	case tea.WindowSizeMsg:
		// +2 for the border on each side
		gameModel.cells.init(gameModel.Width+2, gameModel.Height+2)
		return gameModel, nil
	case frameMsg:
		if !gameModel.cells.ready() {
			return gameModel, nil
		}

		gameModel.cells.wipe()
		// gameModel.x, gameModel.xVelocity = gameModel.spring.Update(gameModel.x, gameModel.xVelocity, gameModel.targetX)
		// gameModel.y, gameModel.yVelocity = gameModel.spring.Update(gameModel.y, gameModel.yVelocity, gameModel.targetY)
		// drawEllipse(&gameModel.cells, gameModel.x, gameModel.y, 16, 8)
		gameModel.snakeGame.Tick()
		return gameModel, gameModel.animate()
	default:
		return gameModel, nil
	}
}

func (gameModel GameModel) animate() tea.Cmd {
	return tea.Tick(gameModel.Speed, func(_ time.Time) tea.Msg {
		return frameMsg{}
	})
}
