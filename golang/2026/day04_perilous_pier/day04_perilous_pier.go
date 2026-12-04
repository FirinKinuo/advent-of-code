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
	barcodes    []string
	longBarcode string
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day04_perilous_pier", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template}, nil
}

func (d *Day) PrepareInput(input string) {
	d.barcodes = tools.SplitNewLines(input)

	d.longBarcode = strings.Join(d.barcodes, "")
}

func (d *Day) findShortestSequence(barcode string) int {
	for length := 1; length <= len(barcode); length++ {
		pattern := make([]byte, length)
		valid := true

		for i := 0; i < len(barcode); i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}

			index := i % length
			if pattern[index] == 0 {
				pattern[index] = color
			} else if pattern[index] != color {
				valid = false
				break
			}
		}

		if valid {
			return length
		}
	}

	panic("no solution found")
}

func (d *Day) FirstProblem() int {
	var result int

	for _, barcode := range d.barcodes {
		if len(barcode) == 0 {
			continue
		}

		result += d.findShortestSequence(barcode)
	}

	return result
}

func (d *Day) SecondProblem() int {
	result := d.findShortestSequence(d.longBarcode)

	return result
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
