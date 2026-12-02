package adventofcode2026

import (
	"fmt"
	"strings"

	"github.com/mertkayhan/Advent-of-Code-2026/common"
)

const (
	WAYPOINTS = "adventofcode2026/day2/waypoints.txt"
	// PROGRAMS  = "adventofcode2026/day2/test_programs.txt"
	PROGRAMS = "adventofcode2026/day2/program.txt"
	// PROGRAMS = "adventofcode2026/day2/test_rearrange.txt"
)

func runProgram(waypoints []string, program []string) int {
	waypointIdx := 1
	programIdx := 0
	moves := 1

	for {
		waypoint := waypoints[waypointIdx]
		p := program[programIdx]

		// fmt.Printf("waypoint: %s, p: %s", waypoint, p)

		if waypoint == p {
			programIdx += 1
			waypointIdx += 1
			// fmt.Println()

		} else {
			waypointIdx += 1

			// fmt.Println(",moves:", moves)
		}
		if programIdx != len(program) && waypointIdx == len(waypoints) {
			// fmt.Println("resetting waypoints program not finished...")
			waypointIdx = 0
		}
		if programIdx == len(program) {
			break
		}
		moves += 1
	}
	return moves
}

func greedyRearrangeProgram(program []string) []string {
	currentDistance := 6
	distances := map[int]string{
		6: "r",
		5: "v",
		4: "b",
		3: "g",
		2: "y",
		1: "o",
	}
	counter := make(map[string]int)
	for _, p := range program {
		counter[p] += 1
	}
	// fmt.Println("counter", counter)
	result := []string{}
	for {
		if currentDistance == 0 {
			break
		}
		instruction := distances[currentDistance]
		count, ok := counter[instruction]
		if !ok {
			currentDistance -= 1
			continue
		}
		for range count {
			result = append(result, instruction)
			// fmt.Println("intermediate result", result)
		}
		currentDistance -= 1

	}

	return result
}

func part1() {
	waypointsArr, err := common.ReadInput(WAYPOINTS)
	if err != nil {
		panic(err)
	}
	waypoints := strings.Split(waypointsArr[0], "")
	fmt.Println(waypoints)
	programs, err := common.ReadInput(PROGRAMS)
	if err != nil {
		panic(err)
	}
	// fmt.Println(programs)
	for _, program := range programs {
		moves := runProgram(waypoints, strings.Split(program, ""))
		fmt.Println(moves, program)
	}

}

func part2() {
	waypointsArr, err := common.ReadInput(WAYPOINTS)
	if err != nil {
		panic(err)
	}
	waypoints := strings.Split(waypointsArr[0], "")
	programs, err := common.ReadInput(PROGRAMS)
	if err != nil {
		panic(err)
	}
	for _, program := range programs {
		rearranged := greedyRearrangeProgram(strings.Split(program, ""))
		fmt.Printf("program: %s, rearranged: %s", program, rearranged)
		rearrangedDistance := runProgram(waypoints, rearranged)
		fmt.Println(", rearranged distance:", rearrangedDistance)
	}
}

func RunDay2() {
	// part1()
	part2()
}
