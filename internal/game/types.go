package game

type GameState int

const (
	Paused GameState = iota
	Playing
	GameOver
)

type Point struct {
	X int
	Y int
}

type Direction int

const (
	Up Direction = iota
	Down
	Left
	Right
)
