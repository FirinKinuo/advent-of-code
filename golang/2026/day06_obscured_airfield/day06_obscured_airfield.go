package main

import (
	"fmt"
	"github.com/FirinKinuo/advent-of-code/tools"
	"image"
	"log"
	"strings"

	"github.com/FirinKinuo/advent-of-code"
)

type Day struct {
	*problem.DayTemplate
	lights map[int][]int
}

func NewDay(inputType problem.InputType) (*Day, error) {
	template, err := problem.NewDayTemplate("2026", "day06_obscured_airfield", inputType)
	if err != nil {
		return nil, fmt.Errorf("new day template: %w", err)
	}
	return &Day{DayTemplate: template, lights: make(map[int][]int)}, nil
}

func (d *Day) PrepareInput(input string) {
	for _, line := range tools.SplitNewLines(input) {
		parts := strings.Split(line, "-")
		id := tools.MustAtoi(parts[0])
		links := tools.AtoiSlice(strings.Split(parts[1], ","))

		d.lights[id] = links
	}
}

func (d *Day) adjacency() map[int]map[int]struct{} {
	adjacency := make(map[int]map[int]struct{})

	for id, links := range d.lights {
		if adjacency[id] == nil {
			adjacency[id] = make(map[int]struct{})
		}

		for _, link := range links {
			if adjacency[link] == nil {
				adjacency[link] = make(map[int]struct{})
			}

			adjacency[id][link] = struct{}{}
			adjacency[link][id] = struct{}{}
		}
	}

	return adjacency
}

func bfs(adjacency map[int]map[int]struct{}, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for neighbor := range adjacency[current] {
			if _, visited := distances[neighbor]; !visited {
				distances[neighbor] = distances[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}

	return distances
}

func (d *Day) gridCoords() (map[int]image.Point, int) {
	adjacency := d.adjacency()

	var corners []int
	for id, neighbors := range adjacency {
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}

	corner := corners[0]
	distancesFromCorner := bfs(adjacency, corner)

	opposite := corners[0]
	for _, candidate := range corners[1:] {
		if distancesFromCorner[candidate] > distancesFromCorner[opposite] {
			opposite = candidate
		}
	}

	side := distancesFromCorner[opposite] / 2

	adjacentCorner := -1
	for _, candidate := range corners {
		if candidate != corner && candidate != opposite && distancesFromCorner[candidate] == side {
			adjacentCorner = candidate
			break
		}
	}

	if adjacentCorner == -1 {
		return nil, 0
	}

	distancesFromAdjacent := bfs(adjacency, adjacentCorner)
	coords := make(map[int]image.Point, len(adjacency))
	for id := range adjacency {
		column := (distancesFromCorner[id] - distancesFromAdjacent[id] + side) / 2
		row := distancesFromCorner[id] - column
		coords[id] = image.Point{X: column, Y: row}
	}
	return coords, side
}

func (d *Day) FirstProblem() int {
	var result int
	coords, side := d.gridCoords()

	middle := side / 2
	for id, point := range coords {
		if point.X == middle && point.Y == middle {
			result = id
			break
		}
	}

	return result
}

type orientation struct {
	a, b, c, d int
}

func (o orientation) apply(point image.Point) image.Point {
	return image.Point{
		X: o.a*point.X + o.b*point.Y,
		Y: o.c*point.X + o.d*point.Y,
	}
}

var orientations = []orientation{
	{1, 0, 0, 1},
	{1, 0, 0, -1},
	{-1, 0, 0, 1},
	{-1, 0, 0, -1},
	{0, 1, 1, 0},
	{0, 1, -1, 0},
	{0, -1, 1, 0},
	{0, -1, -1, 0},
}

func (d *Day) orient(coords map[int]image.Point, anchors map[int]image.Point) (orientation, image.Point) {
	for _, o := range orientations {
		rotated := o.apply(coords[1])
		translation := anchors[1].Sub(rotated)

		match := true
		for id := 2; id <= 3; id++ {
			point := o.apply(coords[id]).Add(translation)
			if point != anchors[id] {
				match = false
				break
			}
		}

		if match {
			return o, translation
		}
	}

	panic("unreachable")
}

func (d *Day) SecondProblemString() string {
	target := 2026

	anchors := map[int]image.Point{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}

	coords, _ := d.gridCoords()
	oriented, translation := d.orient(coords, anchors)

	point := oriented.apply(coords[target]).Add(translation)

	return fmt.Sprintf("%d,%d", point.X, point.Y)
}

func main() {
	day, err := NewDay(problem.ProblemInput)
	if err != nil {
		log.Fatalf("new day: %s", err)
	}

	day.Problem.Solve(day)
}
