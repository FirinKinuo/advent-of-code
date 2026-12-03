package main

import (
	"fmt"
	"image"
	"log"

	"github.com/FirinKinuo/advent-of-code"
	"github.com/FirinKinuo/advent-of-code/tools"
)

type Day struct {
	*problem.DayTemplate

	grid [][]rune
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day03_foggy_forest", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	for _, line := range tools.SplitNewLines(input) {
		d.grid = append(d.grid, []rune(line))
	}
}

func (d *Day) FirstProblem() int {
	var result int

	gridSize := len(d.grid[0])

	for y, row := range d.grid {
		for x, cell := range row {
			if cell != '#' || x == gridSize-1 {
				continue
			}

			for distance, neighbor := range row[x+1:] {
				if neighbor != '#' || y+distance+1 >= gridSize || x+distance+1 >= gridSize {
					continue
				}

				if d.grid[y+distance+1][x] == '#' && d.grid[y+distance+1][x+distance+1] == '#' {
					result++
				}
			}
		}
	}

	return result
}

func (d *Day) SecondProblem() int {
	var result int

	gridRect := image.Rect(0, 0, len(d.grid[0]), len(d.grid[0]))

	var trees []image.Point
	for y, row := range d.grid {
		for x, cell := range row {
			if cell == '#' {
				trees = append(trees, image.Point{X: x, Y: y})
			}
		}
	}

	for i, a := range trees {
		for _, b := range trees[i+1:] {
			dx, dy := b.X-a.X, b.Y-a.Y

			for _, rotation := range [2][2]int{{-dy, dx}, {dy, -dx}} {
				rotatedA := image.Point{X: a.X + rotation[0], Y: a.Y + rotation[1]}
				rotatedB := image.Point{X: b.X + rotation[0], Y: b.Y + rotation[1]}

				if !rotatedA.In(gridRect) || !rotatedB.In(gridRect) {
					continue
				}

				if d.grid[rotatedA.Y][rotatedA.X] == '#' && d.grid[rotatedB.Y][rotatedB.X] == '#' {
					result++
				}
			}
		}
	}

	return result / 4
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
