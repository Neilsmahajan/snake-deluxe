package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type GameModel struct {
	Width            int
	Height           int
	Speed            time.Duration
	Multiplayer      bool
	Powerups         bool
	cells            cellbuffer
	targetX, targetY float64
}

func NewGameModel(width, height, speed int, multiplayer, powerups bool) GameModel {
	return GameModel{
		Width:       width,
		Height:      height,
		Speed:       time.Duration(speed) * time.Millisecond,
		Multiplayer: multiplayer,
		Powerups:    powerups,
		cells:       cellbuffer{},
	}
}

func (gameModel GameModel) Init() tea.Cmd {
	return gameModel.animate()
}
