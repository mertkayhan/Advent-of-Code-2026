package day3

import (
	"fmt"
	"sort"
)

type Minimap map[int]map[int]bool

type Coord struct {
	x int
	y int
}

func parseMinimap(minimap string) (Minimap, int) {
	m := make(Minimap)
	x := 0
	y := -1
	width := 0
	for i := 0; i < len(minimap); i++ {
		if string(minimap[i]) == "\n" {
			y += 1
			width = x
			x = 0
			continue
		} else if string(minimap[i]) == "#" {
			if _, ok := m[x]; !ok {
				m[x] = make(map[int]bool)
			}
			m[x][y] = true
		}

		x += 1
	}
	return m, width
}

func part1() {
	for _, testCase := range TestCases {
		m, width := parseMinimap(testCase.minimap)
		fmt.Println(testCase.minimap, m, width)

		count := 0

		for i := 1; i < width; i++ {
			for x := range width {
				for y := range width {
					if m[x][y] == true && m[x+i][y] == true && m[x][y+i] == true && m[x+i][y+i] == true {
						count += 1
					}

				}
			}

		}

		fmt.Println(count)

		if testCase.result != -1 && count != testCase.result {
			panic("test case failed")
		}

	}
}

func part2() {
	for _, testCase := range RotationTestCases {
		m, width := parseMinimap(testCase.minimap)
		fmt.Println(testCase.minimap, m, width)

		count := 0
		seen := make(map[[4]Coord]bool)

		for xRot := -width + 1; xRot < width-1; xRot++ {
			for yRot := -width + 1; yRot < width-1; yRot++ {
				u := Coord{x: xRot, y: yRot}
				v := Coord{x: -yRot, y: xRot}
				if xRot == 0 && yRot == 0 {
					continue
				}
				for x := range width {
					for y := range width {
						seenCoord := []Coord{{x, y}, {x + u.x, y + u.y}, {x + v.x, y + v.y}, {x + u.x + v.x, y + u.y + v.y}}
						sort.Slice(seenCoord, func(i, j int) bool {
							if seenCoord[i].x != seenCoord[j].x {
								return seenCoord[i].x < seenCoord[j].x
							}
							return seenCoord[i].y < seenCoord[j].y
						})
						if _, ok := seen[[4]Coord(seenCoord)]; ok {
							continue
						}
						if m[x][y] == true && m[x+u.x][y+u.y] == true && m[x+v.x][y+v.y] == true && m[x+u.x+v.x][y+u.y+v.y] == true {

							// fmt.Println("seen coord", seenCoord)
							seen[[4]Coord(seenCoord)] = true
							count += 1
						}

					}
				}

			}
		}

		fmt.Println("count", count)

		if testCase.result != -1 && count != testCase.result {
			panic("test case failed")
		}

	}
}

func RunDay3() {
	part1()
	part2()
}
