package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/neilsmahajan/snake-deluxe/internal/game"
)

type frameMsg struct{}

func (gameModel GameModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return gameModel, tea.Quit
		case "up", "k":
			gameModel.SnakeGame.SnakeObject.ChangeDirection(game.Up)
		case "down", "j":
			gameModel.SnakeGame.SnakeObject.ChangeDirection(game.Down)
		case "left", "h":
			gameModel.SnakeGame.SnakeObject.ChangeDirection(game.Left)
		case "right", "l":
			gameModel.SnakeGame.SnakeObject.ChangeDirection(game.Right)
		}
	case tea.WindowSizeMsg:
		// +2 for the border on each side
		gameModel.Cells.init(gameModel.Width+2, gameModel.Height+2)
		return gameModel, nil
	case frameMsg:
		if !gameModel.Cells.ready() {
			return gameModel, nil
		}

		gameModel.Cells.wipe()
		// gameModel.x, gameModel.xVelocity = gameModel.spring.Update(gameModel.x, gameModel.xVelocity, gameModel.targetX)
		// gameModel.y, gameModel.yVelocity = gameModel.spring.Update(gameModel.y, gameModel.yVelocity, gameModel.targetY)
		// drawEllipse(&gameModel.Cells, gameModel.x, gameModel.y, 16, 8)
		gameModel.SnakeGame.Tick()
		if gameModel.SnakeGame.GameState == game.GameOver {
			return gameModel, tea.Quit
		}
		return gameModel, gameModel.animate()
	default:
		return gameModel, nil
	}
	return gameModel, nil
}

func (gameModel GameModel) animate() tea.Cmd {
	return tea.Tick(gameModel.Speed, func(_ time.Time) tea.Msg {
		return frameMsg{}
	})
}
