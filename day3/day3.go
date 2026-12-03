package day3

import (
	"bufio"
	"fmt"
	"os"
)

func Solve(f *os.File) {
	forest := []string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if err := sc.Err(); err != nil {
			fmt.Println("Error scanning:", err)
		}
		line := sc.Text()
		forest = append(forest, line)
	}

	var pt1 int
	var pt2 int
	for i, line := range forest {
		for j, char := range line {
			if char == '#' {
				pt1 = evalSquare1(j, line, i, forest, pt1)
				pt2 = evalSquare2(j, line, i, forest, pt2)
			}
		}
	}
	fmt.Println(pt1)
	fmt.Println(pt2)
}

func evalSquare1(j int, line string, i int, forest []string, pt1 int) int {
	for n := j + 1; n < len(line); n++ {
		if line[n] == '#' {
			diff := n - j
			if i+diff >= len(forest) || i+diff < 0 {
				continue
			}
			if forest[i+diff][j] == '#' && forest[i+diff][n] == '#' {
				pt1++
			}
		}
	}
	return pt1
}

func evalSquare2(j int, line string, i int, forest []string, pt2 int) int {
	for x := i; x < len(forest); x++ {
		diffx := x - i
		for y := j + 1; y < len(line); y++ {
			if forest[x][y] == '#' {
				diffy := y - j
				if i+diffy >= len(forest) || j-diffx < 0 || y-diffx < 0 || x+diffy >= len(forest) {
					continue
				}

				if forest[i+diffy][j-diffx] == '#' && forest[x+diffy][y-diffx] == '#' {
					pt2++
				}

			}
		}
	}
	return pt2
}
