package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type GameModel struct {
	Width       int
	Height      int
	Speed       time.Duration
	Multiplayer bool
	Powerups    bool
}

func NewGameModel(width, height, speed int, multiplayer, powerups bool) GameModel {
	return GameModel{
		Width:       width,
		Height:      height,
		Speed:       time.Duration(speed) * time.Millisecond,
		Multiplayer: multiplayer,
		Powerups:    powerups,
	}
}

func (gameModel GameModel) Init() tea.Cmd {
	return textinput.Blink
}
