package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/FirinKinuo/advent-of-code"
	"github.com/FirinKinuo/advent-of-code/tools"
)

type Day struct {
	*problem.DayTemplate

	seed     string
	startPos int
	passLen  int
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day08_word_pass", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	lines := tools.SplitNewLines(input)

	d.seed = strings.Fields(lines[0])[1]
	d.startPos = tools.MustAtoi(strings.Fields(lines[1])[2])
	d.passLen = tools.MustAtoi(strings.Fields(lines[2])[2])
}

func (d *Day) lengthAfterSteps(steps int) int {
	return len(d.seed) + steps*(steps+1)/2
}

func (d *Day) stepsToCover(target int) int {
	low := 0
	high := 1

	for d.lengthAfterSteps(high) < target {
		high *= 2
	}

	for low < high {
		mid := low + (high-low)/2

		if d.lengthAfterSteps(mid) >= target {
			high = mid
		} else {
			low = mid + 1
		}
	}

	return low
}

func (d *Day) letterAt(pos, steps int) rune {
	for pos >= len(d.seed) {
		low, high := 1, steps

		for low < high {
			mid := low + (high-low)/2

			if d.lengthAfterSteps(mid) > pos {
				high = mid
			} else {
				low = mid + 1
			}
		}

		step := low
		prevLen := d.lengthAfterSteps(step - 1)
		offset := pos - prevLen

		pos = 2*step - 2 - offset
		steps = step - 1
	}

	return rune(d.seed[pos])
}

func (d *Day) password(startPos int) string {
	end := startPos + d.passLen - 1
	steps := d.stepsToCover(end)

	password := make([]rune, 0, d.passLen)
	for pos := startPos - 1; pos < end; pos++ {
		password = append(password, d.letterAt(pos, steps))
	}

	return string(password)
}

func (d *Day) FirstProblemString() string {
	return d.password(d.startPos)
}

func (d *Day) SecondProblemString() string {
	return d.password(d.startPos + 100000000000000)
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
