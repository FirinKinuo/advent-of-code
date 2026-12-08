package main

import (
	"fmt"
	"github.com/FirinKinuo/advent-of-code"
	"github.com/FirinKinuo/advent-of-code/tools"
	"image"
	"log"
	"math"
	"strings"
)

type Day struct {
	*problem.DayTemplate

	locations    map[string]Location
	instructions []Location
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day07_lava_flows", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{
		DayTemplate: template,
		locations:   make(map[string]Location),
	}, nil
}

type locationType int

const (
	directLocation locationType = iota
	fromLocation
	betweenLocation
)

type Location struct {
	name           string
	locationType   locationType
	coords         image.Point
	relativePoints []string
}

func (d *Day) PrepareInput(input string) {
	for _, line := range tools.SplitNewLines(input) {
		parts := strings.Split(line, " ")

		switch len(parts) {
		case 4:
			coords := tools.AtoiSlice(strings.Split(parts[3], ","))
			location := Location{
				name:         parts[0],
				locationType: directLocation,
				coords:       image.Point{X: coords[0], Y: coords[1]},
			}
			d.locations[location.name] = location
			d.instructions = append(d.instructions, location)
		case 5:
			coords := tools.AtoiSlice(strings.Split(parts[2], ","))
			location := Location{
				name:           parts[0],
				locationType:   fromLocation,
				coords:         image.Point{X: coords[0], Y: coords[1]},
				relativePoints: []string{parts[4]},
			}
			d.locations[location.name] = location
			d.instructions = append(d.instructions, location)
		case 6:
			location := Location{
				name:           parts[0],
				locationType:   betweenLocation,
				relativePoints: []string{parts[3], parts[5]},
			}
			d.locations[location.name] = location
			d.instructions = append(d.instructions, location)
		}
	}
}

func (d *Day) resolveLocation(target string) image.Point {
	location := d.locations[target]

	switch location.locationType {
	case fromLocation:
		return location.coords.Add(d.resolveLocation(location.relativePoints[0]))
	case betweenLocation:
		locationA := d.resolveLocation(location.relativePoints[0])
		locationB := d.resolveLocation(location.relativePoints[1])

		return locationA.Add(locationB).Div(2)
	default:
		return location.coords
	}
}

func (d *Day) FirstProblemString() string {
	resolvedShovelLocation := d.resolveLocation("SHOVEL")

	return fmt.Sprintf("%d,%d", resolvedShovelLocation.X, resolvedShovelLocation.Y)
}

func (d *Day) addName(name string, index map[string]int) {
	if _, ok := index[name]; !ok {
		index[name] = len(index)
	}
}

func (d *Day) solveLocation(target string) image.Point {
	index := make(map[string]int)

	for _, instruction := range d.instructions {
		d.addName(instruction.name, index)
		for _, relativePoint := range instruction.relativePoints {
			d.addName(relativePoint, index)
		}
	}

	variableCount := len(index)
	matrix := make([][]float64, 0, len(d.instructions))

	for _, instruction := range d.instructions {
		row := make([]float64, variableCount+2)

		switch instruction.locationType {
		case directLocation:
			row[index[instruction.name]] = 1
			row[variableCount] = float64(instruction.coords.X)
			row[variableCount+1] = float64(instruction.coords.Y)
		case fromLocation:
			row[index[instruction.name]] = 1
			row[index[instruction.relativePoints[0]]] = -1
			row[variableCount] = float64(instruction.coords.X)
			row[variableCount+1] = float64(instruction.coords.Y)
		case betweenLocation:
			row[index[instruction.name]] = 2
			row[index[instruction.relativePoints[0]]] = -1
			row[index[instruction.relativePoints[1]]] = -1
		}

		matrix = append(matrix, row)
	}

	d.gaussJordan(matrix, variableCount)

	targetIndex := index[target]
	for _, row := range matrix {
		if math.Abs(row[targetIndex]) < 0.5 {
			continue
		}

		return image.Point{
			X: int(math.Round(row[variableCount])),
			Y: int(math.Round(row[variableCount+1])),
		}
	}

	panic("location is not uniquely determined")
}

func (d *Day) gaussJordan(matrix [][]float64, variableCount int) {
	row := 0

	for col := 0; col < variableCount && row < len(matrix); col++ {
		pivot := row
		for candidate := row + 1; candidate < len(matrix); candidate++ {
			if math.Abs(matrix[candidate][col]) > math.Abs(matrix[pivot][col]) {
				pivot = candidate
			}
		}

		if math.Abs(matrix[pivot][col]) < 1e-9 {
			continue
		}

		matrix[row], matrix[pivot] = matrix[pivot], matrix[row]

		inverse := 1 / matrix[row][col]
		for c := col; c <= variableCount+1; c++ {
			matrix[row][c] *= inverse
		}

		for other := range matrix {
			if other == row {
				continue
			}

			factor := matrix[other][col]
			if math.Abs(factor) < 1e-12 {
				continue
			}

			for c := col; c <= variableCount+1; c++ {
				matrix[other][c] -= factor * matrix[row][c]
			}
		}

		row++
	}
}

func (d *Day) SecondProblemString() string {
	xLocation := d.solveLocation("X")

	return fmt.Sprintf("%d,%d", xLocation.X, xLocation.Y)
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
