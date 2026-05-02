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
		gameState := gameModel.SnakeGame.GameState
		if gameState == game.GameOver || gameState == game.Paused {
			switch msg.String() {
			case "ctrl+c", "esc", "q":
				return gameModel, tea.Quit
			case "r", "enter":
				gameModel.SnakeGame.GameState = game.Playing
				if gameState == game.GameOver {
					gameModel.SnakeGame.Init()
				}
				return gameModel, gameModel.animate()
			}
			return gameModel, nil
		}

		switch msg.String() {
		case "ctrl+c":
			return gameModel, tea.Quit

		case "enter", "esc", "p":
			gameModel.SnakeGame.GameState = game.Paused
			return gameModel, gameModel.animate()

		// Player 1 controls: WASD / vim keys
		case "w", "k":
			gameModel.SnakeGame.SnakeObjects[0].ChangeDirection(game.Up)
		case "s", "j":
			gameModel.SnakeGame.SnakeObjects[0].ChangeDirection(game.Down)
		case "a", "h":
			gameModel.SnakeGame.SnakeObjects[0].ChangeDirection(game.Left)
		case "d", "l":
			gameModel.SnakeGame.SnakeObjects[0].ChangeDirection(game.Right)

		// Arrow keys: Player 2 in multiplayer, Player 1 in single-player
		case "up":
			gameModel.arrowSnake().ChangeDirection(game.Up)
		case "down":
			gameModel.arrowSnake().ChangeDirection(game.Down)
		case "left":
			gameModel.arrowSnake().ChangeDirection(game.Left)
		case "right":
			gameModel.arrowSnake().ChangeDirection(game.Right)
		}
	case tea.WindowSizeMsg:
		// +2 for the border on each side
		gameModel.Cells.init(gameModel.Width+2, gameModel.Height+2)
		return gameModel, nil
	case frameMsg:
		if !gameModel.Cells.ready() {
			return gameModel, nil
		}

		gameModel.SnakeGame.Tick()
		if gameModel.SnakeGame.GameState == game.GameOver ||
			gameModel.SnakeGame.GameState == game.Paused {
			return gameModel, nil
		}
		return gameModel, gameModel.animate()
	default:
		return gameModel, nil
	}
	return gameModel, nil
}

// arrowSnake returns the snake that arrow keys should control.
// In multiplayer, arrows control player 2. In single-player, arrows control player 1.
func (gameModel GameModel) arrowSnake() *game.Snake {
	if gameModel.Multiplayer && len(gameModel.SnakeGame.SnakeObjects) > 1 {
		return gameModel.SnakeGame.SnakeObjects[1]
	}
	return gameModel.SnakeGame.SnakeObjects[0]
}

func (gameModel GameModel) animate() tea.Cmd {
	return tea.Tick(gameModel.SnakeGame.Speed, func(_ time.Time) tea.Msg {
		return frameMsg{}
	})
}
