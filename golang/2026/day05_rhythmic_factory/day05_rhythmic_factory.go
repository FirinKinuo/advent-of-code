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

	buttons []Button
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day05_rhythmic_factory", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	for button := range strings.FieldsSeq(strings.NewReplacer("[", "", "]", "").Replace(input)) {
		switch {
		case button == "oct":
			d.buttons = append(d.buttons, Button{buttonType: octalButton})
		case button == "bksp":
			d.buttons = append(d.buttons, Button{buttonType: removeButton})
		case button[0] == '*':
			d.buttons = append(d.buttons, Button{buttonType: multiplyButton, operands: []int{tools.MustAtoi(button[1:])}})
		case button[0] == '/':
			d.buttons = append(d.buttons, Button{buttonType: divideButton, operands: []int{tools.MustAtoi(button[1:])}})
		case strings.Contains(button, "->"):
			d.buttons = append(d.buttons, Button{buttonType: replaceButton, operands: tools.AtoiSlice(strings.Split(button, "->"))})
		default:
			d.buttons = append(d.buttons, Button{buttonType: appendButton, operands: []int{tools.MustAtoi(button)}})
		}
	}
}

type buttonType int

const (
	appendButton buttonType = iota
	multiplyButton
	divideButton
	replaceButton
	octalButton
	removeButton
)

type Button struct {
	buttonType buttonType
	operands   []int
}

func (b Button) Press(v int) int {
	switch b.buttonType {
	case appendButton:
		return b.Append(v)
	case multiplyButton:
		return b.Multiply(v)
	case divideButton:
		return b.Divide(v)
	case replaceButton:
		return b.Replace(v)
	case octalButton:
		return b.Octal(v)
	case removeButton:
		return b.Remove(v)
	}

	panic("unknown button")
}

func (b Button) Append(v int) int {
	if v == 0 {
		return b.operands[0]
	}

	digits := 1
	for x := b.operands[0]; x >= 10; x /= 10 {
		digits *= 10
	}

	return v*digits*10 + b.operands[0]
}

func (b Button) Multiply(v int) int {
	return b.operands[0] * v
}

func (b Button) Divide(v int) int {
	return v / b.operands[0]
}

func (b Button) Replace(v int) int {
	if v == 0 {
		if b.operands[0] == 0 {
			return b.operands[1]
		}
		return 0
	}

	result := 0
	pow := 1

	for v > 0 {
		d := v % 10
		if d == b.operands[0] {
			d = b.operands[1]
		}
		result += d * pow
		v /= 10
		pow *= 10
	}

	return result
}

func (b Button) Octal(v int) int {
	result := 0
	pow := 1

	for v > 0 {
		d := v % 8
		result += d * pow
		v /= 8
		pow *= 10
	}

	return result
}

func (b Button) Remove(v int) int {
	return v / 10
}

func (d *Day) reachable(maxPresses int, maxValue int) map[int]struct{} {
	seen := map[int]struct{}{0: {}}
	frontier := []int{0}

	for presses := 0; len(frontier) > 0 && (maxPresses < 0 || presses < maxPresses); presses++ {
		next := make([]int, 0)

		for _, value := range frontier {
			for _, button := range d.buttons {
				result := button.Press(value)
				if maxValue >= 0 && result > maxValue {
					result = value
				}

				if _, ok := seen[result]; ok {
					continue
				}

				seen[result] = struct{}{}
				next = append(next, result)
			}
		}

		frontier = next
	}

	return seen
}

func (d *Day) FirstProblem() int {
	var result int

	for value := range d.reachable(3, -1) {
		result += value
	}

	return result
}

func (d *Day) SecondProblem() int {
	var result int

	for value := range d.reachable(-1, 9999) {
		result += value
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
