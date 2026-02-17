package game

type GameState int

const (
	Playing GameState = iota
	Paused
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
