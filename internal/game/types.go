package game

type GameState int

const (
	Playing GameState = iota
	Paused
	GameOver
)

type Game struct {
	Width       int
	Height      int
	Speed       int
	Multiplayer bool
	Powerups    bool
}

func NewGame(width, height, speed int, multiplayer, powerups bool) *Game {
	return &Game{
		Width:       width,
		Height:      height,
		Speed:       speed,
		Multiplayer: multiplayer,
		Powerups:    powerups,
	}
}
