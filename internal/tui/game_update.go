package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type frameMsg struct{}

func (gameModel GameModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return gameModel, tea.Quit
	case tea.WindowSizeMsg:
		if !gameModel.cells.ready() {
			gameModel.targetX, gameModel.targetY = float64(msg.Width)/2, float64(msg.Height)/2
		}
		gameModel.cells.init(msg.Width, msg.Height)
		return gameModel, nil
	case frameMsg:
		if !gameModel.cells.ready() {
			return gameModel, nil
		}

		gameModel.cells.wipe()
		// gameModel.x, gameModel.xVelocity = gameModel.spring.Update(gameModel.x, gameModel.xVelocity, gameModel.targetX)
		// gameModel.y, gameModel.yVelocity = gameModel.spring.Update(gameModel.y, gameModel.yVelocity, gameModel.targetY)
		// drawEllipse(&gameModel.cells, gameModel.x, gameModel.y, 16, 8)
		return gameModel, gameModel.animate()
	default:
		return gameModel, nil
	}
}

func (gameModel GameModel) animate() tea.Cmd {
	return tea.Tick(time.Second/gameModel.Speed, func(_ time.Time) tea.Msg {
		return frameMsg{}
	})
}
