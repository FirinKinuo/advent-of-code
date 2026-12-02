package main

import (
	"fmt"
	"log"

	"github.com/FirinKinuo/advent-of-code"
)

type Day struct {
	*problem.DayTemplate

	positions string
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day02_fulminating_farmland", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	d.positions = input
}

func (d *Day) FirstProblem() int {
	var result int

	positions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	prevColor := 'r'

	for _, color := range d.positions {
		result += (positions[color]-positions[prevColor]+5)%6 + 1
		prevColor = color
	}

	return result
}

func (d *Day) SecondProblem() int {
	var result int

	colorsCount := make(map[rune]int)

	for _, color := range d.positions {
		colorsCount[color]++
	}

	for _, count := range colorsCount {
		if count == 0 {
			result--
		}

		result += (count * 6) - 1
	}

	return result
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
