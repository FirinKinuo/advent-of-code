package problem

import (
	"fmt"
	"io"
	"os"
	"time"
)

type InputType string

const (
	TestInput    InputType = "test.txt"
	Test2Input   InputType = "test2.txt" // Test2Input for some days, where we have 2 different test inputs
	ProblemInput InputType = "input.txt"
)

// InputEnv overrides the input file passed to NewDayTemplate when it is set.
// For example, AOC_INPUT=test.txt runs a day with its test input.
const InputEnv = "AOC_INPUT"

type Solver interface {
	Year() string
	DayName() string
	PrepareInput(input string)
}

type BasicFirstProblemSolver interface {
	FirstProblem() int
}

type BasicSecondProblemSolver interface {
	SecondProblem() int
}

type StringFirstProblemSolver interface {
	FirstProblemString() string
}

type StringSecondProblemSolver interface {
	SecondProblemString() string
}

type Problem struct {
	input string
}

func NewProblem(inputPath string) (*Problem, error) {
	inputFile, err := os.OpenFile(inputPath, os.O_RDONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("open input data: %w", err)
	}

	readInput, err := io.ReadAll(inputFile)
	if err != nil {
		return nil, fmt.Errorf("read input: %w", err)
	}

	return &Problem{
		input: string(readInput),
	}, nil
}

func (p *Problem) Solve(solver Solver) {
	fmt.Printf("\nStart solving %s: %s\n=========\n", solver.Year(), solver.DayName())
	solver.PrepareInput(p.input)

	if s, ok := solver.(BasicFirstProblemSolver); ok {
		p.solveAndPrint(s.FirstProblem, 1)
	}
	if s, ok := solver.(StringFirstProblemSolver); ok {
		p.solveAndPrint(s.FirstProblemString, 1)
	}
	if s, ok := solver.(BasicSecondProblemSolver); ok {
		p.solveAndPrint(s.SecondProblem, 2)
	}
	if s, ok := solver.(StringSecondProblemSolver); ok {
		p.solveAndPrint(s.SecondProblemString, 2)
	}
}

func (p *Problem) solveAndPrint[T int | string](solution func() T, problemNumber int) {
	fmt.Printf("Problem #%d\n", problemNumber)
	start := time.Now()
	result := solution()
	fmt.Printf("Result: %v\nTime: %s\n=========\n", result, time.Since(start))
}
