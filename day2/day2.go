package day2

import (
	"bufio"
	"fmt"
	"os"
)

func Solve(f *os.File) {
	var input string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if err := sc.Err(); err != nil {
			fmt.Println("Error scanning:", err)
		}
		input = sc.Text()
	}

	pt1 := 0
	var pos, count int
	for _, char := range input {
		pos, count = bruteRun(pos, char)
		pt1 += count
	}
	fmt.Println("Pt1:", pt1)
}

func bruteRun(pos int, char rune) (newpos, count int) {
	arr := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	for i := pos + 1; ; i++ {
		count++
		if i >= len(arr) {
			i = 0
		}
		if arr[i] == char {
			return i, count
		}
	}
}
