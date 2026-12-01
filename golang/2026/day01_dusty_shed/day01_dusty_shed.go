package main

import (
	"fmt"
	"github.com/FirinKinuo/advent-of-code"
	"github.com/FirinKinuo/advent-of-code/tools"
	"log"
	"slices"
)

type Day struct {
	*problem.DayTemplate
	idList []int
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day01_dusty_shed", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	d.idList = tools.AtoiSlice(tools.SplitNewLines(input))
}

func (d *Day) getFrequencies() [][2]int {
	idCount := make(map[int]int)

	for _, id := range d.idList {
		idCount[id]++
	}

	frequencies := make([][2]int, 0, len(idCount))
	for id, count := range idCount {
		frequencies = append(frequencies, [2]int{id, count})
	}

	slices.SortFunc(frequencies, func(a, b [2]int) int {
		if a[1] != b[1] {
			return b[1] - a[1]
		}

		return b[0] - a[0]
	})

	return frequencies
}

func (d *Day) FirstProblem() int {
	frequencies := d.getFrequencies()

	result := 1
	for _, frequency := range frequencies[:3] {
		result *= frequency[0]
	}

	return result
}

func (d *Day) SecondProblem() int {
	frequencies := d.getFrequencies()

	result := 1
	for _, frequency := range frequencies[len(frequencies)-3:] {
		result *= frequency[0]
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
