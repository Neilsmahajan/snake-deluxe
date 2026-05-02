package tui

import (
	"fmt"
	"strings"

	"github.com/neilsmahajan/snake-deluxe/internal/game"
)

const (
	borderHorizontal  = "─"
	borderVertical    = "│"
	borderTopLeft     = "┌"
	borderTopRight    = "┐"
	borderBottomLeft  = "└"
	borderBottomRight = "┘"
	foodChar          = "●"
	powerupChar       = "p"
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

	switch gameModel.SnakeGame.GameState {
	case game.Paused:
		return gameModel.pausedView()
	case game.Playing:
		return gameModel.playingView()
	case game.GameOver:
		return gameModel.gameOverView()
	default:
		return "Unknown Game State"
	}
}

func (gameModel GameModel) pausedView() string {
	var lines []string

	lines = append(lines, "SNAKE DELUXE")
	lines = append(lines, "")

	if gameModel.Multiplayer {
		lines = append(lines, "Mode: Multiplayer")
		lines = append(lines, "")
		lines = append(lines, "Player 1 Controls: WASD / vim keys")
		lines = append(lines, "")
		lines = append(lines, "Player 2 Controls: Arrow Keys")
	} else {
		lines = append(lines, "Mode: Single Player")
		lines = append(lines, "")
		lines = append(lines, "Controls: Arrow Keys / WASD / vim keys")
	}

	lines = append(lines, "")
	lines = append(lines, "Press Q to Quit")
	lines = append(lines, "Press Enter to Play")

	return gameModel.centerText(lines)
}

func (gameModel GameModel) playingView() string {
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
	for food, _ := range gameModel.SnakeGame.Food {
		gameModel.Cells.set(food.X+1, food.Y+1, foodChar)
	}

	// Draw powerups
	for powerup, _ := range gameModel.SnakeGame.Powerups {
		gameModel.Cells.set(powerup.X+1, powerup.Y+1, powerupChar)
	}

	return gameModel.Cells.String()
}

func (gameModel GameModel) gameOverView() string {
	var lines []string

	lines = append(lines, "GAME OVER")
	lines = append(lines, "")

	if gameModel.Multiplayer {
		for i, snake := range gameModel.SnakeGame.SnakeObjects {
			lines = append(lines, fmt.Sprintf("Player %d Score: %d", i+1, snake.Score))
		}
		lines = append(lines, "")

		switch gameModel.SnakeGame.Winner {
		case -1:
			lines = append(lines, "It's a Draw!")
		default:
			lines = append(lines, fmt.Sprintf("Player %d Wins!", gameModel.SnakeGame.Winner))
		}
	} else {
		lines = append(lines, fmt.Sprintf("Score: %d", gameModel.SnakeGame.SnakeObjects[0].Score))
	}

	lines = append(lines, "")
	lines = append(lines, "Press R to Restart")
	lines = append(lines, "Press Q to Quit")

	return gameModel.centerText(lines)
}

// Center the text block inside the game area
func (gameModel GameModel) centerText(lines []string) string {
	var b strings.Builder

	width := gameModel.Cells.width()
	totalLines := gameModel.Cells.height()
	textHeight := len(lines)
	padTop := (totalLines - textHeight) / 2

	for y := 0; y < totalLines; y++ {
		lineIdx := y - padTop
		if lineIdx >= 0 && lineIdx < textHeight {
			text := lines[lineIdx]
			padLeft := (width - len(text)) / 2
			if padLeft < 0 {
				padLeft = 0
			}
			b.WriteString(strings.Repeat(" ", padLeft))
			b.WriteString(text)
			remaining := width - padLeft - len(text)
			if remaining > 0 {
				b.WriteString(strings.Repeat(" ", remaining))
			}
		} else {
			b.WriteString(strings.Repeat(" ", width))
		}
		if y < totalLines-1 {
			b.WriteRune('\n')
		}
	}

	return b.String()
}
