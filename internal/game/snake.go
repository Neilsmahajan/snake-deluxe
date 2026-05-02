package game

import "time"

type Snake struct {
	Body            []Point
	Direction       Direction
	Score           int
	GrowCounter     int
	Alive           bool
	MoveEveryNTicks int
	TickCounter     int
	BoostUntil      time.Time
}

func NewSnake(initialPosition Point, initialDirection Direction) *Snake {
	body := make([]Point, 1)
	body[0] = initialPosition
	return &Snake{
		Body:            body,
		Direction:       initialDirection,
		GrowCounter:     0,
		Alive:           true,
		MoveEveryNTicks: 2,
		TickCounter:     0,
	}
}

func (snake *Snake) ShouldMove() bool {
	snake.TickCounter++
	if snake.Alive && snake.TickCounter >= snake.MoveEveryNTicks {
		snake.TickCounter = 0
		return true
	}
	return false
}

func (snake *Snake) MoveSnake() {
	head := snake.Body[0]
	var newHead Point

	switch snake.Direction {
	case Up:
		newHead = Point{X: head.X, Y: head.Y - 1}
	case Down:
		newHead = Point{X: head.X, Y: head.Y + 1}
	case Left:
		newHead = Point{X: head.X - 1, Y: head.Y}
	case Right:
		newHead = Point{X: head.X + 1, Y: head.Y}
	}

	snake.Body = append([]Point{newHead}, snake.Body...)
	if snake.GrowCounter > 0 {
		snake.GrowCounter--
	} else {
		snake.Body = snake.Body[:len(snake.Body)-1]
	}
}

func (snake *Snake) ChangeDirection(newDirection Direction) {
	switch snake.Direction {
	case Up:
		if newDirection == Down {
			return
		}
	case Down:
		if newDirection == Up {
			return
		}
	case Left:
		if newDirection == Right {
			return
		}
	case Right:
		if newDirection == Left {
			return
		}
	}

	snake.Direction = newDirection
}
