package day4

import (
	"fmt"
	"strings"

	"github.com/mertkayhan/Advent-of-Code-2026/common"
)

const (
	FILENAME = "adventofcode2026/day4/part1.txt"
)

func findMinInstruction(input string) int {
	for i := 1; i < len(input); i++ {
		segment := []rune(input[:i])
		works := true
		workingCopy := []rune(input)

		for j := 0; j < len(input); j++ {
			idx := j % i
			// fmt.Println("segment", string(segment[idx]), "input", string(workingCopy[j]))

			if segment[idx] == '?' {
				segment[idx] = workingCopy[j]
			} else if workingCopy[j] == '?' {
				workingCopy[j] = segment[idx]
			} else if workingCopy[j] != segment[idx] {
				works = false
				break
			}

		}
		if works {
			return i
		}
	}
	return len(input)
}

func part1() {
	testTotal := 0
	for _, testCase := range testCases {
		r := findMinInstruction(testCase.instruction)
		testTotal += r
		fmt.Println(testCase.instruction, "expected", testCase.count, "result", r)
		if testCase.count != r && testCase.count != -1 {
			panic("test case failed!")
		}
	}
	fmt.Println("test total:", testTotal)

	instructions, err := common.ReadInput(FILENAME)
	if err != nil {
		panic(fmt.Errorf("failed to read file: %w", err))
	}

	total := 0
	for _, instruction := range instructions {
		result := findMinInstruction(instruction)
		if result == -1 {
			fmt.Println("result", result, "instruction", instruction)
			panic("result should not be -1")
		}
		total += result
	}
	fmt.Println("batch total:", total)
}

func part2() {
	instructions, err := common.ReadInput(FILENAME)
	if err != nil {
		panic(fmt.Errorf("failed to read file: %w", err))
	}
	actual := strings.Join(instructions, "")
	total := findMinInstruction(actual)
	fmt.Println("actual total:", total)
}

func RunDay4() {
	part1()
	part2()
}
