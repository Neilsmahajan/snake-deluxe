package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/neilsmahajan/snake-deluxe/internal/game"
)

type GameModel struct {
	Width       int
	Height      int
	Speed       time.Duration
	Multiplayer bool
	Powerups    bool
	Cells       cellbuffer
	SnakeGame   *game.Game
}

func NewGameModel(width, height, speed int, multiplayer, powerups bool) GameModel {
	speedDuration := time.Duration(165-speed*15) * time.Millisecond
	sg := game.NewGame(width, height, speedDuration, multiplayer, powerups)
	sg.Init()
	return GameModel{
		Width:       width,
		Height:      height,
		Speed:       speedDuration,
		Multiplayer: multiplayer,
		Powerups:    powerups,
		Cells:       cellbuffer{},
		SnakeGame:   sg,
	}
}

func (gameModel GameModel) Init() tea.Cmd {
	return gameModel.animate()
}
